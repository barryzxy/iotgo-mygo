package flow

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// zoomEase is how long the screen takes to come to a size the operator
// asked for: long enough to see where it came from, short enough not to
// keep them waiting for what is on the far side of it.
const zoomEase = 180 * time.Millisecond

// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
// TODO(mygo 1.0): ui.Handle is gone: an ui.Element lasts as long as the element; keep it with .Ref(&el)
// View is where an operator has a screen:
// how large it is drawn, how far it
// is scrolled, and what is chosen. The app keeps it, so the screen holds its
// place over a rebuild, a page change and
// a new Doc of the same screen. Its
// zero value fits the screen and chooses nothing.
type View struct {
	// Zoom is how many window DIPs one unit of the screen is drawn at. Zero
	// asks for the whole screen at once, which is what a screen shows until
	// the operator zooms into it.
	Zoom float32
	// Scroll is where the canvas is scrolled. The scroll container writes
	// there as the operator wheels or trackpads, and the view writes there
	// too while a drag pans it.
	Scroll ui.ScrollState
	// Selected is the node the operator chose and Hovered the one the
	// pointer is on, by their IDs. Empty names nothing.
	Selected string
	Hovered  string

	// fit is the factor that shows the whole screen at the size the canvas
	// last had, and at is the factor it was last drawn at. A build knows
	// the size it had, not the one it
	// is about to have, so the first frame
	// of a screen, and every frame after a resize, is a step behind.
	fit, at float32
	// want is the factor the operator asked for, and easeFrom the one the
	// move to it started at, when it started and where it is going. The
	// factor drawn is read from the clock rather than written to it, so a
	// build only ever reads where the move has got to.
	want, easeFrom float32
	easeStart      time.Time
	// reveal is the node asked to come into view, until a frame shows it.
	reveal string
	// pan is a drag in progress: where the pointer took hold of the canvas,
	// and how far the content was scrolled then.
	pan      *Point
	panStart Point
	// press is where the canvas took hold of the pointer, in its own DIPs,
	// so a release there is a pipe being chosen and a release that strayed
	// is the end of a drag.
	press *Point
	// look is the overview being held: its moves follow the pointer instead
	// of passing over it, until the press is let go of.
	look bool
	// keys is the screen's own handle, which is what the zoom and the fit
	// answer to while the focus sits anywhere inside this screen.
	keys ui.Handle
}

// RevealTo asks the screen to bring that node into view, as an alarm the
// operator has not seen is worth. The ask is spent once a frame shows it.
func (v *View) RevealTo(id string) { v.reveal = id }

// Fit draws the whole screen at once again, whatever the operator zoomed to.
func (v *View) Fit() { v.Zoom = 0 }

// Select remembers the node chosen, over the one chosen before it.
func (v *View) Select(id string) { v.Selected = id }

// ZoomBy makes the screen larger (dir 1) or smaller (dir -1) by the step the
// options allow, from the size it is drawn at rather than from whatever the
// operator last asked for, so it works the same from a fitted screen.
func (v *View) ZoomBy(dir float32, o ViewOptions) {
	v.Zoom = clampViewZoom(v.at*float32(math.Pow(float64(o.step()), float64(dir))), o)
}

// scaleBy multiplies the zoom by a factor that comes as it happens, as a
// pinch or a trackpad does, leaving a fitted screen fitted to nothing.
func (v *View) scaleBy(k float32, o ViewOptions) {
	if k <= 0 {
		return
	}
	if v.Zoom == 0 {
		v.Zoom = v.at
	}
	v.Zoom = clampViewZoom(v.Zoom*k, o)
}

// setZoom is the factor to draw at, given the size the canvas has, and
// remembers the fit measured from it. A new ask starts a move from the
// factor on the screen, which is why the factor comes from the clock of the
// frame rather than from the ask itself.
func (v *View) setZoom(d *Doc, avail ui.Rect, o ViewOptions, now time.Time) float32 {
	v.fit = fitZoom(d, avail)
	want := v.wantZoom(o)
	if want != v.want {
		if v.at > 0 && v.want > 0 {
			v.easeFrom, v.easeStart = v.at, now
		} else {
			// Nothing is on the screen yet to move from: the first size a
			// screen is drawn at, and the size after a window was too small
			// to measure, simply shows.
			v.easeStart = time.Time{}
		}
		v.want = want
	}
	if v.easeStart.IsZero() {
		v.at = want
		return v.at
	}
	p := float64(now.Sub(v.easeStart)) / float64(zoomEase)
	if p >= 1 {
		v.easeStart = time.Time{}
		v.at = want
		return v.at
	}
	// A zoom is a scale, so it eases as
	// one does: the same share of what is
	// left of the way in the same share
	// of the time, and the same look for
	// a screen made larger as for one made smaller.
	p = 1 - math.Pow(1-p, 3)
	v.at = v.easeFrom * float32(math.Pow(float64(want/v.easeFrom), p))
	return v.at
}

// wantZoom is the factor to draw at: what the operator asked for, or the
// whole screen when the ask is for nothing in particular.
func (v *View) wantZoom(o ViewOptions) float32 {
	switch {
	case v.Zoom != 0:
		return clampViewZoom(v.Zoom, o)
	case v.fit > 0:
		return v.fit
	}
	return 1
}

// easing says the screen is still on its way to the size asked for, which
// is how long a build keeps asking for the frames to show it in.
func (v *View) easing() bool { return !v.easeStart.IsZero() }

// settling is the fit for a canvas whose size the build could not know: the
// first frame of a screen, and a frame of a window just resized. Zero says
// what is drawn already is what fits, which is why asking for one more frame
// stops asking.
func (v *View) settling(d *Doc, r ui.Rect) float32 {
	if v.Zoom != 0 {
		return 0
	}
	got := fitZoom(d, r)
	if got > 0 && math.Abs(float64(got-v.at)) > 1e-3 {
		return got
	}
	return 0
}

// takeReveal is the node waiting to come into view, which spends the ask.
func (v *View) takeReveal() string {
	id := v.reveal
	v.reveal = ""
	return id
}

// fitZoom is the factor that draws the whole screen inside r, or zero when
// either has no size to measure.
func fitZoom(d *Doc, r ui.Rect) float32 {
	if d.Width <= 0 || d.Height <= 0 || r.W <= 0 || r.H <= 0 {
		return 0
	}
	return min(r.W/d.Width, r.H/d.Height)
}

// clampViewZoom keeps a zoom between what the operator is allowed.
func clampViewZoom(z float32, o ViewOptions) float32 {
	return min(max(z, o.min()), o.max())
}

// nodeRect is where a node sits on the canvas, in window DIPs.
func nodeRect(b Box, zoom float32) ui.Rect {
	return ui.Rect{X: b.X * zoom, Y: b.Y * zoom, W: b.W * zoom, H: b.H * zoom}
}

// round puts a size onto a pixel, so a
// lamp or a line of text does not sit
// half over one.
func round(v float32) float32 { return float32(math.Round(float64(v))) }
