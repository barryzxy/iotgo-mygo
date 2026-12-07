package feedback

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StrengthOptions tune a Strength.
type StrengthOptions struct {
	// Words name scores 1 to 4; Weak to Strong.
	Words [4]string
}

// Strength is password strength 0 to 4: bars, word.
func Strength(label string, score int, o StrengthOptions) ui.Element {
	c := ui.Current()
	if label == "" || score < 0 || score > 4 {
		panic("feedback: Strength needs a label and a score from 0 to 4")
	}
	if o.Words == ([4]string{}) {
		o.Words = [4]string{"Weak", "Fair", "Good", "Strong"}
	}
	t := c.Theme()
	tints := [4]s.Color{s.Palette.Danger, s.Palette.Warning, s.Palette.Accent, s.Palette.Success}
	word, tint := "", s.Palette.Border
	if score > 0 {
		word, tint = o.Words[score-1], tints[score-1]
	}
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Role(ui.RoleMeter).Label(label).Value(word).Range(0, 4, float64(score))
	return root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Grow(1), s.Gap(t.Space(1))).Children(func() {
			for i := range 4 {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				a := ui.Animation{Duration: 160 * time.Millisecond, Delay: time.Duration(i) * 40 * time.Millisecond}
				// TODO(mygo 1.0): .Height(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Radius(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				bar := ui.Box().Style(s.Grow(1), s.Basis(0), s.Height(t.Space(1)), s.Radius(t.Space(0.5)))
				col := s.Palette.Border
				if i < score {
					col = tint
				}
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				bar.Style(s.Background(ui.AnimateColorTo(func() s.Color { return col }, a).Get))
			}
		})
		// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Width(t.Space(14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(word).Style(s.FontSize(t.Rem(0.85)), s.Width(t.Space(14)), s.TextColor(tint)).ContentTransition(ui.ContentTransition{})
	})
}
