package agent

import (
	"fmt"
	"strconv"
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
	t := c.Theme()
	names := [4]string{o.Status.Idle, o.Status.Working, o.Status.Blocked, o.Status.Done}
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(style.Columns(style.Repeat(2, style.Fr(1))), style.Width(style.Fill), style.Gap(t.Space(2))).Role(ui.RoleGroup).Label(label)
	board := root.ID()
	// Cards arrive once in their first column; moves fly.
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	born := ui.Local(root, "born", func() time.Time { return c.Now() })
	first := ui.Local(root, "first", func() map[string]RunState {
		m := map[string]RunState{}
		for _, a := range agents {
			m[a.Name] = a.Status
		}
		return m
	})
	young := c.Now().Sub(*born) < time.Second
	if young {
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(time.Second - c.Now().Sub(*born))
	}
	return root.Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for _, state := range []RunState{Working, Blocked, Idle, Done} {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(state)
			n := 0
			for _, a := range agents {
				if a.Status == state {
					n++
				}
			}
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(style.MinWidth(0), style.Gap(t.Space(2)), style.Padding(t.Space(2)), style.Radius(t.Radius), style.Background(style.Palette.Surface)).
				Role(ui.RoleList).Label(names[state]).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
					AgentStatus(state, o.Status)
					ui.Box().Style(style.Grow(1))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(strconv.Itoa(n)).Style(style.FontSize(t.Rem(0.8)), style.TextColor(style.Palette.TextMuted))
				})
				if n == 0 {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Empty).Style(style.FontSize(t.Rem(0.8)), style.Padding(t.Space(2)))
				}
				k := 0
				for _, a := range agents {
					if a.Status != state {
						continue
					}
					c.Key(a.Name)
					// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Transition(ui.ElementTransition{Animation: &ui.Snappy, Position: true, Match: boardCard{board, a.Name}}) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Transition(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					card := kit.Card().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Padding(t.Space(2)), ui.Animate(&ui.Transition{Animation: ui.Snappy, Position: true, Match: boardCard{board, a.Name}})).Role(ui.RoleListItem).Label(a.Name)

					if s, ok := (*first)[a.Name]; ok && s != a.Status {
						delete(*first, a.Name)
					}
					if _, ok := (*first)[a.Name]; ok && young {
						// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
						kit.Arrive(card, style.Transform{Y: t.Space(2), Scale: 0.96}, time.Duration(k)*50*time.Millisecond)
					}
					k++
					kit.Lift(card)
					card.Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
							AgentAvatar(a.Name, nil, a.Status == Working)
							ui.Text(a.Name).Style(style.FontWeight(style.Bold), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
						})
						if a.Task != "" {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(a.Task).Style(style.FontSize(t.Rem(0.8)), style.Wrap(true))
						}
					})
				}
			})
		}
	})
}

// boardCard flies a card between status columns.
type boardCard struct {
	board uint64
	name  string
}
