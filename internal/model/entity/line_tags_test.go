package entity

import "testing"

func TestNormalizeLineParam(t *testing.T) {
	if got := NormalizeLineParam("  HK-CN2  "); got != "HK-CN2" {
		t.Fatalf("custom line = %q", got)
	}
	if got := NormalizeLineParam("电信"); got != "电信" {
		t.Fatalf("chinese line = %q", got)
	}
	if got := NormalizeLineParam("Japan SoftBank"); got != "Japan SoftBank" {
		t.Fatalf("line with space = %q", got)
	}
	for _, bad := range []string{"", "   ", "a,b", "a;b", "line\nbreak", string(make([]rune, 65))} {
		if got := NormalizeLineParam(bad); got != "" {
			t.Errorf("NormalizeLineParam(%q)=%q, want empty", bad, got)
		}
	}
}

func TestNormalizeLineTags(t *testing.T) {
	cases := map[string]string{
		"":                            "",
		"telecom":                     "telecom",
		"mobile,telecom":              "mobile,telecom",
		"unicom; telecom ;UNICOM":     "unicom,telecom",
		"电信,联通,移动":                    "电信,联通,移动",
		"HK-CN2, 日本 SoftBank ,HK-cn2": "HK-CN2,日本 SoftBank",
		"a,,b":                        "a,b",
	}
	for in, want := range cases {
		if got := NormalizeLineTags(in); got != want {
			t.Errorf("NormalizeLineTags(%q)=%q, want %q", in, got, want)
		}
	}
}

func TestLineTagsContain(t *testing.T) {
	if !LineTagsContain("telecom,unicom", "telecom") {
		t.Error("tag set containing line must match")
	}
	if !LineTagsContain("HK-CN2", "hk-cn2") {
		t.Error("line match must be case-insensitive")
	}
	if !LineTagsContain("电信", "电信") {
		t.Error("chinese custom line must match")
	}
	if LineTagsContain("telecom", "unicom") {
		t.Error("other-line-only tags must not match")
	}
	if LineTagsContain("telecom", "") {
		t.Error("empty line must not match")
	}
	if LineTagsContain("", "telecom") {
		t.Error("empty tags must not match")
	}
}
