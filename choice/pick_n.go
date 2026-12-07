package choice

import (
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var shake = []ui.Keyframe{
	{Value: 0}, {At: 60 * time.Millisecond, Value: -6}, {At: 120 * time.Millisecond, Value: 6},
	{At: 180 * time.Millisecond, Value: -4}, {At: 240 * time.Millisecond, Value: 4}, {At: 300 * time.Millisecond, Value: 0},
}

// PickNOptions tune a PickN.
type PickNOptions struct {
	// Refused runs when a choice past n is refused.
	Refused func()
}

// PickN is chips limited to n; extra choices shake.
func PickN(label string, options []string, n int, selected *[]string, o PickNOptions) ui.Element {
	c := ui.Current()
	distinct("PickN", options)
	subset("PickN", options, selected)
	if label == "" || n < 1 || n > len(options) || len(*selected) > n {
		panic("choice: PickN needs a label and 1 <= n <= options, selection within n")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Wrap(true), s.Gap(t.Space(2))).Label(label).FocusGroup(ui.Horizontal)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	runs := ui.Local(root, "runs", func() map[string]uint64 { return map[string]uint64{} })
	return root.Children(func() {
		for _, option := range options {
			on := slices.Contains(*selected, option)
			shown := on
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(option)
			// TODO(mygo 1.0): ui.ToggleBase takes a signal in 1.0, not a pointer: keep on in a *ui.Signal and pass it
			// TODO(mygo 1.0): .Padding(theme.InsetChip.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			chip := ui.ToggleBase(&on).Label(option).Style(s.Padding(theme.InsetChip.Pad()), s.Radius(999))
			bg, fg := s.Palette.Surface, s.Palette.Text
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if shown {
				bg, fg = s.Palette.Accent, s.Palette.AccentText
			} else if chip.Hovered() {
				bg = s.Palette.SurfaceHover
			}
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			chip.Background(chip.AnimateColor("bg", bg, quick)).TextColor(chip.AnimateColor("fg", fg, quick))
			if r := (*runs)[option]; r > 0 {
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
				chip.Translate(chip.Keyframes("shake", shake, ui.KeyframeOptions{Run: r}), 0)
			}
			kit.Press(chip).Children(func() { ui.Text(option).Style(s.SingleLine(true)) })
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			if !chip.Changed() {
				continue
			}
			if !shown && len(*selected) >= n {
				(*runs)[option]++
				sound.Play(sound.Error)
				kit.Log("PickN", "refused", "limit", n)
				if o.Refused != nil {
					o.Refused()
				}
				continue
			}
			*selected = flip(*selected, option)
			root.SetChanged()
			sound.Play(sound.Toggle)
			kit.Log("PickN", "toggled", "count", len(*selected))
		}
	})
}
