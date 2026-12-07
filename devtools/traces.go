package devtools

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Span is one timed operation; roots have no Parent.
type Span struct {
	ID, Parent, Name, Service string
	Start, Duration           time.Duration
	Error                     bool
}

// TracesOptions word the panel.
type TracesOptions struct{ Title string }

// Traces is a span waterfall that picks spans; cue Select.
func Traces(spans []Span, selected *string, o TracesOptions) ui.Element {
	c := ui.Current()
	if len(spans) == 0 || selected == nil {
		panic("devtools: Traces needs spans and a selection")
	}
	def(&o.Title, "Trace")
	ids := make([]string, len(spans))
	depth := map[string]int{}
	var total time.Duration
	for i, s := range spans {
		if s.Name == "" || s.Service == "" || s.Start < 0 || s.Duration < 0 {
			panic(fmt.Sprintf("devtools: Traces span %q needs a name, service and non-negative times", s.ID))
		}
		if s.Parent != "" {
			d, ok := depth[s.Parent]
			if !ok {
				panic(fmt.Sprintf("devtools: Traces span %q comes before its parent %q", s.ID, s.Parent))
			}
			depth[s.ID] = d + 1
		} else {
			depth[s.ID] = 0
		}
		if s.Start > math.MaxInt64-s.Duration {
			panic(fmt.Sprintf("devtools: Traces span %q ends past the largest duration", s.ID))
		}
		ids[i] = s.ID
		total = max(total, s.Start+s.Duration)
	}
	unique("Traces", ids)
	if total <= 0 {
		panic(fmt.Sprintf("devtools: Traces %q needs a span with time", o.Title))
	}
	t := c.Theme()
	inks := []style.Color{style.Palette.Accent, style.Palette.Success, style.Palette.Warning, t.Danger.Mix(t.Accent, 0.5)}
	services := map[string]style.Color{}
	for _, s := range spans {
		if _, ok := services[s.Service]; !ok {
			services[s.Service] = inks[len(services)%len(inks)]
		}
	}
	name := t.Space(44)
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("waypoints", o.Title, func() { kit.Chip(took(total), style.Palette.Accent) })
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Padding(t.Space(1.5), t.Space(3)), style.BorderColor(style.Palette.Border), style.BorderWidth(0, 0, 1, 0)).Children(func() {
			// TODO(mygo 1.0): .Width(name) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(style.Width(name), style.NoShrink(true))
			ui.Row().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
				// Each quarter starts with its tick and label.
				for k := range 4 {
					tick := total/4*time.Duration(k) + total%4*time.Duration(k)/4
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(t.Space(1)), style.Align(style.Center)).Children(func() {
						ui.Box().Size(1, t.Space(2.5)).Style(style.NoShrink(true), style.Background(style.Palette.Border))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.65)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(took(tick)).Style(style.Font("monospace"), style.FontSize(t.Rem(0.65)), style.MinWidth(0), style.SingleLine(true))
					})
				}
			})
			// TODO(mygo 1.0): .Width(t.Space(14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(style.Width(t.Space(14)), style.NoShrink(true))
		})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(1)))
		list.Children(func() {
			for i, s := range spans {
				on := *selected == s.ID
				ink := services[s.Service]
				if s.Error {
					ink = style.Palette.Danger
				}
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(s.ID)
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(s.Name).Style(style.Width(style.Fill), style.Padding(t.Space(1), t.Space(2)), style.Radius(t.Radius)).Checked(on))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())).Mix(style.Palette.Accent.Alpha(0.08), unit(on)), ui.Snappy))
				kit.Stagger(list, b, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
						// TODO(mygo 1.0): .Width(name) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(3) * float32(depth[s.ID])) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(style.Width(name), style.NoShrink(true), style.Gap(t.Space(1.5)), style.Align(style.Center), style.Padding(0, 0, 0, t.Space(3)*float32(depth[s.ID]))).Children(func() {
							// TODO(mygo 1.0): .Background(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Box().Size(t.Space(2), t.Space(2)).Style(style.NoShrink(true), style.Radius(999), style.Background(ink))
							// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(s.Name).Style(style.Font("monospace"), style.FontSize(t.Rem(0.75)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
						})
						// TODO(mygo 1.0): .Height(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						lane := ui.Box().Style(style.Grow(1), style.MinWidth(0), style.Height(t.Space(5)))
						// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
						grow := lane.Keyframes("grow", []ui.Keyframe{{Value: 0}, {At: 500 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
						x0 := float32(float64(s.Start) / float64(total))
						w := float32(float64(s.Duration) / float64(total))
						lane.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
							bw := max(r.W*w*grow, t.Space(0.5))
							p.Fill(ui.Rect{X: r.X + r.W*x0, Y: r.Y + r.H*0.2, W: bw, H: r.H * 0.6}, ink.Alpha(0.85), t.Radius*0.5)
						}))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.68)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Width(t.Space(14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Numeric(took(s.Duration)).Style(style.Font("monospace"), style.FontSize(t.Rem(0.68)), style.TextColor(style.Palette.TextMuted), style.Width(t.Space(14)), style.NoShrink(true), style.TextAlign(style.End))
					})
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if b.Clicked() && !on {
					*selected = s.ID
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Traces", "selected", "index", i)
				}
			}
		})
	})
	return root
}
