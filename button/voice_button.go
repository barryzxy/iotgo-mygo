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

// VoiceButtonOptions tune a VoiceButton.
type VoiceButtonOptions struct {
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
	t := ui.Untrack(c.Theme)
	on := ptrBool(recording)
	phase := ui.Loop(1600*time.Millisecond, ui.Linear)
	root := kit.Press(ui.ButtonBase().Label(o.Label).Tooltip(o.Label).Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Width(t.Space(10)), s.Height(t.Space(10)))).
		Checked(func() bool { return on.Get() })
	root.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !on.Peek() {
			phase.Stop()
			return
		}
		ph := phase.Peek()
		for i := range 2 {
			at := float32(i) * 0.5
			k := ph + at
			if k >= 1 {
				k--
			}
			grow := 10 * k
			p.Border(ui.Rect{X: r.X - grow, Y: r.Y - grow, W: r.W + 2*grow, H: r.H + 2*grow},
				s.Palette.Accent.Alpha(0.35*(1-k)), 1, 999)
		}
	})
	// The rings are painted again as the loop turns, and once more when the
	// mic is put down: a Draw reads what it is handed and follows nothing.
	ui.Effect(func() {
		if on.Get() {
			phase.Get()
		}
		root.Repaint()
	})
	root.Children(func() {
		ui.Icon(func() *ui.SVG {
			if on.Get() {
				return icon.Must("mic-off")
			}
			return icon.Must("mic")
		}).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
	})
	root.OnClick(func() {
		togglePtr(on, recording)
		sound.Play(sound.Toggle)
		kit.Log("VoiceButton", "toggled", "recording", on.Get())
	})
	return root
}
