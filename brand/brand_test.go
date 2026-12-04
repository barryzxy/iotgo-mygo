package brand

import "testing"

// Get returns nil for a provider with no bundled logo.
func TestGetMissing(t *testing.T) {
	if Get("openai") != nil {
		t.Error("Get found a logo in an empty set")
	}
	if Has("openai") {
		t.Error("Has true for an empty set")
	}
}

// Names returns a defensive copy.
func TestNamesIsACopy(t *testing.T) {
	n := Names()
	if len(n) > 0 {
		n[0] = "changed"
		if Names()[0] == "changed" {
			t.Error("Names exposed its slice")
		}
	}
}

// Known entries need unique ids and names.
func TestKnownIsValid(t *testing.T) {
	seen := map[string]bool{}
	for _, b := range Known {
		if b.ID == "" || b.Name == "" {
			t.Fatalf("brand %q has empty id or name", b.ID)
		}
		if seen[b.ID] {
			t.Fatalf("duplicate brand id %q", b.ID)
		}
		seen[b.ID] = true
	}
}

// Lookup finds a known provider and misses others.
func TestLookup(t *testing.T) {
	if b, ok := Lookup("openai"); !ok || b.Name != "OpenAI" {
		t.Error("Lookup failed for openai")
	}
	if _, ok := Lookup("nope"); ok {
		t.Error("Lookup found unknown provider")
	}
}
