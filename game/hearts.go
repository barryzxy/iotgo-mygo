package game

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HeartsOptions word the row; Label takes lives and max.
type HeartsOptions struct{ Label string }

// Hearts shows lives; a lost heart breaks apart.
func Hearts(lives, most int, o HeartsOptions) ui.Element {
	c := ui.Current()
	if most < 1 || most > 20 || lives < 0 || lives > most {
		panic(fmt.Sprintf("game: Hearts needs 1 to 20 hearts and 0 <= lives <= max, got %d of %d", lives, most))
	}
	def(&o.Label, "%d of %d lives")
	t := c.Theme()
	size := t.Space(9)
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Wrap(true), s.Gap(t.Space(1)), s.Align(s.Center)).Role(ui.RoleMeter).Label(fmt.Sprintf(o.Label, lives, most))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	born := ui.Local(root, "born", func() time.Time { return c.Now() })
	// Hearts built in the first instant appear still.
	settled := c.Now().Sub(*born) > 50*time.Millisecond
	if !settled {
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(51*time.Millisecond - c.Now().Sub(*born))
	}
	root.Children(func() {
		for i := range most {
			alive := i < lives
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key([2]int{i, int(unit(alive))})
			h := ui.Box().Size(size, size).Style(s.NoShrink(true))
			if alive {
				if settled {
					// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
					kit.Arrive(h, s.Transform{Scale: 0.3}, 0)
				}
				h.Draw(func(p *ui.Painter, r ui.Rect) {
					b := body(r)
					p.FillPath(heart(b), s.Palette.Danger)
					p.FillPath(ring(b.X+b.W*0.32, b.Y+b.H*0.32, b.W*0.08), s.Palette.Background.Alpha(0.5))
				})
				continue
			}
			split := float32(1)
			if settled {
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
				split = h.Keyframes("break", []ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
			}
			h.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				b := body(r)
				p.StrokePath(heart(b), t.Space(0.375), s.Palette.TextMuted.Alpha(0.5))
				if split >= 1 {
					return
				}
				// Two halves part and drop within the box margin.
				fade := s.Palette.Danger.Alpha(1 - split)
				drop := (r.Y + r.H - b.Y - b.H) * split
				gap := (b.X - r.X) * split
				p.Clip(ui.Rect{X: b.X - gap, Y: b.Y + drop, W: b.W / 2, H: b.H}, 0, func() {
					p.FillPath(heart(ui.Rect{X: b.X - gap, Y: b.Y + drop, W: b.W, H: b.H}), fade)
				})
				p.Clip(ui.Rect{X: b.X + b.W/2 + gap, Y: b.Y + drop, W: b.W / 2, H: b.H}, 0, func() {
					p.FillPath(heart(ui.Rect{X: b.X + gap, Y: b.Y + drop, W: b.W, H: b.H}), fade)
				})
			}))
		}
	})
	return root
}

// body is the heart's rect, leaving room for a break.
func body(r ui.Rect) ui.Rect {
	return ui.Rect{X: r.X + r.W*0.14, Y: r.Y + r.H*0.04, W: r.W * 0.72, H: r.H * 0.72}
}
