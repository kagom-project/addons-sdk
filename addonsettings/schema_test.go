package addonsettings

import "testing"

func TestSchemaValidation(t *testing.T) {
	base := Schema{Version: Version, AddonID: "example", Profile: "example.v1", Fields: []Field{{Key: "count", Label: "Count", Type: "integer", Min: 0, Max: 20}}}
	if err := base.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, f := range []Field{
		{Key: "constructor", Label: "x", Type: "integer", Min: 0, Max: 1},
		{Key: "count", Label: "x", Type: "html", Min: 0, Max: 1},
		{Key: "count", Label: "x", Type: "integer", Min: 2, Max: 1},
		{Key: "count", Label: "x", Type: "integer", Min: 0, Max: MaxSafeInteger + 1},
	} {
		s := base
		s.Fields = []Field{f}
		if s.Validate() == nil {
			t.Fatal("invalid field was accepted", f)
		}
	}
	s := base
	s.Fields = append(s.Fields, s.Fields[0])
	if s.Validate() == nil {
		t.Fatal("duplicate accepted")
	}
}
