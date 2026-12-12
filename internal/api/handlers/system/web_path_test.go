package system

import "testing"

func TestNormalizeWebPath(t *testing.T) {
	valid := map[string]string{
		"":              "/",
		"/":             "/",
		"/a7x9k2m8p":    "/a7x9k2m8p",
		"/panel-2_test": "/panel-2_test",
	}
	for in, want := range valid {
		got, err := normalizeWebPath(in)
		if err != nil {
			t.Errorf("normalizeWebPath(%q) error: %v", in, err)
			continue
		}
		if got != want {
			t.Errorf("normalizeWebPath(%q) = %q, want %q", in, got, want)
		}
	}

	invalid := []string{
		"panel",
		"/bad path",
		"/bad/path",
		"/api",
		"/API",
		"/p",
		"/sub",
		"/init",
		"/static",
		"/assets",
		"/health",
	}
	for _, in := range invalid {
		if got, err := normalizeWebPath(in); err == nil {
			t.Errorf("normalizeWebPath(%q) should fail, got %q", in, got)
		}
	}
}
