package button

import (
	"math"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// progressButton draws a controlled progress fill and completion.
func progressButton(label string, progress any) ui.Element {
	validateProgress := func() float64 {
		p := readFloat(progress)
		if math.IsNaN(p) || math.IsInf(p, 0) || p < 0 || p > 1 {
			panic("button: progress must be between zero and one")
		}
		return p
	}
	t := ui.Untrack(ui.Current().Theme)
	shown := ui.AnimateTo(func() float32 { return float32(validateProgress()) }, ui.Snappy)

	// Crossing full is heard once, which is what an edge is for. It has to
	// be kit.WhenMoved rather than ui.Watch though: progress comes from the
	// app, so a button assembled on a finished download is already full, and
	// the zero ui.Watch hands as "before" reads that as a crossing it just
	// made — one chime per rebuild of the page.
	kit.WhenMoved(func() bool { return validateProgress() >= 1 }, func(at, _ bool) {
		if at {
			sound.Play(sound.Success)
		}
	})

	root := textBase(label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface), s.Overflow(s.Clip))
	root.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		w := r.W * shown.Get()
		if w > 0 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: w, H: r.H}, s.Palette.Accent.Alpha(0.2), 0)
		}
	}))
	return root.Children(func() {
		ui.Show(func() bool { return validateProgress() >= 1 }, func() {
			ui.Icon(icon.Must("check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
		})
		ui.Show(func() bool { return validateProgress() < 1 }, func() {
			ui.Text(label).Style(s.SingleLine(true))
		})
	})
}

// DownloadButton fills with progress and checks when done.
func DownloadButton(label string, progress any) ui.Element {
	return progressButton(label, progress)
}
