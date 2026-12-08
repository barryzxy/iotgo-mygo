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
func Strength(label string, score func() int, o StrengthOptions) ui.Element {
	c := ui.Current()
	s0 := score()
	if label == "" || s0 < 0 || s0 > 4 {
		panic("feedback: Strength needs a label and a score from 0 to 4")
	}
	if o.Words == ([4]string{}) {
		o.Words = [4]string{"Weak", "Fair", "Good", "Strong"}
	}
	t := ui.Untrack(c.Theme)
	tints := [4]s.Color{s.Palette.Danger, s.Palette.Warning, s.Palette.Accent, s.Palette.Success}
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Role(ui.RoleMeter).Label(label).
		Value(func() string {
			sc := score()
			if sc > 0 {
				return o.Words[sc-1]
			}
			return ""
		}).Range(0, 4, float64(s0))
	return root.Children(func() {
		ui.Row().Style(s.Grow(1), s.Gap(t.Space(1))).Children(func() {
			for i := range 4 {
				a := ui.Animation{Duration: 160 * time.Millisecond, Delay: time.Duration(i) * 40 * time.Millisecond}
				bar := ui.Box().Key(i).Style(s.Grow(1), s.Basis(0), s.Height(t.Space(1)), s.Radius(t.Space(0.5)))
				bar.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					sc := score()
					col := s.Palette.Border
					if sc > 0 && i < sc {
						col = tints[sc-1]
					}
					return col
				}, a).Get))
			}
		})
		ui.Text(func() string {
			sc := score()
			if sc > 0 {
				return o.Words[sc-1]
			}
			return ""
		}).Style(s.FontSize(t.Rem(0.85)), s.Width(t.Space(14)), s.TextColor(func() s.Color {
			sc := score()
			if sc > 0 {
				return tints[sc-1]
			}
			return s.Palette.Border
		})).ContentTransition(ui.ContentTransition{})
	})
}
