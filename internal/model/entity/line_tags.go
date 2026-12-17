package entity

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// 订阅线路标签：自由文本（可手动添加任意线路名），逗号分隔存储。
// 常见三网名称（telecom/unicom/mobile）仅作为前端建议项，不是硬限制。
// 用于「分享域名 → 直连访问」入口（share_domain_configs.line_tags），
// 驱动订阅按 ?line= 选择对应的直连访问入口，与展示用 server_tags 无关。
const (
	LineTagTelecom  = "telecom"
	LineTagUnicom   = "unicom"
	LineTagMobile   = "mobile"
	maxLineTagRunes = 64
)

// NormalizeLineTag 校验并裁剪单个线路名。
// 规则：非空、合法 UTF-8、≤64 字符、不含控制字符与逗号/分号（作为存储分隔符）。
// 保留原始大小写与内部空格（如 "HK CN2"）；比较时大小写不敏感。
func NormalizeLineTag(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" || !utf8.ValidString(s) || utf8.RuneCountInString(s) > maxLineTagRunes {
		return ""
	}
	for _, r := range s {
		if unicode.IsControl(r) || r == ',' || r == ';' || r == '，' || r == '；' {
			return ""
		}
	}
	return s
}

// NormalizeLineParam 把订阅查询参数 ?line= 归一（去除首尾空白并校验）；非法返回 ""。
func NormalizeLineParam(raw string) string {
	return NormalizeLineTag(raw)
}

// NormalizeLineTags 归一线路标签（逗号/分号/中文逗号分隔）：
// 修剪空白、丢弃非法值、按大小写不敏感去重（保留首次出现的写法与顺序）。
func NormalizeLineTags(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	seen := make(map[string]bool)
	out := make([]string, 0)
	for _, part := range strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ';' || r == '，' || r == '；'
	}) {
		tag := NormalizeLineTag(part)
		if tag == "" {
			continue
		}
		key := strings.ToLower(tag)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, tag)
	}
	return strings.Join(out, ",")
}

// LineTagsContain 判断已归一化的标签串是否包含指定线路（大小写不敏感）。
func LineTagsContain(tags, line string) bool {
	line = strings.TrimSpace(line)
	if line == "" {
		return false
	}
	for _, t := range strings.Split(tags, ",") {
		if strings.EqualFold(strings.TrimSpace(t), line) {
			return true
		}
	}
	return false
}
