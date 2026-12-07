package navigation

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/motion"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PageIndicatorOptions tune a PageIndicator.
type PageIndicatorOptions struct {
	// Back and Forth name the arrows.
	Back, Forth string
}

// PageIndicator shows "3 / 10" between arrows; digits roll.
func PageIndicator(label string, page *int, n int, o PageIndicatorOptions) ui.Element {
	c := ui.Current()
	if label == "" || n < 1 || page == nil || !valid(*page, n) {
		panic(fmt.Sprintf("navigation: PageIndicator %q needs pages and a current one", label))
	}
	def(&o.Back, "Previous page")
	def(&o.Forth, "Next page")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2)), s.Align(s.Center)).FocusGroup(ui.Horizontal).Label(label)
	shown, back, forth := *page, "chevron-left", "chevron-right"
	if c.Direction() == ui.RightToLeft {
		back, forth = forth, back
	}
	return root.Children(func() {
		if arrowButton(o.Back, back, shown == 0, sound.Tick) {
			*page = shown - 1
			root.SetChanged()
			kit.Log("PageIndicator", "moved", "page", *page)
		}
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			motion.RollingDigits(int64(shown + 1)).Style(s.FontSize(t.Rem(1)))
			kit.Muted("/ " + strconv.Itoa(n))
		})
		if arrowButton(o.Forth, forth, shown == n-1, sound.Tick) {
			*page = shown + 1
			root.SetChanged()
			kit.Log("PageIndicator", "moved", "page", *page)
		}
	})
}
