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
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Gap(t.Space(1)), s.AlignSelf(s.Start)).Label(label).FocusGroup(ui.Horizontal)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	runs := ui.Local(root, "runs", func() uint64 { return 0 })
	return root.Children(func() {
		for _, vote := range []int{1, -1} {
			name, glyph, tint := o.Up, "thumbs-up", s.Palette.Success
			if vote < 0 {
				name, glyph, tint = o.Down, "thumbs-down", s.Palette.Danger
			}
			on := *value == vote
			b := ui.ButtonBase().Label(name).Checked(on).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.Radius(t.Radius)).Key(vote)
			bg, fg := s.Color{}, s.Palette.TextMuted
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if on {
				bg, fg = tint.Alpha(0.14), tint
			} else if b.Hovered() {
				bg, fg = s.Palette.SurfaceHover, s.Palette.Text
			}
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, quick).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return fg }, quick).Get))
			b.Children(func() {
				i := ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
				if on && *runs > 0 {
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
					k := i.Keyframes("bounce", bounce, ui.KeyframeOptions{Run: *runs})
					// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
					i.Style(s.ScaleX(k), s.ScaleY(k))
				}
			})
			kit.Click(b, sound.Select, func() {
				*value = vote
				if on {
					*value = 0
				}
				*runs++
				root.SetChanged()
				kit.Log("Thumbs", "voted", "value", *value)
			})
		}
	})
}
