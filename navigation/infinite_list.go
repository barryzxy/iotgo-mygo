package navigation

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/feedback"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// InfiniteListOptions tune an InfiniteList.
type InfiniteListOptions struct {
	// Loading names the spinner row.
	Loading string
}

// InfiniteList asks for more near its end.
func InfiniteList(label string, count int, loading bool, item func(i int), more func(), o InfiniteListOptions) ui.Element {
	c := ui.Current()
	if label == "" || count < 0 || item == nil || more == nil {
		panic(fmt.Sprintf("navigation: InfiniteList %q needs a count, an item builder and more", label))
	}
	def(&o.Loading, "Loading")
	t := c.Theme()
	root := ui.ScrollView().Label(label)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
	st := ui.Local(root, "scroll", func() ui.ScrollState { return ui.ScrollState{} })
	asked := ui.Local(root, "asked", func() int { return -1 })
	laid := ui.Local(root, "laid", func() int { return -1 })
	root.TrackScroll(st)
	var body ui.Element
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		body = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(2)))
		body.Children(func() {
			for i := range count {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				ui.Column().Style(s.Width(s.Fill)).Transition(kit.Enter).Children(func() { item(i) })
			}
			if loading {
				c.Key("loading")
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(2)), s.Align(s.Center)).Transition(kit.Enter).Children(func() {
					feedback.Spinner(o.Loading, feedback.SpinnerOptions{})
					kit.Muted(o.Loading)
				})
			}
		})
	})
	// Paint follows the layout of the final build.
	body.DrawOver(func(*ui.Painter, ui.Rect) {
		if *laid != count {
			*laid = count
			// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)
			c.Invalidate()
		}
	})
	measured := body.LayoutBounds().H
	if measured > 0 && *laid == count && !loading && count != *asked && st.MaxY-st.Y < t.Space(30) {
		*asked = count
		kit.Log("InfiniteList", "more", "count", count)
		more()
		c.Invalidate()
	}
	kit.Settle(root, []float32{st.Y, st.MaxY, measured}, func() []float32 { return []float32{st.Y, st.MaxY, body.LayoutBounds().H} })
	return root
}
