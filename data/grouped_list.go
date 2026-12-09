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
	if *chosen != [2]int{-1, -1} {
		found := false
		for _, at := range flat {
			if at == *chosen && at[1] >= 0 {
				found = true
			}
		}
		if !found {
			panic(fmt.Sprintf("data: GroupedList %q choice %v is not an item", label, *chosen))
		}
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Height(height(o.Height)))
	// The choice is the list's own signal, mirrored into the app's pair. A
	// group title is a header: the keys pass it, and a click does not choose
	// it.
	sel := host(chosen)
	// 同 GridView：sel 带着宿主的当前条目装配，比零值会把「本来就选着」当成刚选了一次。
	kit.WhenMoved(sel.Get, func(v, _ [2]int) {
		if v[1] >= 0 {
			sound.Play(sound.Select)
			kit.Log("GroupedList", "chose", "group", v[0], "index", v[1])
		}
	})
	root.Children(func() {
		ui.List(flat, func(at [2]int) [2]int { return at }, func(at [2]int, _ ui.ListRow) {
			if at[1] < 0 {
				ui.Row().Style(s.Width(s.Fill), s.Padding(theme.InsetBar.Pad()), s.Background(s.Palette.Surface)).Children(func() {
					kit.Muted(groups[at[0]].Title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.75)))
				})
				return
			}
			ui.Row().Style(s.Width(s.Fill), s.Padding(theme.InsetRow.Pad())).Children(func() {
				ui.Text(groups[at[0]].Items[at[1]]).Style(s.SingleLine(true))
			})
		}).Label(label).Style(s.Grow(1)).Select(sel).Header(func(at [2]int) bool { return at[1] < 0 })
	})
	return root
}
