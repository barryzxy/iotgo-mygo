package project

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TimelineTask is one Gantt interval as span fractions.
type TimelineTask struct {
	Title      string
	Start, End float64
}

// TimelineOptions head the span with evenly spaced Ticks.
type TimelineOptions struct{ Ticks []string }

// Timeline shows Gantt bars by task; drag resizes; cue Tick.
func Timeline(tasks *[]TimelineTask, o TimelineOptions) ui.Element {
	c := ui.Current()
	if tasks == nil || len(*tasks) == 0 {
		panic("project: Timeline needs tasks")
	}
	names := make([]string, len(*tasks))
	for i, task := range *tasks {
		if task.Start < 0 || task.End <= task.Start || task.End > 1 || !finite(task.Start) || !finite(task.End) {
			panic(fmt.Sprintf("project: Timeline task %q has an invalid span", task.Title))
		}
		names[i] = task.Title
	}
	unique("Timeline", names)
	t := c.Theme()
	palette := []s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning, s.Palette.Danger}
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).Role(ui.RoleGroup)
	root.Children(func() {
		if len(o.Ticks) > 0 {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
				// TODO(mygo 1.0): .Width(t.Space(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(s.Width(t.Space(24)), s.NoShrink(true))
				ui.Row().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					for i, tick := range o.Ticks {
						// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
						c.Key(i)
						ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.65)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(tick).Style(s.FontSize(t.Rem(0.65)), s.FontWeight(s.Bold), s.SingleLine(true), s.MinWidth(0))
						})
					}
				})
			})
		}
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i, task := range *tasks {
			ink := palette[i%len(palette)]
			c.Key(task.Title)
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center))
			kit.Stagger(root, row, i).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Width(t.Space(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(task.Title).Style(s.FontSize(t.Rem(0.8)), s.Width(t.Space(24)), s.NoShrink(true), s.SingleLine(true))
				// TODO(mygo 1.0): .Height(t.Space(7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				track := ui.Box().Style(s.Grow(1), s.MinWidth(0), s.Height(t.Space(7)), s.Radius(t.Radius), s.Overflow(s.Clip), s.Cursor(s.CursorResizeEW))
				// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
				moved := ui.Local(track, "moved", func() bool { return false })
				// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
				dx, _, held := track.Dragged()
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				track.Background(track.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(0.5).Mix(t.SurfaceHover, unit(track.Hovered())), ui.Snappy))
				fill := track.AnimateColor("ink", ink.Alpha(0.7).Mix(ink, unit(held || *moved)), ui.Snappy)
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				lo := track.AnimateTo("lo", float32(task.Start), ui.Snappy)
				hi := track.AnimateTo("hi", float32(task.End), ui.Snappy)
				kit.Settle(track, []float32{track.LayoutBounds().W}, func() []float32 { return []float32{track.LayoutBounds().W} })
				ticks := len(o.Ticks)
				track.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
					for k := 1; k < ticks; k++ {
						x := r.X + r.W*float32(k)/float32(ticks)
						p.Line(x, r.Y, x, r.Y+r.H, 1, s.Palette.Border.Alpha(0.7))
					}
					inset := t.Space(1)
					bar := ui.Rect{X: r.X + r.W*lo, Y: r.Y + inset, W: r.W * (hi - lo), H: r.H - 2*inset}
					p.Fill(bar, fill, t.Space(1))
					grip := t.Space(0.5)
					p.Fill(ui.Rect{X: bar.X + bar.W - 3*grip, Y: bar.Y + bar.H/4, W: grip, H: bar.H / 2}, s.Palette.AccentText.Alpha(0.8), grip/2)
				}))
				if held {
					width := track.LayoutBounds().W
					if dx != 0 && width > 0 {
						cur := (*tasks)[i]
						next := min(1, max(cur.Start+min(0.05, cur.End-cur.Start), cur.End+float64(dx)/float64(width)))
						if next != (*tasks)[i].End {
							(*tasks)[i].End = next
							root.SetChanged()
							*moved = true
						}
					}
				} else if *moved {
					*moved = false
					sound.Play(sound.Tick)
					kit.Log("Timeline", "resized", "index", i)
				}
			})
		}
	})
	return root
}
