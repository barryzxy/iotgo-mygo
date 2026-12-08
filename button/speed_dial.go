package button

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SpeedDialAction names one fanned-out action.
type SpeedDialAction struct{ Label, Icon string }

// SpeedDialOptions tune a SpeedDial.
type SpeedDialOptions struct {
	Label string
}

// SpeedDial fans actions out with a stagger.
func SpeedDial(open *bool, actions []SpeedDialAction, selected *int, o SpeedDialOptions) ui.Element {
	if open == nil || selected == nil || len(actions) == 0 || *selected < -1 || *selected >= len(actions) {
		panic("button: SpeedDial needs state and actions")
	}
	if o.Label == "" {
		o.Label = "Actions"
	}
	t := ui.Untrack(ui.Current().Theme)
	openOn := ptrBool(open)
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Align(s.End), s.Gap(t.Space(2)))
	return root.Children(func() {
		ui.Show(func() bool { return openOn.Get() }, func() {
			for i, action := range actions {
				idx := i
				delay := time.Duration(i) * 30 * time.Millisecond
				anim := ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut, Delay: delay}
				b := textBase(action.Label).Key(i).Style(
					s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface),
					s.Enter(s.Y(8)), s.Exit(s.Y(8)),
					ui.Animate(&ui.Transition{Pose: true, Animation: anim}),
				).Children(func() {
					ui.Icon(icon.Must(action.Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
					ui.Text(action.Label).Style(s.SingleLine(true))
				})
				kit.Click(b, sound.Tap, func() {
					*selected = idx
					openOn.Set(false)
					*open = false
					kit.Log("SpeedDial", "selected", "index", idx)
				})
			}
		})
		fabBaseDyn(o.Label, func() string {
			if openOn.Get() {
				return "x"
			}
			return "plus"
		}).OnClick(func() {
			togglePtr(openOn, open)
			if openOn.Get() {
				sound.Play(sound.Open)
			} else {
				sound.Play(sound.Close)
			}
			kit.Log("SpeedDial", "toggled", "open", openOn.Get())
		})
	})
}
