package flag

import (
	"testing"
	"unicode"
)

// Get is nil for a country with no bundled flag.
func TestGetMissing(t *testing.T) {
	if Get("ZZ") != nil {
		t.Error("Get found a flag for an unknown code")
	}
	if Has("ZZ") {
		t.Error("Has true for an unknown code")
	}
}

// Every bundled flag must parse in code order.
func TestEveryFlagParses(t *testing.T) {
	for _, code := range Names() {
		if Get(code) == nil {
			t.Errorf("Get nil for bundled code %q", code)
		}
	}
}

// Uppercase ISO codes resolve to lowercase files.
func TestGetIsCaseFold(t *testing.T) {
	if !Has("CN") || Get("CN") == nil {
		t.Error("uppercase CN did not resolve")
	}
}

// Country codes must be two uppercase letters.
func TestCodesAreISO(t *testing.T) {
	seen := map[string]bool{}
	for _, ct := range Countries {
		if len(ct.Code) != 2 || !unicode.IsUpper(rune(ct.Code[0])) || !unicode.IsUpper(rune(ct.Code[1])) {
			t.Fatalf("flag code %q is not two uppercase letters", ct.Code)
		}
		if ct.Name == "" || ct.Region == "" {
			t.Fatalf("flag %q has empty name or region", ct.Code)
		}
		if seen[ct.Code] {
			t.Fatalf("duplicate flag code %q", ct.Code)
		}
		seen[ct.Code] = true
	}
}

// Lookup returns the recorded country.
func TestLookup(t *testing.T) {
	if ct, ok := Lookup("CN"); !ok || ct.Name != "China" {
		t.Error("Lookup failed for CN")
	}
	if _, ok := Lookup("ZZ"); ok {
		t.Error("Lookup found unknown country")
	}
}

// CodeByName is the reverse of the seed table.
func TestCodeByName(t *testing.T) {
	if code, ok := CodeByName("China"); !ok || code != "CN" {
		t.Error("CodeByName failed for China")
	}
	if _, ok := CodeByName("Nowhere"); ok {
		t.Error("CodeByName found unknown name")
	}
}
