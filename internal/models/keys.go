package models

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
)

// UnknownKeys describes every key resb ignores, at any depth: a misspelled
// "templte" or "startdate", or a JSON Resume field resb has no use for.
// Array entries share one path, so "work.startdate" is reported once however
// many jobs have it. Keys starting with "$", such as "$schema", are skipped.
func UnknownKeys(data []byte) ([]string, error) {
	var root map[string]json.RawMessage
	if err := json.Unmarshal(data, &root); err != nil {
		return nil, err
	}
	found := map[string]bool{}
	walk(root, reflect.TypeFor[Resume](), "", found)

	var unknown []string
	for desc := range found {
		unknown = append(unknown, desc)
	}
	slices.Sort(unknown)
	return unknown, nil
}

// walk records the keys of obj that t has no field for, then goes into the
// objects and arrays of objects that t does know.
func walk(obj map[string]json.RawMessage, t reflect.Type, prefix string, found map[string]bool) {
	fields := map[string]reflect.Type{}
	for f := range t.Fields() {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		fields[name] = f.Type
	}

	for key, raw := range obj {
		ft, ok := fields[key]
		if !ok {
			if !strings.HasPrefix(key, "$") {
				found[describe(prefix, key, fields)] = true
			}
			continue
		}
		for ft.Kind() == reflect.Pointer {
			ft = ft.Elem()
		}
		switch {
		case ft.Kind() == reflect.Struct:
			var child map[string]json.RawMessage
			if json.Unmarshal(raw, &child) == nil {
				walk(child, ft, prefix+key+".", found)
			}
		case ft.Kind() == reflect.Slice && ft.Elem().Kind() == reflect.Struct:
			var items []map[string]json.RawMessage
			if json.Unmarshal(raw, &items) == nil {
				for _, item := range items {
					walk(item, ft.Elem(), prefix+key+".", found)
				}
			}
		}
	}
}

// describe names an unknown key and, when it is easy to tell, what was meant.
func describe(prefix, key string, fields map[string]reflect.Type) string {
	desc := fmt.Sprintf("%q", prefix+key)
	if prefix == "" && (key == "template" || key == "lang") {
		return desc + fmt.Sprintf(`, did you mean "meta": {"%s": ...}?`, key)
	}
	for name := range fields {
		if strings.EqualFold(name, key) {
			return desc + fmt.Sprintf(", did you mean %q?", name)
		}
	}
	return desc
}
