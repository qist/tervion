package system

import (
	"context"
	"sync"
	"testing"
	"time"

	sqlite "github.com/qist/sqlite"
	"gorm.io/gorm"

	"github.com/qist/tervion/internal/model/entity"
	"github.com/qist/tervion/internal/store/repository"
)

type capturedNotice struct {
	name string
	vars map[string]string
}

func newResourceMonitorTestEnv(t *testing.T) (*gorm.DB, *SettingService) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&entity.SystemSetting{}, &entity.NodeServer{}, &entity.ServerMetric{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	svc := NewSettingService(repository.NewSystemSettingRepository(db), repository.NewNotificationTemplateRepository(db))
	return db, svc
}

func newOnlineNode(t *testing.T, db *gorm.DB, name string) *entity.NodeServer {
	t.Helper()
	now := time.Now()
	node := &entity.NodeServer{
		Name:            name,
		Hostname:        name,
		AgentStatus:     entity.AgentStatusOnline,
		LastHeartbeatAt: &now,
		Enabled:         true,
	}
	if err := db.Create(node).Error; err != nil {
		t.Fatalf("create node: %v", err)
	}
	return node
}

func TestResourceAlertConsecutiveAndRecovery(t *testing.T) {
	ctx := context.Background()
	db, svc := newResourceMonitorTestEnv(t)
	for k, v := range map[string]string{
		ResourceAlertEnabledKey:  "true",
		ResourceCPUThresholdKey:  "90",
		ResourceMemThresholdKey:  "90",
		ResourceDiskThresholdKey: "90",
		ResourceConsecutiveKey:   "3",
	} {
		if err := svc.Set(ctx, k, v); err != nil {
			t.Fatalf("set %s: %v", k, err)
		}
	}
	node := newOnlineNode(t, db, "node-01")
	now := time.Now()
	metric := &entity.ServerMetric{
		ServerID:  node.ID,
		CPUUsage:  95,
		MemUsage:  10,
		DiskUsage: 10,
		CreatedAt: now.Add(-10 * time.Second),
	}
	if err := db.Create(metric).Error; err != nil {
		t.Fatalf("create metric: %v", err)
	}

	m := NewResourceMonitor(db, svc)
	var mu sync.Mutex
	var notices []capturedNotice
	m.notify = func(_ context.Context, name string, vars map[string]string) error {
		mu.Lock()
		defer mu.Unlock()
		cp := make(map[string]string, len(vars))
		for k, v := range vars {
			cp[k] = v
		}
		notices = append(notices, capturedNotice{name: name, vars: cp})
		return nil
	}

	for i := 0; i < 2; i++ {
		if err := m.scan(ctx, now); err != nil {
			t.Fatalf("scan %d: %v", i, err)
		}
	}
	if len(notices) != 0 {
		t.Fatalf("consecutive < 3 must not alert, got %d", len(notices))
	}
	if err := m.scan(ctx, now); err != nil {
		t.Fatalf("scan 3: %v", err)
	}
	if len(notices) != 1 {
		t.Fatalf("expected 1 alert after 3 consecutive scans, got %d", len(notices))
	}
	if notices[0].name != tmplNameResourceAlert {
		t.Fatalf("alert template = %q, want %q", notices[0].name, tmplNameResourceAlert)
	}
	if notices[0].vars["node"] != "node-01" || notices[0].vars["metric"] != "CPU" ||
		notices[0].vars["value"] != "95.0" || notices[0].vars["threshold"] != "90" {
		t.Fatalf("unexpected alert vars: %+v", notices[0].vars)
	}
	// 持续超限不重复告警
	if err := m.scan(ctx, now); err != nil {
		t.Fatalf("scan 4: %v", err)
	}
	if len(notices) != 1 {
		t.Fatalf("staying over threshold must not re-alert, got %d", len(notices))
	}

	// 回落到阈值以下：连续 3 轮后发恢复通知
	if err := db.Model(&entity.ServerMetric{}).Where("id = ?", metric.ID).Update("cpu_usage", 10).Error; err != nil {
		t.Fatalf("update metric: %v", err)
	}
	for i := 0; i < 2; i++ {
		if err := m.scan(ctx, now); err != nil {
			t.Fatalf("recover scan %d: %v", i, err)
		}
	}
	if len(notices) != 1 {
		t.Fatalf("recovery must also wait for consecutive samples, got %d", len(notices))
	}
	if err := m.scan(ctx, now); err != nil {
		t.Fatalf("recover scan 3: %v", err)
	}
	if len(notices) != 2 || notices[1].name != tmplNameResourceRecovered {
		t.Fatalf("expected recovery notice, got %+v", notices)
	}
	if notices[1].vars["value"] != "10.0" {
		t.Fatalf("recovery vars: %+v", notices[1].vars)
	}
}

