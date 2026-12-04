package tonal

import "testing"

// Presets returns a copy that callers cannot edit.
func TestPresetsCopy(t *testing.T) {
	got := Presets()
	if len(got) == 0 {
		t.Fatal("expected presets")
	}
	got[0].Name = "mutated"
	if Presets()[0].Name == "mutated" {
		t.Error("internal list was edited")
	}
}

// ByName finds known ids and rejects unknown ones.
func TestByName(t *testing.T) {
	if _, ok := ByName("indigo"); !ok {
		t.Error("indigo missing")
	}
	if _, ok := ByName("nope"); ok {
		t.Error("unknown id matched")
	}
}

// LightNamed and DarkNamed set the matching mode.
func TestNamedBuild(t *testing.T) {
	l, ok := LightNamed("blue")
	if !ok || l.Dark {
		t.Fatal("blue light build failed")
	}
	d, ok := DarkNamed("blue")
	if !ok || !d.Dark {
		t.Fatal("blue dark build failed")
	}
	if l.Accent == d.Accent {
		t.Error("accent should adapt to mode")
	}
	if _, ok := LightNamed("nope"); ok {
		t.Error("unknown id built a theme")
	}
}
