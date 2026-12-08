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
	// Ask for more once the scroll nears the end: reading st.Y()/MaxY() tracks the
	// scroll signal, so the effect re-runs as the view lays out and scrolls, and
	// asked keeps it to a single call per count.
	ui.Effect(func() {
		at, max := st.Y(), st.MaxY()
		if !loading && max > 0 && count != asked.Peek() && max-at < t.Space(30) {
			asked.Set(count)
			kit.Log("InfiniteList", "more", "count", count)
			more()
		}
	})
	kit.Settle(root, []float32{st.Y(), st.MaxY(), body.LayoutBounds().H}, func() []float32 { return []float32{st.Y(), st.MaxY(), body.LayoutBounds().H} })
	return root
}
