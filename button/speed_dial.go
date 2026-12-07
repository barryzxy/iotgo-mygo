package button

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SpeedDialAction names one fanned-out action.
type SpeedDialAction struct{ Label, Icon string }

// SpeedDialOptions tune a SpeedDial.
type SpeedDialOptions struct {
	// Label names the main action.
	Label string
}

// SpeedDial fans actions out with a stagger.
func SpeedDial(open *bool, actions []SpeedDialAction, selected *int, o SpeedDialOptions) ui.Element {
	c := ui.Current()
	if open == nil || selected == nil || len(actions) == 0 || *selected < -1 || *selected >= len(actions) {
		panic("button: SpeedDial needs state and actions")
	}
	if o.Label == "" {
		o.Label = "Actions"
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Align(s.End), s.Gap(t.Space(2)))
	return root.Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if *open {
			for i, action := range actions {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				b := textBase(action.Label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface))
				a := ui.Snappy
				a.Delay = time.Duration(i) * 30 * time.Millisecond
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
				b.Transition(ui.ElementTransition{Animation: &a, Enter: &ui.Motion{Y: 8}, Exit: &ui.Motion{Y: 8}}).
					Children(func() {
						ui.Icon(icon.Must(action.Icon)).Size(theme.IconSizePx, theme.IconSizePx)
						ui.Text(action.Label).Style(s.SingleLine(true))
					})
				if kit.Clicked(b, sound.Tap) {
					*selected = i
					*open = false
					root.SetChanged()
					kit.Log("SpeedDial", "selected", "index", i)
				}
			}
		}
		name := "plus"
		if *open {
			name = "x"
		}
		// TODO(mygo 1.0): fabBase no longer takes a context: give the key to the element it makes with .Key
		main := fabBase(o.Label, name)
		// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		main.OnClick(func() {
			*open = !*open
			root.SetChanged()
			if *open {
				sound.Play(sound.Open)
			} else {
				sound.Play(sound.Close)
			}
			kit.Log("SpeedDial", "toggled", "open", *open)
		})
	})
}
