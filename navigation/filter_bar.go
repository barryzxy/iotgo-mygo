package navigation

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FilterBarOptions tune a FilterBar.
type FilterBarOptions struct {
	// Clear names the clear-all button.
	Clear string
}

// FilterBar is filter chips with a clear-all.
func FilterBar(label string, options []string, selected *[]string, o FilterBarOptions) ui.Element {
	c := ui.Current()
	if selected == nil {
		panic(fmt.Sprintf("navigation: FilterBar %q needs a selection", label))
	}
	def(&o.Clear, "Clear all")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center))
	return root.Children(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if choice.FilterChips(label, options, selected).Changed() {
			root.SetChanged()
			kit.Log("FilterBar", "filtered", "count", len(*selected))
		}
		if len(*selected) == 0 {
			return
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("clear")
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		ui.Box().Style(s.NoShrink(true)).Transition(kit.Enter).Children(func() {
			if button.Ghost(o.Clear).Clicked() {
				*selected = nil
				root.SetChanged()
				kit.Log("FilterBar", "cleared")
			}
		})
	})
}
