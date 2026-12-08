package schedule

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Resource is one room and its events.
type Resource struct {
	Name   string
	Events []Event
}

// ResourceRowsOptions set the title and hour window (default 8-20).
type ResourceRowsOptions struct {
	Title    string
	From, To int
}

// ResourceRows shows rooms as rows on a time axis.
func ResourceRows(resources []Resource, o ResourceRowsOptions) ui.Element {
	c := ui.Current()
	if len(resources) == 0 {
		panic("schedule: ResourceRows needs resources")
	}
	if o.From == 0 && o.To == 0 {
		o.From, o.To = 8, 20
	}
	if o.From < 0 || o.To > 24 || o.From >= o.To {
		panic(fmt.Sprintf("schedule: ResourceRows window %d-%d is invalid", o.From, o.To))
	}
	def(&o.Title, "Rooms")
	t := ui.Untrack(c.Theme)
	n := float32(o.To - o.From)
	root := card()
	root.Children(func() {
		kit.CardHead("door-open", o.Title, nil)
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3), t.Space(3), t.Space(3)), s.Gap(t.Space(1.5)))
		list.Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
				ui.Box().Style(s.Width(t.Space(22)), s.NoShrink(true))
				ui.Row().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					for h := o.From; h < o.To; h++ {
						ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
							kit.Muted(fmt.Sprintf("%02d", h)).Style(s.FontSize(t.Rem(0.6)))
						})
					}
				})
			})
			for i, resource := range resources {
				if resource.Name == "" {
					panic("schedule: ResourceRows room must not be empty")
				}
				validEvents("ResourceRows", resource.Events)
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Key(i)
				kit.Stagger(list, row, i).Children(func() {
					ui.Row().Style(s.Width(t.Space(22)), s.NoShrink(true), s.Gap(t.Space(1.5)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
						glyph("door-closed", 14)
						ui.Text(resource.Name).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
					})
					track := ui.Box().Style(s.Grow(1), s.MinWidth(0), s.Height(t.Space(10)), s.Radius(t.Space(1)), s.Overflow(s.Clip), s.Background(s.Palette.SurfaceHover.Alpha(0.5)))
					// 装配那一轮轨道还没被排过，LayoutBounds 是 0；视图又只装配一次，
					// 所以位置与宽度得等绘制期量出来落进信号，再让绑定跟着走。
					w := ui.NewSignal(track.LayoutBounds().W)
					kit.Settle(track, []float32{w.Peek()}, func() []float32 {
						w.Set(track.LayoutBounds().W)
						return []float32{w.Peek()}
					})
					track.Draw(func(p *ui.Painter, r ui.Rect) {
						for h := 1; h < o.To-o.From; h++ {
							x := r.X + r.W*float32(h)/n
							p.Line(x, r.Y, x, r.Y+r.H, 1, s.Palette.Border.Alpha(0.7))
						}
					})
					track.Children(func() {
						for _, e := range resource.Events {
							day := time.Date(e.Start.Year(), e.Start.Month(), e.Start.Day(), 0, 0, 0, 0, e.Start.Location())
							lo := max(0, min(1, (hours(e.Start, day)-float32(o.From))/n))
							hi := max(0, min(1, (hours(e.End, day)-float32(o.From))/n))
							if hi <= lo {
								continue
							}
							left := func() float32 { return w.Get()*lo + 1 }
							wide := func() float32 { return max(w.Get()*(hi-lo)-2, 0) }
							b := ui.Column().Style(s.Position(s.Absolute), s.Left(left), s.Width(wide), s.Top(t.Space(1)), s.Bottom(t.Space(1))).Key(e.ID)
							eventBox(e, e.Start.Location(), b, never)
						}
					})
				})
			}
		})
	})
	return root
}
