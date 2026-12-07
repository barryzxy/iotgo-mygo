package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Post is a feed card; ID tells cards apart.
type Post struct{ ID, Title, Text string }

// Feed shows cards newest first; new ones slide in.
func Feed(label string, posts []Post) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("data: Feed needs a label")
	}
	var ids []string
	for _, p := range posts {
		if p.Title == "" {
			panic(fmt.Sprintf("data: Feed %q posts need titles", label))
		}
		ids = append(ids, p.ID)
	}
	if len(ids) > 0 {
		unique("Feed", label, ids)
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleList).Label(label)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	seen := ui.Local(root, "seen", func() map[string]bool { return nil })
	fresh := 0
	for _, id := range ids {
		if !(*seen)[id] {
			fresh++
		}
	}
	if *seen != nil && fresh > 0 {
		sound.Play(sound.Notify)
		kit.Log("Feed", "arrived", "count", fresh)
	}
	*seen = map[string]bool{}
	for _, id := range ids {
		(*seen)[id] = true
	}
	// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
	slide := ui.ElementTransition{Animation: &ui.Snappy, Enter: &ui.Motion{Y: -t.Space(4)}, Exit: &ui.Motion{Collapse: true}, Position: true}
	return root.Children(func() {
		for _, p := range posts {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(p.ID)
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(theme.InsetCard.Pad())).Transition(slide).Role(ui.RoleGroup).Label(p.Title).Children(func() {
				ui.Text(p.Title).Style(s.FontWeight(s.Bold))
				if p.Text != "" {
					kit.Muted(p.Text)
				}
			})
		}
	})
}
