package brand

import "testing"

// Get is nil for a provider with no bundled logo.
func TestGetMissing(t *testing.T) {
	if Get("nope") != nil {
		t.Error("Get found a logo for an unknown id")
	}
	if Has("nope") {
		t.Error("Has true for an unknown id")
	}
}

// Every bundled logo must parse in id order.
func TestEveryLogoParses(t *testing.T) {
	for _, id := range Names() {
		if Get(id) == nil {
			t.Errorf("Get nil for bundled id %q", id)
		}
	}
}

// Lookup is case-insensitive for bundled ids.
func TestLookupCaseFold(t *testing.T) {
	if !Has("OpenAI") || Get("OpenAI") == nil {
		t.Error("lookup failed for mixed-case openai")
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
