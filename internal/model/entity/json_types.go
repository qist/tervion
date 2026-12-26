package entity

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
)

// StringList stores []string as JSON text in the database while exposing a JSON
// array in API responses. A nil list still marshals as [] (never null).
type StringList []string

func (l StringList) Value() (driver.Value, error) {
	if l == nil {
		return "[]", nil
	}
	b, err := json.Marshal([]string(l))
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

func (l *StringList) Scan(value interface{}) error {
	if value == nil {
		*l = StringList{}
		return nil
	}
	var raw []byte
	switch v := value.(type) {
	case []byte:
		raw = v
	case string:
		raw = []byte(v)
	default:
		return fmt.Errorf("unsupported StringList scan type %T", value)
	}
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		*l = StringList{}
		return nil
	}
	var items []string
	if err := json.Unmarshal(raw, &items); err != nil {
		// Older rows may contain a JSON-encoded array inside a JSON string.
		var encoded string
		if err2 := json.Unmarshal(raw, &encoded); err2 != nil {
			return fmt.Errorf("StringList scan: value is not a JSON string array: %w", err)
		}
		if err3 := json.Unmarshal([]byte(encoded), &items); err3 != nil {
			return fmt.Errorf("StringList scan: encoded value is not a JSON string array: %w", err3)
		}
	}
	if items == nil {
		items = []string{}
	}
	*l = StringList(items)
	return nil
}

// MarshalJSON ensures nil StringList values serialize as [] instead of null.
func (l StringList) MarshalJSON() ([]byte, error) {
	if l == nil {
		return []byte("[]"), nil
	}
	return json.Marshal([]string(l))
}

// Int64List stores []int64 as JSON text in the database while exposing an array in the API.
type Int64List []int64

func (l Int64List) Value() (driver.Value, error) {
	if l == nil {
		return "[]", nil
	}
	b, err := json.Marshal([]int64(l))
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

func (l *Int64List) Scan(value interface{}) error {
	if value == nil {
		*l = Int64List{}
		return nil
	}
	var raw []byte
	switch v := value.(type) {
	case []byte:
		raw = v
	case string:
		raw = []byte(v)
	default:
		return fmt.Errorf("unsupported Int64List scan type %T", value)
	}
	if strings.TrimSpace(string(raw)) == "" || strings.TrimSpace(string(raw)) == "null" {
		*l = Int64List{}
		return nil
	}
	var items []int64
	if err := json.Unmarshal(raw, &items); err != nil {
		// Older rows may contain a JSON-encoded array inside a JSON string.
		var str string
		if err2 := json.Unmarshal(raw, &str); err2 != nil {
			return fmt.Errorf("Int64List scan: value is not a JSON integer array: %w", err)
		}
		if err3 := json.Unmarshal([]byte(str), &items); err3 != nil {
			return fmt.Errorf("Int64List scan: encoded value is not a JSON integer array: %w", err3)
		}
	}
	if items == nil {
		items = []int64{}
	}
	*l = Int64List(items)
	return nil
}
