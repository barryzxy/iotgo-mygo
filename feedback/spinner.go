package feedback

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// SpinSize is a Spinner's size step.
)

type SpinSize uint8

// The three Spinner sizes.
const (
	SpinMedium SpinSize = iota
	SpinSmall
	SpinLarge
)

// SpinnerOptions tune a Spinner.
type SpinnerOptions struct {
	// Size picks small, medium or large; medium when zero.
	Size SpinSize
}

// Spinner is an arc turning around a faint ring.
func Spinner(label string, o SpinnerOptions) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("feedback: Spinner needs a label")
	}
	t := ui.Untrack(c.Theme)
	var size float32
	switch o.Size {
	case SpinSmall:
		size = t.Space(4)
	case SpinMedium:
		size = t.Space(6)
	case SpinLarge:
		size = t.Space(10)
	default:
		panic("feedback: unknown SpinSize")
	}
	w := max(1.5, size/10)
	return ui.Box().Style(s.Width(size), s.Height(size)).Style(s.NoShrink(true)).Role(ui.RoleProgress).Label(label).Range(0, 1, -1).Draw(func(p *ui.Painter, r ui.Rect) {
		p.AnimationFrame()
		cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2-w
		turn := float32(p.Now().UnixMilli()%800) / 800 * 360
		var ring, arc ui.Path
		p.StrokePath(ring.Circle(cx, cy, rad), w, s.Palette.Accent.Alpha(0.18))
		p.Transform(ui.Rotation(turn).Around(cx, cy), func() { p.StrokePath(arc.Circle(cx, cy, rad).Trim(0, 0.28), w, s.Palette.Accent) })
	})
}
