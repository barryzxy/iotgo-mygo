package agent

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RunState is where an agent's run stands.
type RunState uint8

// Run states.
const (
	Idle RunState = iota
	Working
	Blocked
	Done
	runStateCount
)

// AgentStatusOptions name the states.
type AgentStatusOptions struct {
	Idle, Working, Blocked, Done string
}

// AgentStatus shows a state dot and text.
func AgentStatus(state RunState, o AgentStatusOptions) ui.Element {
	c := ui.Current()
	if state >= runStateCount {
		panic(fmt.Sprintf("agent: AgentStatus state %d unknown", state))
	}
	def(&o.Idle, "Idle")
	def(&o.Working, "Working")
	def(&o.Blocked, "Blocked")
	def(&o.Done, "Done")
	t := c.Theme()
	names := [4]string{o.Idle, o.Working, o.Blocked, o.Done}
	inks := [4]s.Color{s.Palette.TextMuted, s.Palette.Accent, s.Palette.Warning, s.Palette.Success}
	name := names[state]
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999)).Role(ui.RoleStatus).Label(name)
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	ink := root.AnimateColor("ink", inks[state], ui.Snappy)
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	root.Style(s.Background(ink.Alpha(0.12))).Style(s.TextColor(ink))
	halo := float32(0)
	if state == Working {
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
		halo = float32(root.Loop("pulse", 1400*time.Millisecond, ui.Linear))
	}
	return root.Children(func() {
		// TODO(mygo 1.0): .Margin(-t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		dot := ui.Box().Style(s.Width(t.Space(4)), s.Height(t.Space(4))).Style(s.NoShrink(true), s.Margin(-t.Space(1)))
		dot.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/4
			if halo > 0 {
				grow := rad * (1 + float32(math.Sqrt(float64(halo))))
				p.Fill(ui.Rect{X: cx - grow, Y: cy - grow, W: 2 * grow, H: 2 * grow}, ink.Alpha(0.4*(1-halo)), 999)
			}
			p.Fill(ui.Rect{X: cx - rad, Y: cy - rad, W: 2 * rad, H: 2 * rad}, ink, 999)
		}))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(name).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold)).ContentTransition(ui.ContentTransition{})
	})
}
