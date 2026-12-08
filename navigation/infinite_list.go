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
	t := ui.Untrack(c.Theme)
	root := ui.ScrollView().Label(label)
	st := ui.NewScrollState()
	// asked names the count for which more() has already fired, so a scroll near
	// the end only asks once; the scroll state is a signal the effect below reads.
	asked := ui.NewSignal[int](-1)
	root.TrackScroll(st)
	var body ui.Element
	root.Children(func() {
		body = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(2)))
		body.Children(func() {
			for i := range count {
				ui.Column().Style(s.Width(s.Fill)).Style(kit.Enter).Children(func() { item(i) }).Key(i)
			}
			if loading {
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(2)), s.Align(s.Center)).Style(kit.Enter).Children(func() {
					feedback.Spinner(o.Loading, feedback.SpinnerOptions{})
					kit.Muted(o.Loading)
				}).Key("loading")
			}
		})
	})
	// once asks for the next page, one call per count: both the scroll effect
	// below and the fits check follow it, so a count is asked for once
	// whatever says so.
	once := func(why string) {
		if loading || count == asked.Peek() {
			return
		}
		asked.Set(count)
		kit.Log("InfiniteList", "more", "count", count, "why", why)
		more()
	}
	// Ask for more once the scroll nears the end: reading st.Y()/MaxY() tracks the
	// scroll signal, so the effect re-runs as the view lays out and scrolls. 1.0
	// lays out what a rebuild adds, so nothing waits on the old repaint loop.
	ui.Effect(func() {
		at, max := st.Y(), st.MaxY()
		if max > 0 && max-at < t.Space(30) {
			once("end")
		}
	})
	// Rows that fit the window never scroll, so the effect hears nothing of them:
	// ask a frame after the column is laid out, and stop asking then.
	ui.OnFrame(func(ui.Frame) bool {
		if body.LayoutBounds().H == 0 {
			return true
		}
		if st.MaxY() == 0 {
			once("fits")
		}
		return false
	})
	return root
}
