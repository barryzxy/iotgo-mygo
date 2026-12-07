package health

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Stage is a sleep stage.
type Stage int

const (
	Awake Stage = iota
	REM
	Light
	Deep
)

// SleepSpan is a stretch of the night in one stage.
type SleepSpan struct {
	Stage   Stage
	Minutes int
}

// SleepOptions word the chart; Start, if set, labels the axis.
type SleepOptions struct {
	Title, Asleep, Span, Short, Clock string
	Names                             [4]string
	Start                             time.Time
}

// Sleep draws the night's stages as stepped bars.
func Sleep(spans []SleepSpan, o SleepOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Sleep")
	if len(spans) == 0 {
		panic(fmt.Sprintf("health: Sleep %q needs spans", o.Title))
	}
	var each [4]int
	total := 0
	for i, s := range spans {
		if s.Stage < Awake || s.Stage > Deep || s.Minutes < 1 || s.Minutes > 24*60-total {
			panic(fmt.Sprintf("health: Sleep %q span %d needs a stage and 1 or more minutes within a day", o.Title, i))
		}
		each[s.Stage] += s.Minutes
		total += s.Minutes
	}
	def(&o.Asleep, "%s asleep")
	def(&o.Span, "%dh %02dm")
	def(&o.Short, "%dm")
	def(&o.Clock, "15:04")
	for i, n := range [...]string{"Awake", "REM", "Light", "Deep"} {
		def(&o.Names[i], n)
	}
	t := c.Theme()
	inks := [4]style.Color{style.Palette.Warning, t.Accent.Mix(t.Danger, 0.35), style.Palette.Accent.Alpha(0.55), t.Accent.Mix(t.Text, 0.35)}
	span := func(m int) string {
		if m < 60 {
			return fmt.Sprintf(o.Short, m)
		}
		return fmt.Sprintf(o.Span, m/60, m%60)
	}
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(style.Gap(t.Space(3)), style.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center)).Children(func() {
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(tile("moon", style.Palette.Accent, t.Space(11)), style.Transform{Scale: 0.6, Rotate: -20}, 0)
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Title).Style(style.FontSize(t.Rem(0.72)), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
				// TODO(mygo 1.0): .FontSize(t.Rem(1.2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(fmt.Sprintf(o.Asleep, span(total-each[Awake]))).Style(style.FontSize(t.Rem(1.2)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
			})
		})
		// TODO(mygo 1.0): .Height(t.Space(28)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		chart := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(28)))
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
		k := chart.Keyframes("draw", []ui.Keyframe{{Value: 0}, {At: 900 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
		chart.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			lane := r.H / 4
			for i := range 4 {
				p.Line(r.X, r.Y+lane*float32(i+1), r.X+r.W, r.Y+lane*float32(i+1), 1, style.Palette.Border.Alpha(0.6))
			}
			p.Clip(ui.Rect{X: r.X, Y: r.Y, W: r.W * k, H: r.H}, 0, func() {
				at := 0
				for _, s := range spans {
					x := r.X + r.W*float32(at)/float32(total)
					w := float32(math.Max(1, float64(r.W*float32(s.Minutes)/float32(total))))
					p.Fill(ui.Rect{X: x, Y: r.Y + lane*float32(s.Stage) + lane*0.15, W: w, H: lane * 0.7}, inks[s.Stage], t.Space(0.75))
					at += s.Minutes
				}
			})
		}))
		if !o.Start.IsZero() {
			ui.Row().Style(style.Width(style.Fill), style.Justify(style.SpaceBetween)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.66)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Start.Format(o.Clock)).Style(style.FontSize(t.Rem(0.66)), style.NoShrink(true))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.66)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Start.Add(time.Duration(total)*time.Minute).Format(o.Clock)).Style(style.FontSize(t.Rem(0.66)), style.NoShrink(true))
			})
		}
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		legend := ui.Box().Style(style.Columns(style.Repeat(2, style.Fr(1))), style.Width(style.Fill), style.Gap(t.Space(2)))
		legend.Children(func() {
			for i, name := range o.Names {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				cell := ui.Row().Style(style.Gap(t.Space(2)), style.Align(style.Center), style.MinWidth(0))
				kit.Stagger(legend, cell, i).Children(func() {
					// TODO(mygo 1.0): .Radius(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Background(inks[i]) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Style(style.Width(t.Space(2.5)), style.Height(t.Space(2.5))).Style(style.NoShrink(true), style.Radius(t.Space(0.75)), style.Background(inks[i]))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(name).Style(style.FontSize(t.Rem(0.72)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.76)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(span(each[i])).Style(style.FontSize(t.Rem(0.76)), style.FontWeight(style.Bold), style.NoShrink(true))
				})
			}
		})
	})
	return root
}
