package typography

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const words = "Alpha Bravo Charlie Delta Echo Foxtrot Golf Hotel India Juliet Kilo " +
	"Lima Mike November Oscar Papa Quebec Romeo Sierra Tango"

// TestTextRoleScale checks a role actually moves the type size.
func TestTextRoleScale(t *testing.T) {
	tt := uitest.Open(t, func() {
		ui.Column().Style(style.Width(240), style.Gap(8)).Children(func() {
			Text("small", TextOptions{Role: theme.RoleXS})
			Text("head", TextOptions{Role: theme.RoleH1})
			Text("code", TextOptions{Role: theme.RoleCode, Mono: true})
		})
	}, 300, 300)
	small := height(t, tt, "small")
	head := height(t, tt, "head")
	code := height(t, tt, "code")
	if head <= small {
		t.Errorf("H1 %v did not outsize the small role %v", head, small)
	}
	if code <= small {
		t.Errorf("code %v did not outsize the small role %v", code, small)
	}
	quiet(t, tt)
}

// TestTextLines checks Lines caps wrapped text while an uncapped run of the
// same words keeps growing.
func TestTextLines(t *testing.T) {
	one := rowHeight(t, TextOptions{Lines: 1})
	three := rowHeight(t, TextOptions{Lines: 3})
	free := rowHeight(t, TextOptions{})
	if one >= three {
		t.Errorf("one line %v was not shorter than three lines %v", one, three)
	}
	if three >= free {
		t.Errorf("three lines %v did not clamp below the uncapped %v", three, free)
	}
	if one*3 < three {
		t.Errorf("three lines %v came over three times the one line %v", three, one)
	}
}

// rowHeight renders one Text in a narrow column and reads back its height.
func rowHeight(t *testing.T, o TextOptions) float32 {
	t.Helper()
	tt := uitest.Open(t, func() {
		ui.Box().Style(style.Width(140)).Children(func() {
			Text(words, o)
		})
	}, 200, 400)
	return height(t, tt, words)
}

// height reads how tall a rendered string came out.
func height(t *testing.T, tt *ui.Tester, s string) float32 {
	t.Helper()
	r, ok := tt.Find(s)
	if !ok {
		t.Fatalf("%q not shown in %q", s, tt.Texts())
	}
	return r.H
}

// TestTextPlain keeps an unknown role on the body scale rather than failing.
func TestTextPlain(t *testing.T) {
	tt := uitest.Open(t, func() {
		ui.Column().Style(style.Width(200)).Children(func() {
			Text("body", TextOptions{Role: theme.Role(99)})
			Text("", TextOptions{})
		})
	}, 200, 100)
	if !tt.HasText("body") {
		t.Fatalf("texts %q", tt.Texts())
	}
	quiet(t, tt)
}
