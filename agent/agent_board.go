package agent

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BoardAgent is one card of an AgentBoard.
type BoardAgent struct {
	Name, Task string
	Status     RunState
}

// AgentBoardOptions tune an AgentBoard.
type AgentBoardOptions struct {
	Status AgentStatusOptions
	Empty  string
}

func boardAgentsKey(agents []BoardAgent) string {
	var b strings.Builder
	for _, a := range agents {
		fmt.Fprintf(&b, "%s:%d;", a.Name, a.Status)
	}
	return b.String()
}

// AgentBoard shows agents as cards in status columns; cards move.
func AgentBoard(label string, agents []BoardAgent, o AgentBoardOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(agents) == 0 {
		panic(fmt.Sprintf("agent: AgentBoard %q needs a label and agents", label))
	}
	seen := map[string]bool{}
	for _, a := range agents {
		if a.Name == "" || a.Status >= runStateCount || seen[a.Name] {
			panic(fmt.Sprintf("agent: AgentBoard %q needs unique named agents in known states", label))
		}
		seen[a.Name] = true
	}
	def(&o.Status.Idle, "Idle")
	def(&o.Status.Working, "Working")
	def(&o.Status.Blocked, "Blocked")
	def(&o.Status.Done, "Done")
	def(&o.Empty, "None")
	t := ui.Untrack(c.Theme)
	names := [4]string{o.Status.Idle, o.Status.Working, o.Status.Blocked, o.Status.Done}
	root := ui.Box().Style(style.Columns(style.Repeat(2, style.Fr(1))), style.Width(style.Fill), style.Gap(t.Space(2))).Role(ui.RoleGroup).Label(label)
	gen := listGen()
	onFrame(func() string { return boardAgentsKey(agents) }, func(_, _ string) { bumpList(gen) })
	mount := c.Now()
	c.After(time.Second, func() { bumpList(gen) })
	return root.Children(func() {
		for _, state := range []RunState{Working, Blocked, Idle, Done} {
			st := state
			ui.Column().Style(style.MinWidth(0), style.Gap(t.Space(2)), style.Padding(t.Space(2)), style.Radius(t.Radius), style.Background(style.Palette.Surface)).Role(ui.RoleList).Label(names[st]).Key(strconv.Itoa(int(st))).Children(func() {
				ui.DynamicOn(gen.Get, func(int) {
					n := 0
					for _, a := range agents {
						if a.Status == st {
							n++
						}
					}
					ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
						AgentStatus(func() RunState { return st }, o.Status)
						ui.Box().Style(style.Grow(1))
						kit.Numeric(strconv.Itoa(n)).Style(style.FontSize(t.Rem(0.8)), style.TextColor(style.Palette.TextMuted))
					})
					if n == 0 {
						kit.Muted(o.Empty).Style(style.FontSize(t.Rem(0.8)), style.Padding(t.Space(2)))
						return
					}
					k := 0
					for _, a := range agents {
						if a.Status != st {
							continue
						}
						card := kit.Card().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Padding(t.Space(2)), rowMotion, ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 400 * time.Millisecond, Ease: ui.EaseOut}, Position: true})).Role(ui.RoleListItem).Label(a.Name).Key(a.Name)
						if c.Now().Sub(mount) < time.Second {
							kit.Arrive(card, style.Transform{Y: t.Space(2), Scale: 0.96}, time.Duration(k)*50*time.Millisecond)
						}
						k++
						kit.Lift(card)
						card.Children(func() {
							ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
								AgentAvatar(a.Name, nil, func() bool { return a.Status == Working })
								ui.Text(a.Name).Style(style.FontWeight(style.Bold), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
							})
							if a.Task != "" {
								kit.Muted(a.Task).Style(style.FontSize(t.Rem(0.8)), style.Wrap(true))
							}
						})
					}
				})
			})
		}
	})
}
