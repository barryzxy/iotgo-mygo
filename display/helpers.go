package display

import (
	"math"
	"strings"
	"unicode"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// finite reports whether v is finite.
func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// unit converts on to an animation target.
func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// formatNumber writes a finite value in the viewer's region.
func formatNumber(value float64) string {
	c := ui.Current()
	if !finite(value) {
		panic("display: number must be finite")
	}
	return i18n.FormatNumber(c.Region().FormatLocale(c.Locale()), value, i18n.NumberOptions{})
}

// formatMoney writes an amount with two decimals.
func formatMoney(value float64) string {
	c := ui.Current()
	if !finite(value) {
		panic("display: money must be finite")
	}
	o := i18n.NumberOptions{MinFractionDigits: 2, MaxFractionDigits: 2}
	return i18n.FormatNumber(c.Region().FormatLocale(c.Locale()), value, o)
}

// initials returns up to two uppercase name initials.
func initials(name string) string {
	words := strings.Fields(name)
	if len(words) == 0 {
		panic("display: initials need a name")
	}
	out := make([]rune, 0, 2)
	for _, word := range words {
		for _, r := range word {
			out = append(out, unicode.ToUpper(r))
			break
		}
		if len(out) == 2 {
			break
		}
	}
	return string(out)
}

// nameColor gives a name one deterministic theme color.
func nameColor(name string) s.Color {
	palette := [...]s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning}
	var hash uint32
	for _, r := range name {
		hash = hash*31 + uint32(r)
	}
	return palette[hash%uint32(len(palette))]
}

// avatarCircle draws an image or initials in a circle.
func avatarCircle(name string, image *ui.Bitmap, size float32) ui.Element {
	c := ui.Current()
	if !finite(float64(size)) || size <= 0 {
		panic("display: avatar size must be finite and positive")
	}
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Overflow(s.Clip)).Size(size, size)
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if image != nil {
		root.Children(func() {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key("image")
			img := ui.Image(image).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)).ContentTransition(ui.ContentTransition{})
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(img, s.Transform{}, 0)
		})
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		return kit.Arrive(root, s.Transform{}, 0)
	}
	color := nameColor(name)
	// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	root.Background(color.Alpha(0.16)).TextColor(color).Bold().Children(func() {
		c.Key("initials")
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(ui.Text(initials(name)), s.Transform{}, 0)
	})
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	return kit.Arrive(root, s.Transform{}, 0)
}
