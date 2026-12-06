package flow

import (
	"github.com/egoist/mygo/ui"
)

// panel boxes a floating control with the shared card skin, so every
// overlay reads as one family instead of four unrelated popups.
func panel(c *ui.Context, w float32) ui.Element {
	t := c.Theme()
	return ui.Box(c).Width(w).Gap(t.Space(0.5)).
		Background(t.Surface).Border(1, t.Border).Radius(t.Radius).
		Shadow(0, 6, 18, 0, ui.RGB(0, 0, 0).Alpha(0.20))
}

// poke notifies the host of a control edit and asks for a fresh frame.
// It only closes over c, never over a canvas element handle, which is
// the difference between a safe overlay and the crash we already fixed.
func poke(c *ui.Context, change func()) {
	if change != nil {
		change()
	}
	c.Invalidate()
}

// pressFace shrinks a control while it is held, the way kit.Press does.
// flow sits in kit's own tier, so the layering check forbids the import;
// the pose is copied here rather than the feedback left out.
func pressFace(e ui.Element) ui.Element {
	p := ui.Pose{}
	if e.Pressed() {
		p.Scale = 0.97
	}
	return e.AnimatePose(p, ui.Snappy)
}
