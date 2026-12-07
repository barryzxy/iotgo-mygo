package project

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MindMapOptions word the add button.
type MindMapOptions struct{ Add string }

// MindMap shows nodes branching from a center; cue Pop.
func MindMap(center string, branches []string, added *int, o MindMapOptions) ui.Element {
	c := ui.Current()
	if center == "" || added == nil || *added < -1 || *added > len(branches) || len(branches) > 8 {
		panic(fmt.Sprintf("project: MindMap %q needs state and at most 8 branches", center))
	}
	unique("MindMap", branches)
	def(&o.Add, "Add branch")
	t := c.Theme()
	nodeH, pad, gap, centerW, centerH := t.Space(9), t.Space(3), t.Space(2), t.Space(26), t.Space(11)
	root := card()
	root.Children(func() {
		// TODO(mygo 1.0): .Height(t.Space(80)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		canvas := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(80)))
		w, h := canvas.LayoutBounds().W, t.Space(80)
		kit.Settle(canvas, []float32{w}, func() []float32 { return []float32{canvas.LayoutBounds().W} })
		cx, cy := w/2, h/2
		// Side nodes fit between the center and the edge.
		nodeW := min(t.Space(24), max(0, cx-centerW/2-gap-pad))
		rx, ry := cx-nodeW/2-pad, cy-nodeH/2-pad
		at := func(k int) (float32, float32) {
			a := -math.Pi/2 + 2*math.Pi*float64(k)/float64(len(branches))
			return cx + rx*float32(math.Cos(a)), cy + ry*float32(math.Sin(a))
		}
		grow := make([]float32, len(branches))
		for k, branch := range branches {
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
			grow[k] = canvas.Keyframes("grow."+branch, []ui.Keyframe{{Value: 0}, {At: 400 * time.Millisecond, Value: 1, Ease: ui.EaseOut}},
				ui.KeyframeOptions{Delay: time.Duration(k) * 50 * time.Millisecond})
		}
		canvas.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			for k, branch := range branches {
				x, y := at(k)
				var path ui.Path
				mx := r.X + cx + (x-cx)/2
				path.MoveTo(r.X+cx, r.Y+cy).CubeTo(mx, r.Y+cy, mx, r.Y+y, r.X+x, r.Y+y)
				p.StrokePath(path.Trim(0, grow[k]), 1.5, labelInk(t, branch).Alpha(0.55))
			}
		}))
		canvas.Children(func() {
			// TODO(mygo 1.0): .Left(cx - centerW/2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Top(cy - centerH/2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.Position(s.Absolute), s.Left(cx-centerW/2), s.Top(cy-centerH/2), s.Align(s.Center), s.Justify(s.Center), s.Padding(0, t.Space(3)), s.Radius(999), s.Background(s.Palette.
				Accent), s.Shadow(s.BoxShadow{X: 0, Y: 2, Blur: 6, Spread: 0, Color: kit.Shade(0.12)})).Style(s.Width(centerW), s.Height(centerH)).Label(center).
				Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(center).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.TextColor(s.Palette.AccentText), s.MinWidth(0), s.SingleLine(true))
				})
			for k, branch := range branches {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(branch)
				x, y := at(k)
				ink := labelInk(t, branch)
				// TODO(mygo 1.0): .Left(x - nodeW/2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Top(y - nodeH/2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(t.Background.Mix(ink, 0.14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Border(ink.Alpha(0.45)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				node := ui.Box().Style(s.Position(s.Absolute), s.Left(x-nodeW/2), s.Top(y-nodeH/2), s.Align(s.Center), s.Justify(s.Center), s.Padding(0, t.Space(2)), s.Radius(999), s.Background(t.Background.Mix(ink, 0.14)), s.BorderWidth(1), s.BorderColor(ink.Alpha(0.45))).Style(s.Width(nodeW), s.Height(nodeH)).Label(branch)

				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(node, s.Transform{Scale: 0.5}, time.Duration(k)*50*time.Millisecond).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(branch).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.TextColor(ink), s.MinWidth(0), s.SingleLine(true))
				})
			}
		})
		full := len(branches) == 8
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(2.5)), s.BorderColor(s.Palette.Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.ButtonBase().Label(o.Add).Style(s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(999)).Disabled(full))
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(b.Hovered())) }, ui.Snappy).Get))
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Accent, unit(b.Hovered())) }, ui.Snappy).Get))
			b.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					glyph("plus", 14)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Add).Style(s.FontSize(t.Rem(0.78)), s.NoShrink(true))
				})
			})
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			b.OnClick(func() {
				if !full {
					*added = len(branches)
					root.SetChanged()
					sound.Play(sound.Pop)
					kit.Log("MindMap", "added", "count", len(branches)+1)
				}
			})
		})
	})
	return root
}
