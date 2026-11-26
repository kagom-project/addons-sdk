package actioninput

import (
	"strings"
	"testing"
)

func TestProfileNormalizesDefaultsAndPreservesMeaning(t *testing.T) {
	empty, err := Compile(Profile, []byte(`{"type":"object","additionalProperties":false}`))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := empty.Normalize([]byte(`{}`)); err != nil || string(got) != "{}" {
		t.Fatal(string(got), err)
	}
	raw := `{"type":"object","properties":{"target":{"type":"string","x-gameType":"actor_ref"},"amount":{"type":"string","x-gameType":"int64","default":"9223372036854775807"},"enabled":{"type":"boolean","default":false},"options":{"type":"object","properties":{"mode":{"type":"string","enum":["hit","miss"],"default":"hit"}},"additionalProperties":false},"list":{"type":"array","items":{"type":"string"},"maxItems":2}},"required":["target"],"additionalProperties":false}`
	s, err := Compile(Profile, []byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	a, err := s.Normalize([]byte(`{ "target":"actor-A", "list":["b","a"] }`))
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.Normalize([]byte(`{"enabled":false,"list":["b","a"],"target":"actor-A","amount":"9223372036854775807"}`))
	if err != nil || string(a) != string(b) {
		t.Fatal(string(a), string(b), err)
	}
	if strings.Contains(string(a), "options") {
		t.Fatal("created omitted object")
	}
	c, err := s.Normalize([]byte(`{"target":"actor-A","options":{}}`))
	if err != nil || !strings.Contains(string(c), `"mode":"hit"`) {
		t.Fatal(string(c), err)
	}
	for _, input := range []string{
		`{"target":"actor-A","target":"actor-B"}`, `{"target":null}`, `{}`, `{"target":"actor-A","amount":10}`, `{"target":"actor-A","extra":true}`,
		`{"target":"actor-A","enabled":"false"}`, `{"target":"actor-A","list":["a","b","c"]}`,
		`{"target":"actor-A","amount":"9223372036854775808"}`, `{"target":"actor-A","amount":"01"}`, `{"target":"actor-A","amount":"-0"}`, `{"target":"actor-A","amount":"1e1"}`,
	} {
		if _, err := s.Normalize([]byte(input)); err == nil {
			t.Fatalf("accepted %s", input)
		}
	}
}

func TestProfileRejectsUnsupportedOrContradictorySchema(t *testing.T) {
	base := `{"type":"object","properties":{"value":{"type":"string"}},"additionalProperties":false}`
	for name, raw := range map[string]string{
		"unknown keyword":          strings.Replace(base, `"type":"object"`, `"type":"object","$ref":"https://example.invalid/schema"`, 1),
		"duplicate":                strings.Replace(base, `"type":"object"`, `"type":"object","type":"object"`, 1),
		"unknown type":             strings.Replace(base, `"type":"string"`, `"type":"integer"`, 1),
		"union":                    strings.Replace(base, `"type":"string"`, `"type":["string","null"]`, 1),
		"bad required":             strings.Replace(base, `"additionalProperties":false`, `"required":["missing"],"additionalProperties":false`, 1),
		"unknown fields":           strings.Replace(base, `"additionalProperties":false`, `"additionalProperties":true`, 1),
		"required default":         `{"type":"object","properties":{"value":{"type":"string","default":"x"}},"required":["value"],"additionalProperties":false}`,
		"reference default":        strings.Replace(base, `"type":"string"`, `"type":"string","x-gameType":"actor_ref","default":"actor-A"`, 1),
		"nested reference default": `{"type":"object","properties":{"value":{"type":"object","properties":{"ref":{"type":"string","x-gameType":"actor_ref"}},"required":["ref"],"additionalProperties":false,"default":{"ref":"actor-A"}}},"additionalProperties":false}`,
		"bad bounds":               strings.Replace(base, `"type":"string"`, `"type":"string","x-gameType":"int64","x-minInt64":"10","x-maxInt64":"2"`, 1),
		"bounds on string":         strings.Replace(base, `"type":"string"`, `"type":"string","x-minInt64":"1"`, 1),
		"numeric bounds":           strings.Replace(base, `"type":"string"`, `"type":"string","x-gameType":"int64","x-minInt64":1`, 1),
		"bad default":              strings.Replace(base, `"type":"string"`, `"type":"string","enum":["x"],"default":"y"`, 1),
		"expands limit":            strings.Replace(base, `"type":"string"`, `"type":"string","maxLength":999999`, 1),
		"foreign schema":           strings.Replace(base, `"type":"object"`, `"$schema":"https://example.invalid/schema","type":"object"`, 1),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Compile(Profile, []byte(raw)); err == nil {
				t.Fatal("accepted invalid schema")
			}
		})
	}
	if _, err := Compile("unknown", []byte(base)); err == nil {
		t.Fatal("unknown profile")
	}
}
