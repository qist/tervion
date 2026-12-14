package main

import (
	"encoding/json"
	"log"
	"path/filepath"

	coreconfigSvc "github.com/qist/tervion/internal/service/coreconfig"
)

// stripMissingGeoDataForLocalConfig 在 Agent 写运行配置前，按本机实际存在的
// 规则文件对面板下发的配置做一次降级。
//
// 面板生成配置时用的是面板自己的 <dataDir>/rules，无法代表远程节点：核心安装
// 失败后手工上传、规则推送失败、或用户误删节点规则文件时，配置里仍会带着
// geoip:private / geosite:* / local rule_set 引用，导致 xray / sing-box 启动时
// 整份拒载。规则仍在 DB，下一次同步/文件补齐后会自动恢复。
func stripMissingGeoDataForLocalConfig(data []byte, coreType, dataDir string) []byte {
	if len(data) == 0 || dataDir == "" {
		return data
	}
	switch coreType {
	case "xray", "singbox":
	default:
		return data
	}

	var cfg map[string]interface{}
	if err := json.Unmarshal(data, &cfg); err != nil || cfg == nil {
		return data
	}
	rulesDir := filepath.Join(dataDir, "rules")
	var changed int
	if coreType == "xray" {
		changed = coreconfigSvc.DropMissingXrayGeoData(cfg, rulesDir)
	} else {
		changed = coreconfigSvc.DropMissingSingboxLocalRuleSets(cfg, rulesDir)
	}
	if changed == 0 {
		return data
	}

	log.Printf("[Agent] %s: adjusted %d rule(s) referencing missing local rule files", coreType, changed)
	out, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return data
	}
	return out
}
