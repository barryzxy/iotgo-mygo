package navigation

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Steps are numbered steps joined by filling lines.
//
// In 1.0 the current step is a signal mirroring *current; every colour, fill and
// check reads it through a binding so picking a step re-tints in place, and the
// done/number swap uses ui.Show instead of a build-time if.
func Steps(label string, steps []string, current *int) ui.Element {
	c := ui.Current()
	if label == "" || len(steps) < 2 || current == nil || !valid(*current, len(steps)) {
		panic(fmt.Sprintf("navigation: Steps %q needs two steps and a current one", label))
	}
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Width(s.Fill), s.Align(s.Start)).FocusGroup(ui.Horizontal).Label(label)
	sel := ptrInt(current)
	return root.Children(func() {
		for i, name := range steps {
			if i > 0 {
				line := ui.Row().Style(s.Grow(1), s.Height(2), s.Margin(t.Space(4)-1, t.Space(1), 0, t.Space(1)), s.Radius(999), s.Background(s.Palette.Border), s.Overflow(s.Clip)).Key("line" + strconv.Itoa(i))
				k := ui.AnimateTo(func() float32 { return unit(i <= sel.Get()) }, ui.Smooth)
				line.Children(func() {
					ui.Box().Style(s.Grow(func() float32 { return k.Get() }), s.Height(s.Fill), s.Background(s.Palette.Accent))
					ui.Box().Style(s.Grow(func() float32 { return 1 - k.Get() }))
				})
			}
			b := kit.Press(ui.ButtonBase().Label(name).Checked(func() bool { return i == sel.Get() })).Style(s.Gap(t.Space(1.5))).Key(i)
			done := func() bool { return i < sel.Get() }
			on := func() bool { return i == sel.Get() }
			bg := func() s.Color {
				if done() {
					return s.Palette.Accent
				}
				return s.Palette.Background
			}
			edge := func() s.Color {
				if done() || on() {
					return s.Palette.Accent
				}
				return s.Palette.Border
			}
			fg := func() s.Color {
				switch {
				case done():
					return s.Palette.AccentText
				case on():
					return s.Palette.Accent
				default:
					return s.Palette.TextMuted
				}
			}
			b.Children(func() {
				ui.Column().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					dot := ui.Box().Style(s.Width(t.Space(8)), s.Height(t.Space(8)), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.BorderWidth(2),
						s.BorderColor(edge), s.Background(bg), s.TextColor(fg),
						ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))
					dot.Children(func() {
						ui.Show(done, func() {
							ui.Icon(icon.Must("check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
						}, func() {
							kit.Numeric(strconv.Itoa(i + 1)).Style(s.FontWeight(s.Bold)).ContentTransition(ui.ContentTransition{})
						})
					})
					ui.Text(name).Style(s.FontSize(t.Rem(0.85)), s.SingleLine(true), s.TextColor(func() s.Color { return t.TextMuted.Mix(t.Text, unit(on())) }))
				})
			})
			kit.Click(b, sound.Select, func() {
				if i != sel.Peek() {
					sel.Set(i)
					kit.Log("Steps", "picked", "index", i)
				}
			})
		}
	})
}
