package navigation

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Step is a step's title and description.
type Step struct{ Title, Detail string }

// StepperNav is vertical steps with descriptions; lines fill.
//
// In 1.0 the current step is a signal mirroring *current; colours, the check or
// number swap and the connector fill all read it through bindings so picking a
// step updates in place.
func StepperNav(label string, steps []Step, current *int) ui.Element {
	c := ui.Current()
	if label == "" || len(steps) < 2 || current == nil || !valid(*current, len(steps)) {
		panic(fmt.Sprintf("navigation: StepperNav %q needs two steps and a current one", label))
	}
	for _, s := range steps {
		if s.Title == "" {
			panic(fmt.Sprintf("navigation: StepperNav %q steps need titles", label))
		}
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(style.Width(t.Space(80))).FocusGroup(ui.Vertical).Label(label)
	sel := ptrInt(current)
	return root.Children(func() {
		for i, s := range steps {
			done := func() bool { return i < sel.Get() }
			on := func() bool { return i == sel.Get() }
			b := kit.Press(ui.ButtonBase().Label(s.Title).Style(style.Width(style.Fill), style.Radius(t.Radius)).Checked(on)).Key(i)
			b.Children(func() {
				ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Stretch)).Children(func() {
					ui.Column().Style(style.Align(style.Center)).Children(func() {
						bg := func() style.Color {
							if done() {
								return style.Palette.Accent
							}
							return style.Palette.Background
						}
						edge := func() style.Color {
							if done() || on() {
								return style.Palette.Accent
							}
							return style.Palette.Border
						}
						fg := func() style.Color {
							switch {
							case done():
								return style.Palette.AccentText
							case on():
								return style.Palette.Accent
							default:
								return style.Palette.TextMuted
							}
						}
						dot := ui.Box().Style(style.Width(t.Space(7)), style.Height(t.Space(7)), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center),
							style.Radius(999), style.BorderWidth(2), style.BorderColor(edge), style.Background(bg), style.TextColor(fg),
							ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))
						dot.Children(func() {
							ui.Show(done, func() {
								ui.Icon(icon.Must("check")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
							}, func() {
								kit.Numeric(strconv.Itoa(i+1)).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(0.8))).ContentTransition(ui.ContentTransition{})
							})
						})
						if i < len(steps)-1 {
							line := ui.Column().Style(style.Grow(1), style.Width(2), style.MinHeight(t.Space(4)), style.Margin(t.Space(1), 0), style.Radius(999), style.Background(style.Palette.Border), style.Overflow(style.Clip)).Key("line" + strconv.Itoa(i))
							k := ui.AnimateTo(func() float32 { return unit(done()) }, ui.Smooth)
							line.Children(func() {
								ui.Box().Style(style.Grow(func() float32 { return k.Get() }), style.Width(style.Fill), style.Background(style.Palette.Accent))
								ui.Box().Style(style.Grow(func() float32 { return 1 - k.Get() }))
							})
						}
					})
					ui.Column().Style(style.Grow(1), style.Gap(t.Space(0.5)), style.Padding(t.Space(1), 0, t.Space(4), 0)).Children(func() {
						ui.Text(s.Title).Style(style.FontWeight(style.Bold), style.SingleLine(true), style.TextColor(func() style.Color { return t.TextMuted.Mix(t.Text, unit(done() || on())) }))
						if s.Detail != "" {
							kit.Muted(s.Detail).Style(style.FontSize(t.Rem(0.85)))
						}
					})
				})
			})
			kit.Click(b, sound.Select, func() {
				if i != sel.Peek() {
					sel.Set(i)
					kit.Log("StepperNav", "picked", "index", i)
				}
			})
		}
	})
}
