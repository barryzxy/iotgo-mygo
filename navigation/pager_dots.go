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
	t := ui.Untrack(c.Theme)
	sel := ptrInt(page)
	parts := ui.TabsBase(sel)
	root := parts.List.Label(label).Style(s.AlignSelf(s.Start), s.Gap(t.Space(1)), s.Align(s.Center))
	root.Children(func() {
		for i := range n {
			tab := parts.Tab().Label(fmt.Sprintf(o.Page, i+1)).Style(s.Padding(t.Space(1))).Key(i)
			tab.Children(func() { pip(ui.Box(), func() bool { return i == sel.Get() }) })
		}
	})
	kit.Change(root, sound.Tick, func() {
		kit.Log("PagerDots", "picked", "index", *page)
	})
	return root
}
