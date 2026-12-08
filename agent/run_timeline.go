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
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Padding(t.Space(3)), style.Radius(t.Radius), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.
		Border)).Role(ui.RoleList).Label(label)
	g := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	g.Play([]ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	return root.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Align(style.Center)).Children(func() {
			ui.Text(label).Style(style.FontWeight(style.Bold), style.Grow(1), style.SingleLine(true))
			kit.Numeric(fmt.Sprintf(o.Format, len(steps), clock(total))).Style(style.FontSize(t.Rem(0.8)), style.TextColor(style.Palette.TextMuted))
		})
		start := time.Duration(0)
		for i, s := range steps {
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
			row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Role(ui.RoleListItem).Label(s.Name)
			kit.Arrive(row, style.Transform{X: -t.Space(2)}, time.Duration(i)*50*time.Millisecond)
			x := ui.AnimateTo(func() float32 { return from }, ui.Smooth)
			w := ui.AnimateTo(func() float32 { return span }, ui.Smooth)
			inkColor := ui.AnimateColorTo(func() style.Color { return ink }, ui.Snappy)
			row.Children(func() {
				mark(s.State)
				ui.Text(s.Name).Style(style.FontSize(t.Rem(0.85)), style.Width(t.Space(26)), style.NoShrink(true), style.SingleLine(true))
				track := ui.Box().Style(style.Grow(1), style.Height(t.Space(2)), style.Radius(999), style.Background(style.Palette.Surface))
				track.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
					if barW := w.Get() * g.Get(); barW > 0 {
						p.Fill(ui.Rect{X: r.X + r.W*x.Get(), Y: r.Y, W: max(r.H, r.W*barW), H: r.H}, inkColor.Get(), 999)
					}
				}))
				kit.Numeric(clock(s.Duration)).Style(style.FontSize(t.Rem(0.8)), style.TextColor(style.Palette.TextMuted), style.Width(t.Space(9)), style.NoShrink(true))
			})
		}
	})
}
