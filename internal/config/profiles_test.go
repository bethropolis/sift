package config

import "testing"

func TestOverlayCopiesAllModeTiers(t *testing.T) {
	dst := Profile{Modes: &ModesConfig{
		Full:       []string{"a.go"},
		Signatures: []string{"b.go"},
		Outline:    []string{"c.go"},
		Skip:       []string{"d.go"},
	}}
	src := Profile{Modes: &ModesConfig{
		Full:       []string{"e.go"},
		Signatures: []string{"f.go"},
		Outline:    []string{"g.go"},
		Skip:       []string{"h.go"},
	}}

	got := overlay(dst, src)
	want := []struct {
		name string
		got  []string
		want string
	}{
		{"full", got.Modes.Full, "e.go"},
		{"signatures", got.Modes.Signatures, "f.go"},
		{"outline", got.Modes.Outline, "g.go"},
		{"skip", got.Modes.Skip, "h.go"},
	}
	for _, tc := range want {
		if len(tc.got) != 1 || tc.got[0] != tc.want {
			t.Errorf("modes.%s = %v, want [%s]", tc.name, tc.got, tc.want)
		}
	}
}

func TestOverlayKeepsOutlineWhenSourceOmitsIt(t *testing.T) {
	dst := Profile{Modes: &ModesConfig{Outline: []string{"keep.go"}}}
	got := overlay(dst, Profile{Modes: &ModesConfig{Full: []string{"new.go"}}})

	if len(got.Modes.Outline) != 1 || got.Modes.Outline[0] != "keep.go" {
		t.Errorf("outline = %v, want [keep.go]", got.Modes.Outline)
	}
	if len(got.Modes.Full) != 1 || got.Modes.Full[0] != "new.go" {
		t.Errorf("full = %v, want [new.go]", got.Modes.Full)
	}
}
