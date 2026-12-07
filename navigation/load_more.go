package navigation

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LoadMoreOptions tune a LoadMore.
type LoadMoreOptions struct {
	// Step is shown per click; 10 when zero.
	Step int
	// More is the button's copy.
	More string
}

// LoadMore shows items and a button for more.
func LoadMore(label string, shown *int, total int, item func(i int), o LoadMoreOptions) ui.Element {
	c := ui.Current()
	if o.Step == 0 {
		o.Step = 10
	}
	if label == "" || shown == nil || item == nil || total < 0 || *shown < 0 || *shown > total || o.Step < 1 {
		panic(fmt.Sprintf("navigation: LoadMore %q needs 0 <= shown <= total, an item builder and Step >= 1", label))
	}
	def(&o.More, "Show more")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1))).Label(label)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	start := ui.Local(root, "start", func() int { return 0 })
	return root.Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i := range *shown {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(ui.Column().Style(s.Width(s.Fill)), s.Transform{Y: 6}, time.Duration(min(max(i-*start, 0), 10))*40*time.Millisecond).
				Children(func() { item(i) })
		}
		if *shown < total {
			c.Key("more")
			// TODO(mygo 1.0): this handler changes *start, *shown, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			button.Outline(o.More).Style(s.AlignSelf(s.Center)).Transition(kit.Enter).OnClick(func() {
				*start, *shown = *shown, min(total, *shown+o.Step)
				root.SetChanged()
				kit.Log("LoadMore", "more", "shown", *shown)
			})
		}
	})
}
