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
	t := c.Theme()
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
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)))
		list.Children(func() {
			for i, k := range checks {
				ink := healthInk(t, k.State)
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(k.Endpoint)
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				row.Background(row.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(row.Hovered())), ui.Snappy))
				kit.Stagger(list, row, i).Children(func() {
					d := ui.Box().Size(t.Space(2.5), t.Space(2.5)).Style(s.NoShrink(true), s.Radius(999))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					d.Background(d.AnimateColor("ink", ink, ui.Snappy))
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(k.Endpoint).Style(s.Font("monospace"), s.FontSize(t.Rem(0.78)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(o.States[k.State]).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.TextColor(ink), s.NoShrink(true))
							dot()
							// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
	t := c.Theme()
	passed := 0
	for _, ok := range runs {
		if ok {
			passed++
		}
	}
	// At most 60 runs, so one fail shows below 100%.
	rate := float64(passed) / float64(len(runs)) * 100
	// TODO(mygo 1.0): .Width(t.Space(30)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Width(t.Space(30)), s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.End)).Children(func() {
		// TODO(mygo 1.0): .Height(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		strip := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(4)))
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
		reveal := strip.Keyframes("reveal", []ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
		strip.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			w := r.W / float32(len(runs))
			gap := min(t.Space(0.5), w/3)
			for i, ok := range runs {
				if float32(i+1) > reveal*float32(len(runs))+0.999 {
					break
				}
				ink := s.Palette.Success
				if !ok {
					ink = s.Palette.Danger
				}
				p.Fill(ui.Rect{X: r.X + float32(i)*w, Y: r.Y, W: w - gap, H: r.H}, ink.Alpha(0.8), t.Space(0.25))
			}
		}))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.65)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(fmt.Sprintf(format, strconv.FormatFloat(rate, 'f', 1, 64))).Style(s.FontSize(t.Rem(0.65)), s.NoShrink(true))
	})
}
