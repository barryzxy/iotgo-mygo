package data

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Post is a feed card; ID tells cards apart.
type Post struct{ ID, Title, Text string }

// Feed shows cards newest first; new ones slide in.
func Feed(label string, posts *[]Post) ui.Element {
	c := ui.Current()
	if label == "" || posts == nil {
		panic("data: Feed needs a label and posts")
	}
	var ids []string
	for _, p := range *posts {
		if p.Title == "" {
			panic(fmt.Sprintf("data: Feed %q posts need titles", label))
		}
		ids = append(ids, p.ID)
	}
	if len(ids) > 0 {
		unique("Feed", label, ids)
	}
	t := ui.Untrack(c.Theme)
	// The cards are the app's, carried across as it prepends: the
	// feed watches the slice it was given, and says so when an ID
	// it had not seen arrives.
	rows := track(posts)
	seen := map[string]bool{}
	for _, p := range *posts {
		seen[p.ID] = true
	}
	ui.WatchFunc(rows.Get, func(v, _ []Post) {
		fresh := 0
		for _, p := range v {
			if !seen[p.ID] {
				fresh++
			}
		}
		seen = map[string]bool{}
		for _, p := range v {
			seen[p.ID] = true
		}
		if fresh > 0 {
			sound.Play(sound.Notify)
			kit.Log("Feed", "arrived", "count", fresh)
		}
	}, slices.Equal)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleList).Label(label)
	return root.Children(func() {
		ui.For(rows, func(p Post) string { return p.ID }, func(p Post) {
			// A card slides in from above and folds out, with the cards under
			// it moving rather than jumping: the key is the ID, so a post that
			// arrives enters alone.
			kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(theme.InsetCard.Pad())).Style(unfold(t.Space(4))).Role(ui.RoleGroup).Label(p.Title).Children(func() {
				ui.Text(p.Title).Style(s.FontWeight(s.Bold))
				if p.Text != "" {
					kit.Muted(p.Text)
				}
			})
		})
	})
}
