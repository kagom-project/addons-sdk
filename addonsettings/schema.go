// Package addonsettings defines a presentation-only settings contract.
package addonsettings

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

const Version = "addon.settings.v1"
const MaxSafeInteger int64 = 9007199254740991

var identifier = regexp.MustCompile("^[A-Za-z][A-Za-z0-9_-]{0,63}$")

type Field struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Type  string `json:"type"`
	Min   int64  `json:"min"`
	Max   int64  `json:"max"`
}
type Schema struct {
	Version string  `json:"version"`
	AddonID string  `json:"addonId"`
	Profile string  `json:"profile"`
	Fields  []Field `json:"fields"`
}

func (s Schema) Validate() error {
	if s.Version != Version || !identifier.MatchString(s.AddonID) || len(s.Profile) == 0 || len(s.Profile) > 128 || len(s.Fields) == 0 || len(s.Fields) > 64 {
		return fmt.Errorf("invalid settings schema")
	}
	seen := map[string]bool{}
	for _, f := range s.Fields {
		if !identifier.MatchString(f.Key) || f.Key == "constructor" || f.Key == "prototype" || seen[f.Key] || strings.TrimSpace(f.Label) == "" || utf8.RuneCountInString(f.Label) > 120 || (f.Type != "integer" && f.Type != "decimal-string") || f.Min < -MaxSafeInteger || f.Max > MaxSafeInteger || f.Min > f.Max {
			return fmt.Errorf("invalid settings field")
		}
		seen[f.Key] = true
	}
	return nil
}
