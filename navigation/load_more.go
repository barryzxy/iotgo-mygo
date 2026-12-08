package navigation

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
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
	sel := ptrInt(shown)
	start := ui.NewSignal(0)
	return root.Children(func() {
		// How many items show depends on the shown signal, so the list and the
		// "more" button are redrawn when it moves; start marks the first item of
		// the newest batch so their arrival staggers from there.
		ui.Dynamic(func() {
			for i := range sel.Get() {
				kit.Arrive(ui.Column().Style(s.Width(s.Fill)), s.Transform{Y: 6}, time.Duration(min(max(i-start.Get(), 0), 10))*40*time.Millisecond).
					Children(func() { item(i) }).Key(i)
			}
			if sel.Get() < total {
				kit.Click(button.Outline(o.More).Style(s.AlignSelf(s.Center)).Style(kit.Enter), sound.Tap, func() {
					start.Set(sel.Peek())
					sel.Set(min(total, sel.Peek()+o.Step))
					kit.Log("LoadMore", "more", "shown", sel.Peek())
				}).Key("more")
			}
		})
	})
}