func TestResourceAlertDisabledByDefault(t *testing.T) {
	ctx := context.Background()
	db, svc := newResourceMonitorTestEnv(t)
	node := newOnlineNode(t, db, "node-01")
	now := time.Now()
	if err := db.Create(&entity.ServerMetric{ServerID: node.ID, CPUUsage: 99, MemUsage: 99, DiskUsage: 99, CreatedAt: now}).Error; err != nil {
		t.Fatalf("create metric: %v", err)
	}
	m := NewResourceMonitor(db, svc)
	called := false
	m.notify = func(context.Context, string, map[string]string) error {
		called = true
		return nil
	}
	if err := m.scan(ctx, now); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if called {
		t.Fatal("disabled resource alert must not send notifications")
	}
}

func TestResourceAlertSkipsStaleOfflineLocal(t *testing.T) {
	ctx := context.Background()
	db, svc := newResourceMonitorTestEnv(t)
	for k, v := range map[string]string{
		ResourceAlertEnabledKey: "true",
		ResourceConsecutiveKey:  "1",
	} {
		if err := svc.Set(ctx, k, v); err != nil {
			t.Fatalf("set %s: %v", k, err)
		}
	}
	now := time.Now()

	online := newOnlineNode(t, db, "stale-node")
	if err := db.Create(&entity.ServerMetric{ServerID: online.ID, CPUUsage: 99, CreatedAt: now.Add(-10 * time.Minute)}).Error; err != nil {
		t.Fatalf("create stale metric: %v", err)
	}

	offline := &entity.NodeServer{Name: "offline-node", Hostname: "offline-node", AgentStatus: entity.AgentStatusOffline, Enabled: true}
	if err := db.Create(offline).Error; err != nil {
		t.Fatalf("create offline node: %v", err)
	}
	if err := db.Create(&entity.ServerMetric{ServerID: offline.ID, CPUUsage: 99, CreatedAt: now}).Error; err != nil {
		t.Fatalf("create offline metric: %v", err)
	}

	local := &entity.NodeServer{Name: "local", Hostname: "local", AgentStatus: entity.AgentStatusOnline, IsLocal: true, Enabled: true}
	if err := db.Create(local).Error; err != nil {
		t.Fatalf("create local node: %v", err)
	}
	if err := db.Create(&entity.ServerMetric{ServerID: local.ID, CPUUsage: 99, CreatedAt: now}).Error; err != nil {
		t.Fatalf("create local metric: %v", err)
	}

	m := NewResourceMonitor(db, svc)
	called := false
	m.notify = func(context.Context, string, map[string]string) error {
		called = true
		return nil
	}
	if err := m.scan(ctx, now); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if called {
		t.Fatal("stale metric / offline node / local node must not trigger alerts")
	}
}

func TestResourceAlertMultipleMetricsIndependent(t *testing.T) {
	ctx := context.Background()
	db, svc := newResourceMonitorTestEnv(t)
	for k, v := range map[string]string{
		ResourceAlertEnabledKey:  "true",
		ResourceCPUThresholdKey:  "90",
		ResourceMemThresholdKey:  "80",
		ResourceDiskThresholdKey: "70",
		ResourceConsecutiveKey:   "1",
	} {
		if err := svc.Set(ctx, k, v); err != nil {
			t.Fatalf("set %s: %v", k, err)
		}
	}
	node := newOnlineNode(t, db, "node-02")
	now := time.Now()
	if err := db.Create(&entity.ServerMetric{ServerID: node.ID, CPUUsage: 91, MemUsage: 85, DiskUsage: 75, CreatedAt: now}).Error; err != nil {
		t.Fatalf("create metric: %v", err)
	}
	m := NewResourceMonitor(db, svc)
	var names []string
	m.notify = func(_ context.Context, name string, vars map[string]string) error {
		names = append(names, vars["metric"])
		return nil
	}
	if err := m.scan(ctx, now); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(names) != 3 || names[0] != "CPU" || names[1] != "Memory" || names[2] != "Disk" {
		t.Fatalf("expected independent alerts for CPU/Memory/Disk, got %v", names)
	}
}
