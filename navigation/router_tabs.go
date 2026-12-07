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
	last := ui.NewSignal[int](at)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	run := ui.NewSignal(0)
	dir := ui.NewSignal[float32](0)
	if at != last.Peek() {
		dir.Set(1)
		if (at < last.Peek()) != (c.Direction() == ui.RightToLeft) {
			dir.Set(-1)
		}
		last.Set(at)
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
				underlined(parts.Tab(), p.Name, i == at, id, nil).Key(i)
			}
		})
		kit.Change(list, sound.Select, func() {
			r.Push(pages[active].Path)
			root.SetChanged()
			kit.Log("RouterTabs", "pushed", "index", active)
		})
		ui.Box().Style(s.Width(s.Fill), s.Overflow(s.Clip)).Children(func() {
			body := ui.Column().Style(s.Width(s.Fill))
			// Replays start from the shown value; jump first.
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
			x := body.Keyframes("slide", []ui.Keyframe{{At: 0, Value: 0}, {At: time.Millisecond, Value: dir.Peek() * t.Space(8)},
				{At: 250 * time.Millisecond, Value: 0, Ease: ui.EaseOut}}, ui.KeyframeOptions{Run: *run})
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			body.Style(s.Translate(x, 0)).Children(func() { r.View(page) })
		})
	})
}
