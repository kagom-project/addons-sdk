// Package combatconfig defines the small, versioned wire settings used by the
// configured combat development slice. It does not import Core or a database.
package combatconfig

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
)

// Integer preserves int64 precision at JSON boundaries and rejects coercion.
type Integer int64

func (v Integer) MarshalJSON() ([]byte, error) { return json.Marshal(strconv.FormatInt(int64(v), 10)) }
func (v *Integer) UnmarshalJSON(raw []byte) error {
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return fmt.Errorf("integer must be a decimal string")
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || strconv.FormatInt(n, 10) != s {
		return fmt.Errorf("invalid int64 decimal string")
	}
	*v = Integer(n)
	return nil
}

// Decode rejects unknown fields, duplicate keys, null and trailing documents.
// Size limits belong to the caller at the file/RPC boundary.
func Decode(raw []byte, dst any) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	depth := 0
	var scan func() error
	scan = func() error {
		depth++
		defer func() { depth-- }()
		if depth > 64 {
			return fmt.Errorf("JSON nesting exceeds limit")
		}
		t, err := d.Token()
		if err != nil {
			return err
		}
		if t == nil {
			return fmt.Errorf("null is not allowed")
		}
		delim, ok := t.(json.Delim)
		if !ok {
			return nil
		}
		switch delim {
		case '{':
			seen := map[string]bool{}
			for d.More() {
				k, err := d.Token()
				if err != nil {
					return err
				}
				key, ok := k.(string)
				if !ok || seen[key] {
					return fmt.Errorf("duplicate or invalid JSON key")
				}
				seen[key] = true
				if err := scan(); err != nil {
					return err
				}
			}
		case '[':
			for d.More() {
				if err := scan(); err != nil {
					return err
				}
			}
		default:
			return fmt.Errorf("unexpected JSON delimiter")
		}
		_, err = d.Token()
		return err
	}
	if err := scan(); err != nil {
		return err
	}
	if _, err := d.Token(); err != io.EOF {
		return fmt.Errorf("trailing JSON")
	}
	d = json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	return d.Decode(dst)
}

func Require(raw []byte, names ...string) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return err
	}
	for _, name := range names {
		if _, ok := fields[name]; !ok {
			return fmt.Errorf("missing field %s", name)
		}
	}
	return nil
}

type Rules struct {
	Profile     string  `json:"profile"`
	EnergyStat  string  `json:"energyStat"`
	HealthStat  string  `json:"healthStat"`
	EnergyFloor Integer `json:"energyFloor"`
	HealthFloor Integer `json:"healthFloor"`
	Cost        Integer `json:"cost"`
	Damage      Integer `json:"damage"`
}

func (r Rules) Validate() error {
	if r.Profile != "combat.rules.v1" || r.EnergyStat == "" || r.HealthStat == "" || r.EnergyStat == r.HealthStat || r.EnergyFloor < 0 || r.HealthFloor < 0 || r.Cost <= 0 || r.Damage <= 0 {
		return fmt.Errorf("invalid combat rules")
	}
	return nil
}
