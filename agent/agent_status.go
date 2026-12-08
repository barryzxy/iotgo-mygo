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
func AgentStatus(state func() RunState, o AgentStatusOptions) ui.Element {
	c := ui.Current()
	st := state()
	if st >= runStateCount {
		panic(fmt.Sprintf("agent: AgentStatus state %d unknown", st))
	}
	def(&o.Idle, "Idle")
	def(&o.Working, "Working")
	def(&o.Blocked, "Blocked")
	def(&o.Done, "Done")
	t := ui.Untrack(c.Theme)
	names := [4]string{o.Idle, o.Working, o.Blocked, o.Done}
	inks := [4]s.Color{s.Palette.TextMuted, s.Palette.Accent, s.Palette.Warning, s.Palette.Success}
	sgen := extGen(state)
	pulseLoop := ui.Loop(1400*time.Millisecond, ui.Linear)
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999)).Role(ui.RoleStatus).Label(func() string { return names[state()] })
	root.Style(s.Background(func() s.Color { ink := inks[state()]; return ink.Alpha(0.12) }))
	root.Style(s.TextColor(func() s.Color { return inks[state()] }))
	return root.Children(func() {
		ui.DynamicOn(sgen.Get, func(int) {
			st := state()
			name := names[st]
			ink := inks[st]
			dot := ui.Box().Style(s.Width(t.Space(4)), s.Height(t.Space(4))).Style(s.NoShrink(true), s.Margin(-t.Space(1)))
			dot.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/4
				ci := ink
				halo := float32(0)
				if st == Working {
					halo = pulseLoop.Get()
				}
				if halo > 0 {
					grow := rad * (1 + float32(math.Sqrt(float64(halo))))
					p.Fill(ui.Rect{X: cx - grow, Y: cy - grow, W: 2 * grow, H: 2 * grow}, ci.Alpha(0.4*(1-halo)), 999)
				}
				p.Fill(ui.Rect{X: cx - rad, Y: cy - rad, W: 2 * rad, H: 2 * rad}, ci, 999)
				p.RepaintNext()
			}))
			ui.Text(name).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold)).ContentTransition(ui.ContentTransition{})
		})
	})
}
