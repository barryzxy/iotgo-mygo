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

// CopyButton writes text and briefly shows a check.
func CopyButton(label, text string) ui.Element {
	c := ui.Current()
	b := textBase(label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	copied := ui.Local(b, "copied", func() bool { return false })
	until := ui.Local(b, "until", func() time.Time { return time.Time{} })
	if *copied {
		if !c.Now().Before(*until) {
			*copied = false
		} else {
			// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
			// TODO(mygo 1.0): .Sub is not in 1.0: see docs/ui/migration.md
			c.After(until.Sub(c.Now()))
		}
	}
	// TODO(mygo 1.0): this handler changes *copied, *until, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	b.OnClick(func() {
		c.WriteClipboard(text)
		*copied = true
		*until = c.Now().Add(2 * time.Second)
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(2 * time.Second)
		sound.Play(sound.Pop)
		kit.Log("CopyButton", "copied")
	})
	b.Children(func() {
		name := "copy"
		if *copied {
			name = "check"
		}
		ui.Icon(icon.Must(name)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
		ui.Text(label).Style(s.SingleLine(true))
	})
	return b
}
