package navigation

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RouterTabs are tabs over r's pages, which slide.
func RouterTabs(label string, r *ui.Router, pages []Page, page func(rt *ui.Route)) ui.Element {
	c := ui.Current()
	at := routed("RouterTabs", label, r, pages)
	if page == nil {
		panic(fmt.Sprintf("navigation: RouterTabs %q needs a page builder", label))
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	last := ui.Local(root, "last", func() int { return at })
	run := ui.Local(root, "run", func() uint64 { return 0 })
	dir := ui.Local(root, "dir", func() float32 { return 0 })
	if at != *last {
		*dir = 1
		if (at < *last) != (c.Direction() == ui.RightToLeft) {
			*dir = -1
		}
		*last = at
		*run++
	}
	return root.Children(func() {
		active := at
		// TODO(mygo 1.0): ui.TabsBase takes a signal in 1.0, not a pointer: keep active in a *ui.Signal and pass it
		parts := ui.TabsBase(&active)
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := parts.List.Label(label).Style(s.Gap(t.Space(1)))
		id := list.ID()
		list.Children(func() {
			for i, p := range pages {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Tab() takes no index in 1.0: the first call makes tab 0, the next tab 1, so call it in their order (it was i)
				underlined(parts.Tab(), p.Name, i == at, id, nil)
			}
		})
		if kit.Changed(list, sound.Select) {
			r.Push(pages[active].Path)
			root.SetChanged()
			kit.Log("RouterTabs", "pushed", "index", active)
		}
		ui.Box().Style(s.Width(s.Fill), s.Overflow(s.Clip)).Children(func() {
			body := ui.Column().Style(s.Width(s.Fill))
			// Replays start from the shown value; jump first.
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
			x := body.Keyframes("slide", []ui.Keyframe{{At: 0, Value: 0}, {At: time.Millisecond, Value: *dir * t.Space(8)},
				{At: 250 * time.Millisecond, Value: 0, Ease: ui.EaseOut}}, ui.KeyframeOptions{Run: *run})
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			body.Translate(x, 0).Children(func() { r.View(page) })
		})
	})
}
