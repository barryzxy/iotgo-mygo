package devtools

import (
	"fmt"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Check is one endpoint; History is recent passes, oldest first.
type Check struct {
	Endpoint string
	State    HealthState
	Latency  time.Duration
	History  []bool
}

// HealthOptions word the panel; Count takes healthy and total.
type HealthOptions struct {
	Title, Healthy, Count, Passed string
	States                        [3]string
}

// Health lists endpoints with their recent checks.
func Health(checks []Check, o HealthOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Health checks")
	if len(checks) == 0 {
		panic(fmt.Sprintf("devtools: Health %q needs checks", o.Title))
	}
	names := make([]string, len(checks))
	up, down := 0, 0
	for i, k := range checks {
		validHealth("Health", k.Endpoint, k.State)
		if k.Latency < 0 || len(k.History) > 60 {
			panic(fmt.Sprintf("devtools: Health %q needs a non-negative latency and at most 60 checks", k.Endpoint))
		}
		names[i] = k.Endpoint
		switch k.State {
		case HealthUp:
			up++
		case HealthDown:
			down++
		}
	}
	unique("Health", names)
	def(&o.Healthy, "All healthy")
	def(&o.Count, "%d of %d healthy")
	def(&o.Passed, "%s%% passed")
	for i, name := range [...]string{"Healthy", "Degraded", "Down"} {
		def(&o.States[i], name)
	}
	t := ui.Untrack(c.Theme)
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("heart-pulse", o.Title, func() {
			switch {
			case up == len(checks):
				kit.Chip(o.Healthy, s.Palette.Success)
			case down > 0:
				kit.Chip(fmt.Sprintf(o.Count, up, len(checks)), s.Palette.Danger)
			default:
				kit.Chip(fmt.Sprintf(o.Count, up, len(checks)), s.Palette.Warning)
			}
		})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)))
		list.Children(func() {
			for i, k := range checks {
				ink := healthInk(t, k.State)
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius)).Key(k.Endpoint)
				rowHot := kit.
					Hover(row)

				row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.Background.Mix(t.SurfaceHover, unit(rowHot.Get()))
				}, ui.Snappy).Get))
				kit.Stagger(list, row, i).Children(func() {
					d := ui.Box().Style(s.Width(t.Space(2.5)), s.Height(t.Space(2.5))).Style(s.NoShrink(true), s.Radius(999))
					d.Style(s.Background(ui.AnimateColorTo(func() s.Color { return ink }, ui.Snappy).Get))
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						ui.Text(k.Endpoint).Style(s.Font("monospace"), s.FontSize(t.Rem(0.78)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							ui.Text(o.States[k.State]).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.TextColor(ink), s.NoShrink(true))
							dot()
							kit.Numeric(took(k.Latency)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
						})
					})
					if len(k.History) > 0 {
						history(k.History, o.Passed)
					}
				})
			}
		})
	})
	return root
}

// history is pass and fail ticks with a pass rate.
func history(runs []bool, format string) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	passed := 0
	for _, ok := range runs {
		if ok {
			passed++
		}
	}
	// At most 60 runs, so one fail shows below 100%.
	rate := float64(passed) / float64(len(runs)) * 100
	ui.Column().Style(s.Width(t.Space(30)), s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.End)).Children(func() {
		strip := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(4)))
		reveal := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
		strip.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			// 露出多少是动画读数：Draw 里 Peek，靠 follow 重画。
			shown := reveal.Peek()
			w := r.W / float32(len(runs))
			gap := min(t.Space(0.5), w/3)
			for i, ok := range runs {
				if float32(i+1) > shown*float32(len(runs))+0.999 {
					break
				}
				ink := s.Palette.Success
				if !ok {
					ink = s.Palette.Danger
				}
				p.Fill(ui.Rect{X: r.X + float32(i)*w, Y: r.Y, W: w - gap, H: r.H}, ink.Alpha(0.8), t.Space(0.25))
			}
		}))
		follow(strip, reveal)
		kit.Muted(fmt.Sprintf(format, strconv.FormatFloat(rate, 'f', 1, 64))).Style(s.FontSize(t.Rem(0.65)), s.NoShrink(true))
	})
}
