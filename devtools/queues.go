package devtools

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Queue is one job queue; Oldest is the longest wait.
type Queue struct {
	Name    string
	Depth   int64
	Workers int
	Oldest  time.Duration
}

// QueuesOptions word the panel; Warn is the depth that warns.
type QueuesOptions struct {
	Title, Worker, Workers, Oldest, Waiting string
	Warn                                    int64
}

// Queues lists job queues with their depth.
func Queues(queues []Queue, o QueuesOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Queues")
	if len(queues) == 0 || o.Warn < 0 {
		panic(fmt.Sprintf("devtools: Queues %q needs queues and a non-negative warning depth", o.Title))
	}
	names := make([]string, len(queues))
	var total, deepest int64
	for i, q := range queues {
		if q.Depth < 0 || q.Workers < 0 || q.Oldest < 0 {
			panic(fmt.Sprintf("devtools: Queues %q needs non-negative depth, workers and wait", q.Name))
		}
		if q.Depth > math.MaxInt64-total {
			panic(fmt.Sprintf("devtools: Queues %q total depth overflows", o.Title))
		}
		total += q.Depth
		deepest = max(deepest, q.Depth)
		names[i] = q.Name
	}
	unique("Queues", names)
	def(&o.Worker, "%d worker")
	def(&o.Workers, "%d workers")
	def(&o.Oldest, "oldest %s")
	def(&o.Waiting, "%s waiting")
	if o.Warn == 0 {
		o.Warn = 1000
	}
	t := c.Theme()
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("inbox", o.Title, func() { kit.Chip(fmt.Sprintf(o.Waiting, number(total)), s.Palette.Accent) })
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)))
		list.Children(func() {
			for i, q := range queues {
				ink := s.Palette.Accent
				if q.Depth >= o.Warn {
					ink = s.Palette.Warning
				}
				if q.Workers == 0 && q.Depth > 0 {
					ink = s.Palette.Danger
				}
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(q.Name)
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				row.Background(row.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(row.Hovered())), ui.Snappy))
				kit.Stagger(list, row, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(q.Name).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							format := o.Workers
							if q.Workers == 1 {
								format = o.Worker
							}
							wink := s.Palette.TextMuted
							if q.Workers == 0 {
								wink = s.Palette.Danger
							}
							// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Textf(format, q.Workers).Style(s.FontSize(t.Rem(0.7)), s.TextColor(wink), s.NoShrink(true))
							if q.Depth > 0 {
								dot()
								// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Muted(fmt.Sprintf(o.Oldest, wait(q.Oldest))).Style(s.FontSize(t.Rem(0.7)), s.MinWidth(0), s.SingleLine(true))
							}
						})
					})
					// TODO(mygo 1.0): .Width(t.Space(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Width(t.Space(24)), s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.End)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .MaxWidth(t.Space(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						n := kit.Numeric(number(q.Depth)).Style(s.FontSize(t.Rem(0.95)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(24)), s.SingleLine(true)).
							ContentTransition(ui.ContentTransition{Numeric: true})
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						n.TextColor(n.AnimateColor("ink", ink, ui.Snappy))
						share := float32(0)
						if deepest > 0 {
							share = float32(float64(q.Depth) / float64(deepest))
						}
						// TODO(mygo 1.0): .Height(t.Space(1.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						meter(share, ink).Style(s.Height(t.Space(1.25)))
					})
				})
			}
		})
	})
	return root
}

// wait formats a queue wait in fitting units.
func wait(d time.Duration) string {
	if d < time.Minute {
		return took(d)
	}
	return span(int64(d / time.Second))
}
