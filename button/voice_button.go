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

// VoiceButtonOptions tune a VoiceButton.
type VoiceButtonOptions struct {
	// Label names the action.
	Label string
}

// VoiceButton toggles recording and pulses rings while on.
func VoiceButton(recording *bool, o VoiceButtonOptions) ui.Element {
	c := ui.Current()
	if recording == nil {
		panic("button: VoiceButton needs state")
	}
	if o.Label == "" {
		o.Label = "Voice"
	}
	t := c.Theme()
	root := kit.Press(ui.ButtonBase().Label(o.Label).Tooltip(o.Label).Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)).Style(s.Width(t.Space(10)), s.Height(t.Space(10))).
		Checked(*recording))
	if *recording {
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
		phase := root.Loop("rings", 1600*time.Millisecond, ui.Linear)
		root.DrawOver(func(p *ui.Painter, r ui.Rect) {
			for i := range 2 {
				at := float32(i) * 0.5
				k := phase + at
				if k >= 1 {
					k--
				}
				grow := 10 * k
				p.Border(ui.Rect{X: r.X - grow, Y: r.Y - grow, W: r.W + 2*grow, H: r.H + 2*grow},
					s.Palette.Accent.Alpha(0.35*(1-k)), 1, 999)
			}
		})
	}
	root.Children(func() {
		name := "mic"
		if *recording {
			name = "mic-off"
		}
		ui.Icon(icon.Must(name)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
	})
	// TODO(mygo 1.0): this handler changes *recording, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	root.OnClick(func() {
		*recording = !*recording
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("VoiceButton", "toggled", "recording", *recording)
	})
	return root
}
