package choice

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ThumbsOptions tune a Thumbs.
type ThumbsOptions struct {
	// Up and Down name the buttons; "Helpful", "Not helpful".
	Up, Down string
}

// Thumbs is votes of -1, 0 or 1; thumbs bounce.
func Thumbs(label string, value *int, o ThumbsOptions) ui.Element {
	c := ui.Current()
	if label == "" || value == nil || *value < -1 || *value > 1 {
		panic("choice: Thumbs needs a label and a value from -1 to 1")
	}
	if o.Up == "" {
		o.Up = "Helpful"
	}
	if o.Down == "" {
		o.Down = "Not helpful"
	}
	t := c.Theme()
	root := ui.Row().Style(s.Gap(t.Space(1)), s.AlignSelf(s.Start)).Label(label).FocusGroup(ui.Horizontal)
	runs := ui.NewSignal(uint64(0))
	bounceAnim := ui.Keyframes(bounce)
	return root.Children(func() {
		for _, vote := range []int{1, -1} {
			v := vote
			name, glyph, tint := o.Up, "thumbs-up", s.Palette.Success
			if v < 0 {
				name, glyph, tint = o.Down, "thumbs-down", s.Palette.Danger
			}
			on := *value == v
			b := ui.ButtonBase().Label(name).Checked(on).Style(s.Width(t.Space(8)), s.Height(t.Space(8)), s.Radius(t.Radius)).Key(v)
			bHot := wireHover(b)
			b.Style(s.Dynamic(func() s.Attr {
				bg, fg := s.Color{}, s.Palette.TextMuted
				if on {
					bg, fg = tint.Alpha(0.14), tint
				} else if bHot.Get() {
					bg, fg = s.Palette.SurfaceHover, s.Palette.Text
				}
				return s.Of(
					s.Background(ui.AnimateColorTo(func() s.Color { return bg }, quick).Get),
					s.TextColor(ui.AnimateColorTo(func() s.Color { return fg }, quick).Get),
				)
			}), ui.Animate(&ui.Transition{Colors: true, Animation: quick}))
			b.Children(func() {
				i := ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
				if on && runs.Get() > 0 {
					i.Style(s.ScaleX(func() float32 { return bounceAnim.Get() }), s.ScaleY(func() float32 { return bounceAnim.Get() }))
				}
			})
			kit.Click(b, sound.Select, func() {
				wasOn := *value == v
				if wasOn {
					*value = 0
				} else {
					*value = v
					runs.Set(runs.Get() + 1)
					bounceAnim.Play(bounce)
				}
				root.SetChanged()
				kit.Log("Thumbs", "voted", "value", *value)
			})
		}
	})
}