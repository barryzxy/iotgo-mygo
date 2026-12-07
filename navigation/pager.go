package navigation

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PagerOptions tune a Pager.
type PagerOptions struct {
	// Prev, Next name arrows; Format writes the page.
	Prev, Next, Format string
}

// Pager steps pages around "Page x of y".
func Pager(label string, page *int, pages int, o PagerOptions) ui.Element {
	c := ui.Current()
	if label == "" || page == nil || pages < 1 || *page < 1 || *page > pages {
		panic(fmt.Sprintf("navigation: Pager %q needs a page from 1 to %d", label, pages))
	}
	def(&o.Prev, "Previous")
	def(&o.Next, "Next")
	def(&o.Format, "Page %d of %d")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Gap(t.Space(2))).FocusGroup(ui.Horizontal).Label(label)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	down := ui.Local(root, "down", func() bool { return false })
	shown := *page
	to := func(p int) {
		*down, *page = p < shown, p
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("Pager", "paged", "page", p)
	}
	return root.Children(func() {
		pageButton(o.Prev, "chevron-left", false, shown == 1).OnClick(func() {
			to(shown - 1)
		})
		kit.Numeric(fmt.Sprintf(o.Format, shown, pages)).ContentTransition(ui.ContentTransition{Numeric: true, Down: *down})
		pageButton(o.Next, "chevron-right", false, shown == pages).OnClick(func() {
			to(shown + 1)
		})
	})
}
