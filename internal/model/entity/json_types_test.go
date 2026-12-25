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
	for _, empty := range []any{nil, "", "null", []byte("null"), []byte("")} {
		if err := l.Scan(empty); err != nil || l == nil || len(l) != 0 {
			t.Errorf("Scan(%v) = %v, %v; want empty non-nil", empty, l, err)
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
