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
	root := ui.Row().Style(s.Wrap(true), s.Gap(t.Space(2))).Label(label).FocusGroup(ui.Horizontal)
	return root.Children(func() {
		for _, option := range options {
			opt := option
			state := ui.NewSignal(slices.Contains(*selected, opt))
			chip := ui.ToggleBase(state).Label(opt).Style(s.Padding(theme.InsetChip.Pad()), s.Radius(999)).Key(opt)
			chipHot := wireHover(chip)
			shakeAnim := ui.Keyframes(shake)
			shakeRun := ui.NewSignal(uint64(0))
			chip.Style(s.Dynamic(func() s.Attr {
				bg, fg := s.Palette.Surface, s.Palette.Text
				if state.Get() {
					bg, fg = s.Palette.Accent, s.Palette.AccentText
				} else if chipHot.Get() {
					bg = s.Palette.SurfaceHover
				}
				attr := s.Of(
					s.Background(ui.AnimateColorTo(func() s.Color { return bg }, quick).Get),
					s.TextColor(ui.AnimateColorTo(func() s.Color { return fg }, quick).Get),
				)
				if shakeRun.Get() > 0 {
					attr = s.Of(attr, s.Translate(shakeAnim.Get(), 0))
				}
				return attr
			}), ui.Animate(&ui.Transition{Colors: true, Animation: quick}))
			kit.Press(chip).Children(func() { ui.Text(opt).Style(s.SingleLine(true)) })
			chip.OnChange(func() {
				if state.Get() {
					if len(*selected) >= n {
						state.Set(false)
						shakeRun.Set(shakeRun.Get() + 1)
						shakeAnim.Play(shake)
						sound.Play(sound.Error)
						kit.Log("PickN", "refused", "limit", n)
						if o.Refused != nil {
							o.Refused()
						}
						return
					}
					sound.Play(sound.Toggle)
					*selected = append(slices.Clone(*selected), opt)
				} else {
					sound.Play(sound.Toggle)
					*selected = slices.DeleteFunc(slices.Clone(*selected), func(s string) bool { return s == opt })
				}
				root.SetChanged()
				kit.Log("PickN", "toggled", "count", len(*selected))
			})
		}
	})
}