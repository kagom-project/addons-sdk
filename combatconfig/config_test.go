package combatconfig

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func TestIntegerPreservesPrecisionAndRejectsCoercion(t *testing.T) {
	for _, v := range []int64{math.MinInt64, -1, 0, 9007199254740993, math.MaxInt64} {
		raw, err := json.Marshal(Integer(v))
		if err != nil {
			t.Fatal(err)
		}
		var got Integer
		if err := json.Unmarshal(raw, &got); err != nil || int64(got) != v {
			t.Fatal(v, got, err)
		}
	}
	for _, raw := range []string{`1`, `1.0`, `null`, `"+1"`, `"01"`, `"-0"`, `"1e2"`, `"9223372036854775808"`, `" 1"`} {
		var v Integer
		if err := json.Unmarshal([]byte(raw), &v); err == nil {
			t.Fatalf("accepted %s", raw)
		}
	}
}

func TestStrictDecode(t *testing.T) {
	for _, raw := range []string{`{"a":1,"a":2}`, `{"a":null}`, `{"b":1}`, `{} {}`, `null`, strings.Repeat("[", 65) + strings.Repeat("]", 65)} {
		var v struct {
			A int `json:"a"`
		}
		if err := Decode([]byte(raw), &v); err == nil {
			t.Fatalf("accepted %s", raw)
		}
	}
}
