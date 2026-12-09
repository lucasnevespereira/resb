package models

import (
	"encoding/json"
	"reflect"
	"sort"
	"strings"
)

// UnknownKeys lists top-level and meta keys that resb ignores, like a
// misspelled "templte". Keys starting with "$", such as "$schema", are skipped.
func UnknownKeys(data []byte) ([]string, error) {
	var root map[string]json.RawMessage
	if err := json.Unmarshal(data, &root); err != nil {
		return nil, err
	}
	unknown := unknownIn(root, reflect.TypeFor[Resume](), "")
	if raw, ok := root["meta"]; ok {
		var meta map[string]json.RawMessage
		if json.Unmarshal(raw, &meta) == nil {
			unknown = append(unknown, unknownIn(meta, reflect.TypeFor[Meta](), "meta.")...)
		}
	}
	sort.Strings(unknown)
	return unknown, nil
}

func unknownIn(obj map[string]json.RawMessage, t reflect.Type, prefix string) []string {
	known := map[string]bool{}
	for i := range t.NumField() {
		name, _, _ := strings.Cut(t.Field(i).Tag.Get("json"), ",")
		known[name] = true
	}
	var unknown []string
	for key := range obj {
		if !known[key] && !strings.HasPrefix(key, "$") {
			unknown = append(unknown, prefix+key)
		}
	}
	return unknown
}
