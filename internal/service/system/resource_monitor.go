package system

import (
	"context"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"

	"github.com/qist/tervion/internal/model/entity"
)

// 节点资源告警（CPU / 内存 / 磁盘持续超限）。
//
// 设计口径（见 /opt/corefusion-private/design/NOTIFY_WEBHOOK_RESOURCE_ALERT_DESIGN.md）：
//   - 总开关 monitor.resource_alert_enabled 默认关闭；关闭时不查询 server_metrics、不发通知；
//   - 数据源为 server_metrics 每节点最新一条（心跳/采集器写入），过期或节点离线则跳过；
//   - 连续 N 轮超过阈值才告警，连续 N 轮回落到阈值及以下才发恢复通知（状态仅存内存，重启重建基线）；
//   - 模板名固定中文：「节点资源告警」/「节点资源恢复」；模板未启停或渠道未配置时由 NotifyTemplate 静默跳过。

const (
	ResourceAlertEnabledKey  = "monitor.resource_alert_enabled"
	ResourceCPUThresholdKey  = "monitor.resource_cpu_percent"
	ResourceMemThresholdKey  = "monitor.resource_mem_percent"
	ResourceDiskThresholdKey = "monitor.resource_disk_percent"
	ResourceConsecutiveKey   = "monitor.resource_consecutive"

	defaultResourceCPUThreshold  = 90
	defaultResourceMemThreshold  = 90
	defaultResourceDiskThreshold = 90
	defaultResourceConsecutive   = 3

	tmplNameResourceAlert     = "节点资源告警"
	tmplNameResourceRecovered = "节点资源恢复"
)

// ResourceAlertSettings 是资源告警设置（每轮从 system_settings 读取，改完即时生效）。
type ResourceAlertSettings struct {
	Enabled       bool
	CPUThreshold  int
	MemThreshold  int
	DiskThreshold int
	Consecutive   int
}

// DefaultResourceAlertSettings 返回默认设置（默认关闭）。
func DefaultResourceAlertSettings() ResourceAlertSettings {
	return ResourceAlertSettings{
		Enabled:       false,
		CPUThreshold:  defaultResourceCPUThreshold,
		MemThreshold:  defaultResourceMemThreshold,
		DiskThreshold: defaultResourceDiskThreshold,
		Consecutive:   defaultResourceConsecutive,
	}
}

type resourceMetricState struct {
	alerting bool
	over     int
	under    int
}

type resourceTransition int

const (
	resourceTransitionNone resourceTransition = iota
	resourceTransitionAlert
	resourceTransitionRecovered
)

// ResourceMonitor 周期检查节点资源水位，持续超限时发告警、恢复时发通知。
type ResourceMonitor struct {
	db         *gorm.DB
	settingSvc *SettingService

	mu     sync.Mutex
	states map[int64]map[string]*resourceMetricState

	// notify 可注入（单测用）；为 nil 时走 NotifyTemplate。
	notify func(ctx context.Context, name string, vars map[string]string) error
}

// NewResourceMonitor creates a ResourceMonitor.
func NewResourceMonitor(db *gorm.DB, settingSvc *SettingService) *ResourceMonitor {
	return &ResourceMonitor{
		db:         db,
		settingSvc: settingSvc,
		states:     make(map[int64]map[string]*resourceMetricState),
	}
}

// StartResourceMonitor 启动资源告警循环（复用 monitor.node_interval_seconds 的检查频率）。
func StartResourceMonitor(ctx context.Context, db *gorm.DB, settingSvc *SettingService) {
	m := NewResourceMonitor(db, settingSvc)
	for {
		interval := monitorInterval(settingSvc)
		select {
		case <-ctx.Done():
			return
		case <-time.After(interval):
			if err := m.scan(ctx, time.Now()); err != nil {
				log.Printf("[resource-monitor] scan failed: %v", err)
			}
		}
	}
}

// monitorInterval 读取节点监控频率设置（每轮重读，改设置无需重启；下限 30s 防误配打爆）。
func monitorInterval(settingSvc *SettingService) time.Duration {
	interval := defaultMonitorInterval
	if settingSvc != nil {
		if v, err := settingSvc.GetByKey(context.Background(), MonitorIntervalSetting); err == nil && v != "" {
			if n, perr := strconv.Atoi(v); perr == nil && n > 0 {
				interval = time.Duration(n) * time.Second
			}
		}
	}
	if interval < minMonitorInterval {
		interval = minMonitorInterval
	}
	return interval
}

