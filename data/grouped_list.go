package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Group is a titled group of items.
type Group struct {
	Title string
	Items []string
}

// GroupedListOptions tune a GroupedList.
type GroupedListOptions struct {
	// Height of the list; zero gives the default.
	Height float32
}

// GroupedList pins group titles; chosen is group, item.
func GroupedList(label string, groups []Group, chosen *[2]int, o GroupedListOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(groups) == 0 || chosen == nil {
		panic(fmt.Sprintf("data: GroupedList %q needs groups and a choice", label))
	}
	var flat [][2]int
	titles := map[string]bool{}
	for g, grp := range groups {
		if grp.Title == "" || titles[grp.Title] {
			panic(fmt.Sprintf("data: GroupedList %q groups need unique titles", label))
		}
		titles[grp.Title] = true
		flat = append(flat, [2]int{g, -1})
		for i, it := range grp.Items {
			if it == "" {
				panic(fmt.Sprintf("data: GroupedList %q items need text", label))
			}
			flat = append(flat, [2]int{g, i})
		}
	}
	sel := -1
	for r, at := range flat {
		if at == *chosen && at[1] >= 0 {
			sel = r
		}
	}
	if sel < 0 && *chosen != [2]int{-1, -1} {
		panic(fmt.Sprintf("data: GroupedList %q choice %v is not an item", label, *chosen))
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Height(height(o.Height)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Height(height(o.Height)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
	list := ui.Local(root, "list", func() ui.ListState { return ui.ListState{} })
	list.Selected, list.RoundRows = &sel, true
	list.Key = func(r int) any { return flat[r] }
	list.Header = func(r int) bool { return flat[r][1] < 0 }
	root.Children(func() {
		l := ui.List(list, len(flat), func(r int) {
			at := flat[r]
			if at[1] < 0 {
				// TODO(mygo 1.0): .Padding(theme.InsetBar.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Padding(theme.InsetBar.Pad()), s.Background(s.Palette.Surface)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(groups[at[0]].Title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.75)))
				})
				return
			}
			// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Padding(theme.InsetRow.Pad())).Children(func() {
				ui.Text(groups[at[0]].Items[at[1]]).Style(s.SingleLine(true))
			})
		}).Label(label).Style(s.Grow(1))
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		l.OnChange(func() {
			if sel >= 0 && flat[sel][1] >= 0 {
				*chosen = flat[sel]
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("GroupedList", "chose", "group", flat[sel][0], "index", flat[sel][1])
			}
		})
	})
	return root
}
