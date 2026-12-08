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
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Wrap(true), s.Gap(t.Space(2))).Label(label).FocusGroup(ui.Horizontal)
	return root.Children(func() {
		for _, option := range options {
			opt := option
			state := ui.NewSignal(slices.Contains(*selected, opt))
			chip := ui.ToggleBase(state).Label(opt).Style(s.Padding(theme.InsetChip.Pad()), s.Radius(999)).Key(opt)
			chipHot := wireHover(chip)
			shakeAnim := ui.Keyframes(shake)
			shakeRun := ui.NewSignal(uint64(0))
			// 颜色和抖动都跟着信号走：动画建一次，别在 Dynamic 里现造一个跟不动的。
			bg := ui.AnimateColorTo(func() s.Color {
				switch {
				case state.Get():
					return s.Palette.Accent
				case chipHot.Get():
					return s.Palette.SurfaceHover
				}
				return s.Palette.Surface
			}, quick)
			fg := ui.AnimateColorTo(func() s.Color {
				if state.Get() {
					return s.Palette.AccentText
				}
				return s.Palette.Text
			}, quick)
			chip.Style(s.Background(bg.Get), s.TextColor(fg.Get), s.X(func() float32 {
				if shakeRun.Get() > 0 {
					return shakeAnim.Get()
				}
				return 0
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
