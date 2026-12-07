package button

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"math"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// progressButton draws a controlled progress fill and completion.
func progressButton(label string, progress float64) ui.Element {
	c := ui.Current()
	if math.IsNaN(progress) || math.IsInf(progress, 0) || progress < 0 || progress > 1 {
		panic("button: progress must be between zero and one")
	}
	t := c.Theme()
	root := textBase(label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface), s.Overflow(s.Clip))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	done := ui.Local(root, "done", func() bool { return false })
	if progress < 1 {
		*done = false
	} else if !*done {
		*done = true
		sound.Play(sound.Success)
	}
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	shown := root.AnimateTo("progress", float32(progress), ui.Snappy)
	root.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		if shown > 0 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * shown, H: r.H}, s.Palette.Accent.Alpha(0.2), 0)
		}
	}))
	return root.Children(func() {
		if progress >= 1 {
			ui.Icon(icon.Must("check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
		} else {
			ui.Text(label).Style(s.SingleLine(true))
		}
	})
}

// DownloadButton fills with progress and checks when done.
func DownloadButton(label string, progress float64) ui.Element {
	return progressButton(label, progress)
}
