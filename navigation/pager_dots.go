package navigation

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PagerDotsOptions tune PagerDots.
type PagerDotsOptions struct {
	// Page names a dot; %d is its number.
	Page string
}

// PagerDots are dots for pages; the active one widens.
func PagerDots(label string, page *int, n int, o PagerDotsOptions) ui.Element {
	c := ui.Current()
	if label == "" || n < 2 || page == nil || !valid(*page, n) {
		panic(fmt.Sprintf("navigation: PagerDots %q needs two pages and a current one", label))
	}
	def(&o.Page, "Page %d")
	t := c.Theme()
	shown := *page
	parts := ui.TabsBase(page)
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := parts.List.Label(label).Style(s.AlignSelf(s.Start), s.Gap(t.Space(1)), s.Align(s.Center))
	root.Children(func() {
		for i := range n {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): .Tab() takes no index in 1.0: the first call makes tab 0, the next tab 1, so call it in their order (it was i)
			// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
			tab := parts.Tab().Label(fmt.Sprintf(o.Page, i+1)).Padding(t.Space(1))
			tab.Children(func() { pip(ui.Box(), i == shown) })
		}
	})
	if kit.Changed(root, sound.Tick) {
		kit.Log("PagerDots", "picked", "index", *page)
	}
	return root
}
