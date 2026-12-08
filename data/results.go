package data

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Result is a search result's title and snippet.
type Result struct{ Title, Snippet string }

// ResultsOptions tune Results.
type ResultsOptions struct {
	// Empty shows when there are no results.
	Empty string
}

// Results lists results with query words marked.
func Results(label, query string, results []Result, chosen *int, o ResultsOptions) ui.Element {
	c := ui.Current()
	if label == "" || chosen == nil || *chosen < -1 || *chosen >= len(results) {
		panic(fmt.Sprintf("data: Results %q needs a choice or -1", label))
	}
	for _, r := range results {
		if r.Title == "" {
			panic(fmt.Sprintf("data: Results %q results need titles", label))
		}
	}
	def(&o.Empty, "No results")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1))).Role(ui.RoleList).Label(label)
	// The lit row is read as the row paints: a pick made here and a
	// pick the app made from the outside both reach the same lit
	// background.
	sel := host(chosen)
	root.Children(func() {
		if len(results) == 0 {
			kit.Muted(o.Empty).Style(s.Padding(theme.InsetRow.Pad())).Style(kit.Enter).Key("empty")
			return
		}
		for i, r := range results {
			b := ui.ButtonBase().Label(r.Title).Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius)).Key(struct {
				q string
				i int
			}{query, i})
			bHot := kit.
				Hover(b)

			b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				if sel.Get() == i {
					return s.Palette.Accent.Alpha(0.1)
				}
				return s.Palette.SurfaceHover.Alpha(unit(bHot.Get()))
			}, ui.Snappy).Get))
			kit.Arrive(b, s.Transform{Y: t.Space(2)}, time.Duration(i)*40*time.Millisecond).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Children(func() {
					ui.Spans(marked(t, r.Title, query)).Style(s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent))
					if r.Snippet != "" {
						ui.Spans(marked(t, r.Snippet, query)).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(t.Rem(0.9)))
					}
				})
			})
			b.OnClick(func() {
				sel.Set(i)
				root.SetChanged()
				sound.Play(sound.Tap)
				kit.Log("Results", "chose", "index", i)
			})
		}
	})
	return root
}