func loadResourceAlertSettings(ctx context.Context, settingSvc *SettingService) ResourceAlertSettings {
	settings := DefaultResourceAlertSettings()
	if settingSvc == nil {
		return settings
	}
	if v, err := settingSvc.GetByKey(ctx, ResourceAlertEnabledKey); err == nil {
		v = strings.TrimSpace(v)
		settings.Enabled = strings.EqualFold(v, "true") || v == "1"
	}
	readInt := func(key string, cur int) int {
		v, err := settingSvc.GetByKey(ctx, key)
		if err != nil {
			return cur
		}
		n, perr := strconv.Atoi(strings.TrimSpace(v))
		if perr != nil || n < 1 || n > 100 {
			return cur
		}
		return n
	}
	settings.CPUThreshold = readInt(ResourceCPUThresholdKey, settings.CPUThreshold)
	settings.MemThreshold = readInt(ResourceMemThresholdKey, settings.MemThreshold)
	settings.DiskThreshold = readInt(ResourceDiskThresholdKey, settings.DiskThreshold)
	if v, err := settingSvc.GetByKey(ctx, ResourceConsecutiveKey); err == nil {
		if n, perr := strconv.Atoi(strings.TrimSpace(v)); perr == nil && n >= 1 && n <= 60 {
			settings.Consecutive = n
		}
	}
	return settings
}

func (m *ResourceMonitor) notifyFunc() func(ctx context.Context, name string, vars map[string]string) error {
	if m.notify != nil {
		return m.notify
	}
	return NotifyTemplate
}

// scan 执行一轮资源检查。
func (m *ResourceMonitor) scan(ctx context.Context, now time.Time) error {
	settings := loadResourceAlertSettings(ctx, m.settingSvc)
	if !settings.Enabled {
		return nil
	}
	if m.db == nil {
		return nil
	}
	interval := monitorInterval(m.settingSvc)
	staleAfter := 3 * interval
	if staleAfter < 3*time.Minute {
		staleAfter = 3 * time.Minute
	}

	var nodes []entity.NodeServer
	if err := m.db.WithContext(ctx).Where("is_local = ?", false).Find(&nodes).Error; err != nil {
		return err
	}
	notify := m.notifyFunc()
	for i := range nodes {
		node := nodes[i]
		if node.AgentStatus != entity.AgentStatusOnline {
			continue
		}
		var metric entity.ServerMetric
		res := m.db.WithContext(ctx).
			Where("server_id = ?", node.ID).
			Order("created_at DESC").
			Limit(1).
			Find(&metric)
		if res.Error != nil || metric.ID == 0 {
			continue
		}
		if now.Sub(metric.CreatedAt) > staleAfter {
			continue
		}
		samples := []struct {
			name      string
			value     float64
			threshold int
		}{
			{"CPU", metric.CPUUsage, settings.CPUThreshold},
			{"Memory", metric.MemUsage, settings.MemThreshold},
			{"Disk", metric.DiskUsage, settings.DiskThreshold},
		}
		for _, smp := range samples {
			transition := m.applySample(node.ID, smp.name, smp.value, smp.threshold, settings.Consecutive)
			if transition == resourceTransitionNone {
				continue
			}
			tmplName := tmplNameResourceAlert
			if transition == resourceTransitionRecovered {
				tmplName = tmplNameResourceRecovered
			}
			vars := map[string]string{
				"node":      node.Name,
				"metric":    smp.name,
				"value":     strconv.FormatFloat(smp.value, 'f', 1, 64),
				"threshold": strconv.Itoa(smp.threshold),
				"time":      now.Format("2006-01-02 15:04:05"),
			}
			if err := notify(ctx, tmplName, vars); err != nil {
				log.Printf("[resource-monitor] %s for %s/%s failed: %v", tmplName, node.Name, smp.name, err)
			} else {
				log.Printf("[resource-monitor] %s sent for %s/%s (value=%.1f threshold=%d)", tmplName, node.Name, smp.name, smp.value, smp.threshold)
			}
		}
	}
	return nil
}

// applySample 推进单个节点 × 单个指标的状态机并返回是否发生告警/恢复跳变。
func (m *ResourceMonitor) applySample(serverID int64, metricName string, value float64, threshold, consecutive int) resourceTransition {
	if consecutive < 1 {
		consecutive = 1
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.states == nil {
		m.states = make(map[int64]map[string]*resourceMetricState)
	}
	byMetric := m.states[serverID]
	if byMetric == nil {
		byMetric = make(map[string]*resourceMetricState)
		m.states[serverID] = byMetric
	}
	st := byMetric[metricName]
	if st == nil {
		st = &resourceMetricState{}
		byMetric[metricName] = st
	}
	if value > float64(threshold) {
		st.over++
		st.under = 0
		if !st.alerting && st.over >= consecutive {
			st.alerting = true
			return resourceTransitionAlert
		}
		return resourceTransitionNone
	}
	st.under++
	st.over = 0
	if st.alerting && st.under >= consecutive {
		st.alerting = false
		return resourceTransitionRecovered
	}
	return resourceTransitionNone
}
