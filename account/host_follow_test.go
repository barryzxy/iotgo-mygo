package account

import (
	"image"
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

// The ErrorLive branch mirrors a plain field, so it has to be polled; the
// ErrorSignal counterpart in account_test.go rides ui.Watch and was never sick.
func TestSignInLiveErrorFollowsHost(t *testing.T) {
	value := Credentials{}
	action, message := "", ""
	tt := ui.NewTester(padded(func() {
		SignIn(&value, nil, &action, SignInOptions{ErrorLive: &message})
	}), 500, 400)
	settles(t, tt)
	message = "Invalid credentials"
	settles(t, tt)
	if !tt.HasText("Invalid credentials") {
		t.Errorf("the live banner never heard the host: %q", tt.Texts())
	}
}

// Dropping the picture elsewhere has to take the face back to the placeholder,
// which is what the Remove button's disabled state reads off the mirror.
func TestAvatarFaceFollowsHost(t *testing.T) {
	var image ui.ImageSource = ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 2, 2)))
	change := false
	tt := ui.NewTester(padded(func() { AvatarEditor(&image, &change, AvatarEditorOptions{}) }), 500, 250)
	settles(t, tt)
	a := hush(t, tt)
	image = nil
	moved(t, tt, a)
}

// The note reads the address signal, so a host swap hides it either way;
// only the poll forgets the send, and writing the old address back shows that.
func TestChangeEmailForgetSendFollowsHost(t *testing.T) {
	email := "maya@kiln.studio"
	tt := ui.NewTester(padded(func() { ChangeEmail(&email, ChangeEmailOptions{}) }), 500, 400)
	settles(t, tt)
	click(t, tt, "Verify")
	if !exact(tt, "We sent a confirmation link to maya@kiln.studio.") {
		t.Fatalf("no sent note: %q", tt.Texts())
	}
	email = "maya@kiln.shop"
	settles(t, tt)
	email = "maya@kiln.studio"
	settles(t, tt)
	if tt.HasText("We sent a confirmation link") {
		t.Errorf("the old send came back for a swapped address: %q", tt.Texts())
	}
}

// The bio box is seeded from the profile, so a bio rewritten elsewhere
// only reaches it through the poll - and only the picture shows that.
func TestProfileBioFollowsHost(t *testing.T) {
	profile := Profile{Name: "Ana", Handle: "@ana", Bio: "ships kernels"}
	tt := ui.NewTester(padded(func() { ProfileSettings(&profile, ProfileSettingsOptions{}) }), 500, 400)
	settles(t, tt)
	a := hush(t, tt)
	profile.Bio = "ships kernels and keeps the lights on"
	moved(t, tt, a)
}
