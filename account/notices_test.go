package account

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func panicsWith(t *testing.T, want string, view func()) {
	t.Helper()
	defer func() {
		if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), want) {
			t.Errorf("panic %v, want %q", r, want)
		}
	}()
	ui.Render(view, 400, 400, 1)
}

func TestAccessibility(t *testing.T) {
	var v A11y
	changes := 0
	tt := ui.NewTester(padded(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		Accessibility(&v, AccessibilityOptions{}).OnChange(func() { changes++ })
	}), 420, 520)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Reduce motion")
	if !v.ReduceMotion || v.HighContrast || changes != 1 {
		t.Errorf("motion switch gave %+v after %d changes", v, changes)
	}
	cues(t, before, sound.Toggle)
	before = baseline()
	click(t, tt, "Text size 3")
	if v.TextSize != 2 || changes != 2 {
		t.Errorf("size step gave %+v after %d changes", v, changes)
	}
	cues(t, before, sound.Toggle)
	settles(t, tt)
	before = baseline()
	click(t, tt, "Text size 3")
	if v.TextSize != 2 || changes != 2 {
		t.Errorf("the chosen size changed again: %+v, %d changes", v, changes)
	}
	cues(t, before)
	panicsWith(t, "Accessibility", func() { Accessibility(&A11y{TextSize: 4}, AccessibilityOptions{}) })
}

func TestSignOut(t *testing.T) {
	clicks := 0
	tt := ui.NewTester(padded(func() {
		_, in := SignOut("Maya Chen", SignOutOptions{})
		in.OnChange(func() { clicks++ })
	}), 420, 400)
	settles(t, tt)
	if !tt.HasText("You're signed out") || !tt.HasText("See you soon, Maya Chen.") {
		t.Errorf("texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Sign in again")
	if clicks != 1 {
		t.Errorf("sign in reported %d clicks", clicks)
	}
	cues(t, before, sound.Tap)
	panicsWith(t, "SignOut needs a name", func() { SignOut("", SignOutOptions{}) })
}

func TestVerifyBanner(t *testing.T) {
	resent, changes := 0, 0
	tt := ui.NewTester(padded(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		VerifyBanner("maya@kiln.co", &resent, VerifyBannerOptions{}).OnChange(func() { changes++ })
	}), 520, 300)
	settles(t, tt)
	if !tt.HasText("Verify maya@kiln.co to keep your account secure.") || tt.HasText("Email sent") {
		t.Errorf("texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Resend email")
	settles(t, tt)
	if resent != 1 || changes != 1 || !tt.HasText("Email sent") {
		t.Errorf("resend gave %d sends, %d changes, texts %q", resent, changes, tt.Texts())
	}
	cues(t, before, sound.Send)
	full := math.MaxInt
	panicsWith(t, "VerifyBanner", func() { VerifyBanner("not an email", &resent, VerifyBannerOptions{}) })
	tt = ui.NewTester(padded(func() { VerifyBanner("maya@kiln.co", &full, VerifyBannerOptions{}) }), 520, 300)
	settles(t, tt)
	before = baseline()
	click(t, tt, "Resend email")
	if full != math.MaxInt {
		t.Errorf("a full resend count wrapped to %d", full)
	}
	cues(t, before)
}
