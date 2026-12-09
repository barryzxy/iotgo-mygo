// Package marketing holds landing page components.
package marketing

import (
	"fmt"
	"net/mail"
	"strings"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

func unit(v bool) float32 {
	if v {
		return 1
	}
	return 0
}

// theme is the window's theme, read once on purpose: a 1.0 view is made
// once, so this is the theme it was made with until the host draws it
// again. It is what the pages want for radii, spaces and type sizes, and
// Untrack keeps the read out of frames it does not belong to.
func theme() *ui.Theme {
	c := ui.Current()
	return ui.Untrack(c.Theme)
}

// watchBack follows read each frame and stores what it finds in sig, so a
// host that writes its own field still reaches every binding: a 1.0 view is
// assembled once, and only a signal moves what it drew.
func watchBack[T any](sig *ui.Signal[T], read func() T, same func(a, b T) bool) {
	ui.OnFrame(func(ui.Frame) bool {
		v := read()
		if same(sig.Peek(), v) {
			return false
		}
		sig.Set(v)
		return true
	})
}

// ptrValue mirrors host *T in a signal, writing back as the signal moves: the
// component owns the click, the host owns the field. It also follows the
// host's own writes, so a field the app sets from outside reaches what binds
// to it.
func ptrValue[T comparable](ptr *T, what string) *ui.Signal[T] {
	if ptr == nil {
		panic("marketing: nil " + what + " state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ T) { *ptr = v })
	watchBack(sig, func() T { return *ptr }, func(a, b T) bool { return a == b })
	return sig
}

// ptrString mirrors host *string in a signal.
func ptrString(ptr *string) *ui.Signal[string] { return ptrValue(ptr, "string") }

// ptrBool mirrors host *bool in a signal.
func ptrBool(ptr *bool) *ui.Signal[bool] { return ptrValue(ptr, "bool") }

// ptrInt mirrors host *int in a signal.
func ptrInt(ptr *int) *ui.Signal[int] { return ptrValue(ptr, "int") }

// glyph is a Lucide icon size DIP square.
func glyph(name string, size float32) ui.Element {
	return ui.Icon(icon.Must(name)).Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true))
}

// card is the shared arriving card surface.
func card() ui.Element {
	return kit.Arrive(surface(), style.Transform{Y: theme().Space(2)}, 0)
}

// surface is a card that leaves arrival to its caller.
func surface() ui.Element {
	t := theme()
	return ui.Column().Style(style.Width(style.Fill), style.Radius(t.Radius*1.5), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Background(style.Palette.Background), style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: style.Palette.Text.Alpha(0.06)}))
}

// unique panics when items repeat or are blank.
func unique(component string, items []string) {
	seen := map[string]bool{}
	for _, s := range items {
		if strings.TrimSpace(s) == "" || seen[s] {
			panic(fmt.Sprintf("marketing: %s item %q is blank or repeated", component, s))
		}
		seen[s] = true
	}
}

// number groups an integer for the current locale.
func number(n any) string {
	c := ui.Current()
	return i18n.FormatNumber(c.Region().Peek().FormatLocale(c.Locale()), n, i18n.NumberOptions{Integer: true})
}

func validEmail(s string) bool {
	_, err := mail.ParseAddress(s)
	return err == nil
}

// decimal formats v with digits places for the current locale.
func decimal(v float64, digits int) string {
	c := ui.Current()
	return decimalIn(c.Region().Peek().FormatLocale(c.Locale()), v, digits)
}

// decimalIn words v for a locale taken at assembly, so paint-time bindings
// can format without asking ui.Current() for it.
func decimalIn(locale string, v float64, digits int) string {
	if digits == 0 {
		return i18n.FormatNumber(locale, v, i18n.NumberOptions{Integer: true})
	}
	return i18n.FormatNumber(locale, v, i18n.NumberOptions{MinFractionDigits: digits, MaxFractionDigits: digits})
}

// counted picks one or many by n.
func counted(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf(one, n)
	}
	return fmt.Sprintf(many, n)
}

// dot joins two meta texts with a drawn dot.
func dot() {
	t := theme()
	ui.Box().Style(style.Width(t.Space(0.75)), style.Height(t.Space(0.75))).Style(style.NoShrink(true), style.Radius(999), style.Background(style.Palette.TextMuted.Alpha(0.6)))
}
