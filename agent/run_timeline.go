package agent

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RunStep is one step of a RunTimeline.
type RunStep struct {
	Name     string
	Duration time.Duration
	State    StepState
}

// RunTimelineOptions word the summary.
type RunTimelineOptions struct {
	Format string
}

// RunTimeline shows steps of a run as growing waterfall bars.
func RunTimeline(label string, steps []RunStep, o RunTimelineOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(steps) == 0 {
		panic(fmt.Sprintf("agent: RunTimeline %q needs a label and steps", label))
	}
	total := time.Duration(0)
	for _, s := range steps {
		if s.Name == "" || s.Duration < 0 || s.State > StepFailed {
			panic(fmt.Sprintf("agent: RunTimeline %q step %q needs a name, a duration and a known state", label, s.Name))
		}
		total += s.Duration
	}
	if total <= 0 {
		panic(fmt.Sprintf("agent: RunTimeline %q needs a positive total", label))
	}
	def(&o.Format, "%d steps · %s")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Padding(t.Space(3)), style.Radius(t.Radius), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.
		Border)).Role(ui.RoleList).Label(label)
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
	g := root.Keyframes("crychic.grow", []ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	return root.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
			ui.Text(label).Style(style.FontWeight(style.Bold), style.Grow(1), style.SingleLine(true))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(fmt.Sprintf(o.Format, len(steps), clock(total))).Style(style.FontSize(t.Rem(0.8)), style.TextColor(style.Palette.TextMuted))
		})
		start := time.Duration(0)
		for i, s := range steps {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			from, span := float32(start)/float32(total), float32(s.Duration)/float32(total)
			start += s.Duration
			ink := style.Palette.Accent
			switch s.State {
			case StepDone:
				ink = style.Palette.Success
			case StepFailed:
				ink = style.Palette.Danger
			case StepPending:
				ink = style.Palette.TextMuted
			}
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Role(ui.RoleListItem).Label(s.Name)
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(row, style.Transform{X: -t.Space(2)}, time.Duration(i)*50*time.Millisecond)
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			x := row.AnimateTo("from", from, ui.Smooth)
			w := row.AnimateTo("span", span, ui.Smooth) * g
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			ink = row.AnimateColor("ink", ink, ui.Snappy)
			row.Children(func() {
				mark(s.State)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Width(t.Space(26)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(s.Name).Style(style.FontSize(t.Rem(0.85)), style.Width(t.Space(26)), style.NoShrink(true), style.SingleLine(true))
				// TODO(mygo 1.0): .Height(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				track := ui.Box().Style(style.Grow(1), style.Height(t.Space(2)), style.Radius(999), style.Background(style.Palette.Surface))
				track.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
					if w > 0 {
						p.Fill(ui.Rect{X: r.X + r.W*x, Y: r.Y, W: max(r.H, r.W*w), H: r.H}, ink, 999)
					}
				}))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Width(t.Space(9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(clock(s.Duration)).Style(style.FontSize(t.Rem(0.8)), style.TextColor(style.Palette.TextMuted), style.Width(t.Space(9)), style.NoShrink(true))
			})
		}
	})
}
