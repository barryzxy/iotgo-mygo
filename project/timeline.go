package project

import (
	"fmt"
	"slices"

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
	t := ui.Untrack(c.Theme)
	// at 每次现查任务在位次里的下标：宿主换过顺序后，装配时的下标就写到别人身上了。
	at := func(title string) int {
		return slices.IndexFunc(*tasks, func(task TimelineTask) bool { return task.Title == title })
	}
	palette := []s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning, s.Palette.Danger}
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).Role(ui.RoleGroup)
	root.Children(func() {
		if len(o.Ticks) > 0 {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
				ui.Box().Style(s.Width(t.Space(24)), s.NoShrink(true))
				ui.Row().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					for i, tick := range o.Ticks {
						ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
							kit.Muted(tick).Style(s.FontSize(t.Rem(0.65)), s.FontWeight(s.Bold), s.SingleLine(true), s.MinWidth(0))
						}).Key(i)
					}
				})
			})
		}
		for i, task := range *tasks {
			ink := palette[i%len(palette)]
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Key(task.Title)
			kit.Stagger(root, row, i).Children(func() {
				ui.Text(task.Title).Style(s.FontSize(t.Rem(0.8)), s.Width(t.Space(24)), s.NoShrink(true), s.SingleLine(true))
				track := ui.Box().Style(s.Grow(1), s.MinWidth(0), s.Height(t.Space(7)), s.Radius(t.Radius), s.Overflow(s.Clip), s.Cursor(s.CursorResizeEW))
				trackHot := kit.
					Hover(track)

				moved := ui.NewSignal(false)
				held := ui.NewSignal(false)
				// 1.0 里拖拽是事件，不是每帧回头问控件：按下记起点，移动按增量
				// 改右端，松开报一声。柱子两端各拿一条信号，动画与绘制都读它们。
				start, end := ui.NewSignal(task.Start), ui.NewSignal(task.End)
				// 落盘按标题找人：拖动途中宿主重排过，旧下标已经指向别的任务。
				ui.Watch(end.Get, func(v, _ float64) {
					if j := at(task.Title); j >= 0 {
						(*tasks)[j].End = v
					}
				})
				var lastX float32
				track.OnPointer(func(ev ui.PointerEvent) {
					switch ev.Kind {
					case ui.PointerPress:
						lastX = ev.X
						held.Set(true)
					case ui.PointerMove:
						if !held.Peek() {
							return
						}
						dx, width := ev.X-lastX, track.LayoutBounds().W
						lastX = ev.X
						if dx == 0 || width <= 0 {
							return
						}
						next := min(1, max(start.Peek()+min(0.05, end.Peek()-start.Peek()), end.Peek()+float64(dx)/float64(width)))
						if next != end.Peek() {
							end.Set(next)

							moved.Set(true)
						}
					case ui.PointerRelease, ui.PointerCancel:
						if !held.Peek() {
							return
						}
						held.Set(false)
						if moved.Peek() {
							moved.Set(false)
							sound.Play(sound.Tick)
							kit.Log("Timeline", "resized", "index", at(task.Title))
						}
					}
				})
				track.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return s.Palette.SurfaceHover.Alpha(0.5).Mix(t.SurfaceHover, unit(trackHot.Get()))
				}, ui.Snappy).Get))
				// 柱身颜色跟着「正被拖」与「这次拖过」两条信号走。
				fill := ui.AnimateColorTo(func() s.Color { return ink.Alpha(0.7).Mix(ink, unit(held.Get() || moved.Get())) }, ui.Snappy)
				lo := ui.AnimateTo(func() float32 { return float32(start.Get()) }, ui.Snappy)
				hi := ui.AnimateTo(func() float32 { return float32(end.Get()) }, ui.Snappy)
				kit.Settle(track, []float32{track.LayoutBounds().W}, func() []float32 { return []float32{track.LayoutBounds().W} })
				ticks := len(o.Ticks)
				track.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
					for k := 1; k < ticks; k++ {
						x := r.X + r.W*float32(k)/float32(ticks)
						p.Line(x, r.Y, x, r.Y+r.H, 1, s.Palette.Border.Alpha(0.7))
					}
					inset := t.Space(1)
					bar := ui.Rect{X: r.X + r.W*lo.Get(), Y: r.Y + inset, W: r.W * (hi.Get() - lo.Get()), H: r.H - 2*inset}
					p.Fill(bar, fill.Get(), t.Space(1))
					grip := t.Space(0.5)
					p.Fill(ui.Rect{X: bar.X + bar.W - 3*grip, Y: bar.Y + bar.H/4, W: grip, H: bar.H / 2}, s.Palette.AccentText.Alpha(0.8), grip/2)
				}))
			})
		}
	})
	return root
}
