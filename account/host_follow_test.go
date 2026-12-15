package account

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// A 1.0 view is assembled once, so a host field the app writes elsewhere
// only reaches the face through a mirror that polls it back.

func TestAccessibilityFollowsHost(t *testing.T) {
	value := A11y{}
	tt := ui.NewTester(padded(func() { Accessibility(&value, AccessibilityOptions{}) }), 500, 320)
	settles(t, tt)
	a := hush(t, tt)
	value.ReduceMotion = true
	value.TextSize = 2
	moved(t, tt, a)
}

func TestAppearanceModeFollowsHost(t *testing.T) {
	mode, density := ThemeLight, DensityCompact
	tt := ui.NewTester(padded(func() { Appearance(&mode, &density, AppearanceOptions{}) }), 500, 300)
	settles(t, tt)
	a := hush(t, tt)
	mode = ThemeDark
	moved(t, tt, a)
}

func TestLanguageFollowsHost(t *testing.T) {
	lang, region := "en", "US"
	tt := ui.NewTester(padded(func() {
		LanguagePrefs([]string{"en", "ja"}, &lang, []string{"US", "JP"}, &region, LanguagePrefsOptions{})
	}), 500, 300)
	settles(t, tt)
	lang = "ja"
	settles(t, tt)
	if !tt.HasExactText("ja") {
		t.Errorf("the trigger kept the old language: %q", tt.Texts())
	}
}

func TestRoleChoiceFollowsHost(t *testing.T) {
	chosen := "Dev"
	roles := []Role{{Name: "Dev", Description: "ships"}, {Name: "Admin", Description: "owns"}}
	tt := ui.NewTester(padded(func() { RoleSelect("Role", roles, &chosen) }), 500, 300)
	settles(t, tt)
	a := hush(t, tt)
	chosen = "Admin"
	moved(t, tt, a)
}

func TestWelcomePageFollowsHost(t *testing.T) {
	page := 0
	slides := []Slide{{Icon: "star", Title: "First", Text: "one"}, {Icon: "bolt", Title: "Second", Text: "two"}}
	tt := ui.NewTester(padded(func() { Welcome(slides, &page, WelcomeOptions{}) }), 500, 320)
	settles(t, tt)
	page = 1
	settles(t, tt)
	if !tt.HasExactText("Second") {
		t.Errorf("the card kept the old slide: %q", tt.Texts())
	}
}

func TestTwoFactorVerifiedFollowsHost(t *testing.T) {
	code, resent, verified := "", 0, false
	tt := ui.NewTester(padded(func() {
		TwoFactor(&code, &resent, &verified, TwoFactorOptions{})
	}), 500, 320)
	settles(t, tt)
	verified = true
	settles(t, tt)
	if !tt.HasText("Verified") {
		t.Errorf("the banner never heard the host: %q", tt.Texts())
	}
}
