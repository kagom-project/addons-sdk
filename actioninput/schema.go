// Package actioninput implements game.action-input.v1 without network access.
package actioninput

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"unicode/utf8"

	"github.com/kagom-project/addons-sdk/combatconfig"
)

const Profile = "game.action-input.v1"
const MaxPayload = 16 * 1024

type node struct {
	kind, gameType string
	properties     map[string]*node
	required       map[string]bool
	items          *node
	min, max       int
	lo, hi         int64
	enum           map[string]bool
	defaultValue   any
	hasDefault     bool
}
type Schema struct{ root *node }

func invalid() error { return fmt.Errorf("invalid action input/schema") }

func Compile(profile string, raw []byte) (*Schema, error) {
	if profile != Profile || len(raw) > 65536 || !utf8.Valid(raw) {
		return nil, invalid()
	}
	var value any
	if combatconfig.Decode(raw, &value) != nil {
		return nil, invalid()
	}
	count := 0
	n, err := compile(value, 0, &count)
	if err != nil || n.kind != "object" {
		return nil, invalid()
	}
	return &Schema{n}, nil
}

func compile(v any, depth int, count *int) (*node, error) {
	*count++
	if depth > 16 || *count > 512 {
		return nil, invalid()
	}
	m, ok := v.(map[string]any)
	if !ok {
		return nil, invalid()
	}
	kind, ok := m["type"].(string)
	if !ok {
		return nil, invalid()
	}
	n := &node{kind: kind, lo: math.MinInt64, hi: math.MaxInt64}
	allowed := map[string]bool{"type": true, "title": true, "description": true, "default": true}
	for _, name := range []string{"title", "description"} {
		if v, exists := m[name]; exists {
			s, ok := v.(string)
			if !ok || len(s) > 4096 {
				return nil, invalid()
			}
		}
	}
	if depth == 0 {
		allowed["$schema"] = true
		if v, exists := m["$schema"]; exists && v != "https://json-schema.org/draft/2020-12/schema" {
			return nil, invalid()
		}
	}
	metadataInt := func(key string, fallback, cap int) (int, error) {
		v, exists := m[key]
		if !exists {
			return fallback, nil
		}
		f, ok := v.(float64)
		if !ok || f < 0 || f > float64(cap) || math.Trunc(f) != f {
			return 0, invalid()
		}
		return int(f), nil
	}
	switch kind {
	case "object":
		for _, k := range []string{"properties", "required", "additionalProperties"} {
			allowed[k] = true
		}
		if m["additionalProperties"] != false {
			return nil, invalid()
		}
		props := map[string]any{}
		if value, exists := m["properties"]; exists {
			var ok bool
			props, ok = value.(map[string]any)
			if !ok {
				return nil, invalid()
			}
		}
		if len(props) > 64 {
			return nil, invalid()
		}
		n.properties = map[string]*node{}
		n.required = map[string]bool{}
		for k, v := range props {
			if k == "" || len(k) > 128 {
				return nil, invalid()
			}
			child, err := compile(v, depth+1, count)
			if err != nil {
				return nil, err
			}
			n.properties[k] = child
		}
		if req, exists := m["required"]; exists {
			list, ok := req.([]any)
			if !ok {
				return nil, invalid()
			}
			for _, v := range list {
				k, ok := v.(string)
				if !ok || n.properties[k] == nil || n.required[k] || n.properties[k].hasDefault {
					return nil, invalid()
				}
				n.required[k] = true
			}
		}
	case "array":
		for _, k := range []string{"items", "minItems", "maxItems"} {
			allowed[k] = true
		}
		var err error
		n.items, err = compile(m["items"], depth+1, count)
		if err != nil {
			return nil, err
		}
		n.min, err = metadataInt("minItems", 0, 64)
		if err != nil {
			return nil, err
		}
		n.max, err = metadataInt("maxItems", 64, 64)
		if err != nil {
			return nil, err
		}
		if n.min > n.max {
			return nil, invalid()
		}
	case "string":
		for _, k := range []string{"minLength", "maxLength", "enum", "x-gameType", "x-minInt64", "x-maxInt64"} {
			allowed[k] = true
		}
		var err error
		n.min, err = metadataInt("minLength", 0, 4096)
		if err != nil {
			return nil, err
		}
		n.max, err = metadataInt("maxLength", 4096, 4096)
		if err != nil {
			return nil, err
		}
		if n.min > n.max {
			return nil, invalid()
		}
		if v, exists := m["x-gameType"]; exists {
			n.gameType, ok = v.(string)
			if !ok || (n.gameType != "actor_ref" && n.gameType != "stat_ref" && n.gameType != "int64") {
				return nil, invalid()
			}
		}
		for _, k := range []string{"x-minInt64", "x-maxInt64"} {
			if v, exists := m[k]; exists {
				if n.gameType != "int64" {
					return nil, invalid()
				}
				s, ok := v.(string)
				if !ok {
					return nil, invalid()
				}
				num, err := integer(s)
				if err != nil {
					return nil, err
				}
				if k == "x-minInt64" {
					n.lo = num
				} else {
					n.hi = num
				}
			}
		}
		if n.lo > n.hi {
			return nil, invalid()
		}
		if v, exists := m["enum"]; exists {
			if n.gameType != "" {
				return nil, invalid()
			}
			list, ok := v.([]any)
			if !ok || len(list) == 0 || len(list) > 64 {
				return nil, invalid()
			}
			n.enum = map[string]bool{}
			for _, v := range list {
				s, ok := v.(string)
				if !ok || n.enum[s] || utf8.RuneCountInString(s) < n.min || utf8.RuneCountInString(s) > n.max {
					return nil, invalid()
				}
				n.enum[s] = true
			}
		}
	case "boolean":
	default:
		return nil, invalid()
	}
	for k := range m {
		if !allowed[k] {
			return nil, invalid()
		}
	}
	if v, exists := m["default"]; exists {
		if _, err := apply(n, v, true, 0); err != nil {
			return nil, err
		}
		n.defaultValue = v
		n.hasDefault = true
	}
	return n, nil
}

