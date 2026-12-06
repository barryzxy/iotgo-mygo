package feedback

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// MorphLoader is a solid tile that turns while its corners round from a square
// into a circle and back. The rotation reads only while the shape is angular
// and vanishes at the circle, so the eye sees a breathing spin rather than a
// flat arc. It is a distinct motion from Spinner's fixed circular arc.
func MorphLoader(c *ui.Context, label string) ui.Element {
	if label == "" {
		panic("feedback: MorphLoader needs a label")
	}
	t := c.Theme()
	size := t.Space(6)
	return ui.Box(c).Size(size, size).Shrink(0).Role(ui.RoleProgress).Label(label).Range(0, 1, -1).Draw(func(p *ui.Painter, r ui.Rect) {
		p.AnimationFrame()
		cx, cy, half := r.X+r.W/2, r.Y+r.H/2, r.W/2
		// Inset so the turning square's diagonal never leaves the box.
		side := 1.2 * half
		ph := float32(p.Now().UnixMilli()%1200) / 1200
		turn := ph * 360
		corner := (side / 2) * (0.5 - 0.5*float32(math.Cos(float64(ph)*2*math.Pi)))
		p.Transform(ui.Rotation(turn), cx, cy, func() {
			p.Fill(ui.Rect{X: cx - side/2, Y: cy - side/2, W: side, H: side}, t.Accent, corner)
		})
	})
}
