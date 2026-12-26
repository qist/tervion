package entity

import (
	"encoding/json"
	"testing"
)

func TestStringListValueScanMarshal(t *testing.T) {
	val, err := StringList(nil).Value()
	if err != nil || val != "[]" {
		t.Fatalf("nil Value = %v, %v", val, err)
	}
	val, err = StringList{"client.suspend", "client.restore"}.Value()
	if err != nil || val != `["client.suspend","client.restore"]` {
		t.Fatalf("Value = %v, %v", val, err)
	}

	var l StringList
	if err := l.Scan([]byte(`["client.suspend"]`)); err != nil || len(l) != 1 || l[0] != "client.suspend" {
		t.Fatalf("Scan JSON array = %v, %v", l, err)
	}
	if err := l.Scan(`"[\"client.restore\"]"`); err != nil || len(l) != 1 || l[0] != "client.restore" {
		t.Fatalf("Scan stringified array = %v, %v", l, err)
	}
	for _, empty := range []any{nil, "", "null", []byte("null"), []byte(""), "  "} {
		if err := l.Scan(empty); err != nil || l == nil || len(l) != 0 {
			t.Errorf("Scan(%v) = %v, %v; want empty non-nil", empty, l, err)
		}
	}
	for _, bad := range []any{`{"a":1}`, `["client.suspend",1]`, `"not-json-array"`, `not-json`, `123`} {
		if err := l.Scan(bad); err == nil {
			t.Errorf("Scan(%v) = %v, nil; want error on invalid JSON array", bad, l)
		}
	}

	b, err := json.Marshal(StringList(nil))
	if err != nil || string(b) != "[]" {
		t.Fatalf("nil MarshalJSON = %s, %v", b, err)
	}
	b, err = json.Marshal(StringList{"client.suspend"})
	if err != nil || string(b) != `["client.suspend"]` {
		t.Fatalf("MarshalJSON = %s, %v", b, err)
	}
}

func TestInt64ListValueScanMarshal(t *testing.T) {
	var l Int64List
	if err := l.Scan([]byte(`[1,2,3]`)); err != nil || len(l) != 3 || l[0] != 1 || l[2] != 3 {
		t.Fatalf("Scan JSON array = %v, %v", l, err)
	}
	if err := l.Scan(`"[4,5]"`); err != nil || len(l) != 2 || l[0] != 4 || l[1] != 5 {
		t.Fatalf("Scan stringified array = %v, %v", l, err)
	}
	for _, empty := range []any{nil, "", "null", []byte("null"), []byte("")} {
		if err := l.Scan(empty); err != nil || l == nil || len(l) != 0 {
			t.Errorf("Scan(%v) = %v, %v; want empty non-nil", empty, l, err)
		}
	}
	for _, bad := range []any{`{"a":1}`, `["x"]`, `"not-json-array"`, `not-json`, `123`} {
		if err := l.Scan(bad); err == nil {
			t.Errorf("Scan(%v) = %v, nil; want error on invalid JSON array", bad, l)
		}
	}
}