var reference = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_.-]{0,127}$`)

func integer(s string) (int64, error) {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || strconv.FormatInt(n, 10) != s {
		return 0, invalid()
	}
	return n, nil
}

func apply(n *node, v any, fromDefault bool, depth int) (any, error) {
	if depth > 16 {
		return nil, invalid()
	}
	switch n.kind {
	case "object":
		m, ok := v.(map[string]any)
		if !ok || len(m) > 64 {
			return nil, invalid()
		}
		out := map[string]any{}
		for k := range m {
			if n.properties[k] == nil {
				return nil, invalid()
			}
		}
		for k, c := range n.properties {
			value, exists := m[k]
			isDefault := fromDefault
			if !exists {
				if n.required[k] {
					return nil, invalid()
				}
				if !c.hasDefault {
					continue
				}
				value = c.defaultValue
				isDefault = true
			}
			normal, err := apply(c, value, isDefault, depth+1)
			if err != nil {
				return nil, err
			}
			out[k] = normal
		}
		return out, nil
	case "array":
		list, ok := v.([]any)
		if !ok || len(list) < n.min || len(list) > n.max {
			return nil, invalid()
		}
		out := make([]any, len(list))
		for i, item := range list {
			value, err := apply(n.items, item, fromDefault, depth+1)
			if err != nil {
				return nil, err
			}
			out[i] = value
		}
		return out, nil
	case "string":
		s, ok := v.(string)
		if !ok || !utf8.ValidString(s) || utf8.RuneCountInString(s) < n.min || utf8.RuneCountInString(s) > n.max || (n.enum != nil && !n.enum[s]) {
			return nil, invalid()
		}
		if n.gameType == "int64" {
			num, err := integer(s)
			if err != nil || num < n.lo || num > n.hi {
				return nil, invalid()
			}
		}
		if n.gameType == "actor_ref" || n.gameType == "stat_ref" {
			if fromDefault || !reference.MatchString(s) {
				return nil, invalid()
			}
		}
		return s, nil
	case "boolean":
		if b, ok := v.(bool); ok {
			return b, nil
		}
	}
	return nil, invalid()
}

// Normalize validates, applies fixed defaults, and deterministically orders keys.
// It deliberately preserves omitted objects, array order, and string contents.
func (s *Schema) Normalize(raw []byte) ([]byte, error) {
	if len(raw) > MaxPayload || !utf8.Valid(raw) {
		return nil, invalid()
	}
	var value any
	if combatconfig.Decode(raw, &value) != nil {
		return nil, invalid()
	}
	normal, err := apply(s.root, value, false, 0)
	if err != nil {
		return nil, err
	}
	out, err := json.Marshal(normal)
	if err != nil || len(out) > MaxPayload {
		return nil, invalid()
	}
	return out, nil
}
func (s *Schema) IsActorField(name string) bool {
	n := s.root.properties[name]
	return n != nil && n.gameType == "actor_ref"
}
