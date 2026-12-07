package project

import (
	"fmt"
	"math"
	"slices"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BacklogOptions word the list; Total takes issues and points.
type BacklogOptions struct{ Title, Total string }

// Backlog orders issues by drag; cue Drop.
func Backlog(issues *[]Issue, o BacklogOptions) ui.Element {
	c := ui.Current()
	if issues == nil || len(*issues) == 0 {
		panic("project: Backlog needs issues")
	}
	def(&o.Title, "Backlog")
	keys := make([]string, len(*issues))
	points := 0
	for i, issue := range *issues {
		validIssue("Backlog", issue)
		keys[i] = issue.Key
		if issue.Points > math.MaxInt-points {
			panic(fmt.Sprintf("project: Backlog %q points overflow", o.Title))
		}
		points += issue.Points
	}
	unique("Backlog", keys)
	def(&o.Total, "%d issues · %d pts")
	t := c.Theme()
	root := card()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	gridID := ui.Local(root, "gridID", func() *int { return new(int) })
	moveKey, moveTo := "", -1
	root.Children(func() {
		kit.CardHead("list-ordered", o.Title, func() {
			kit.Chip(fmt.Sprintf(o.Total, len(*issues), points), s.Palette.TextMuted)
		})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1)))
		list.Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, issue := range *issues {
				kind, kindInk := issueLook(t, issue.Type)
				level, levelInk := priorityLook(t, issue.Priority)
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(issue.Key)
				// TODO(mygo 1.0): .MinHeight(t.Space(9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.MinHeight(t.Space(9)), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius), s.Cursor(s.CursorGrab), ui.Animate(&ui.Transition{Animation: ui.Snappy, Position: true})).Focusable().Label(issue.Title).Drag(backlogDrag{grid: *gridID, key: issue.Key})

				// TODO(mygo 1.0): ui.DragOver is gone: use el.OnDragOver(func(v T, over bool) { … })
				d, over := ui.DragOver[backlogDrag](row)
				over = over && d.key != issue.Key
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				row.Background(row.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(0.7*unit(row.Hovered())).Mix(s.Palette.Accent.Alpha(0.12), unit(over)), ui.Snappy))
				kit.Stagger(list, row, i).Children(func() {
					glyph("grip-vertical", 14).Style(s.TextColor(s.Palette.TextMuted))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Width(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(fmt.Sprint(i+1)).Style(s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.TextMuted), s.Width(t.Space(4)), s.NoShrink(true))
					// TODO(mygo 1.0): .TextColor(kindInk) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					glyph(kind, 14).Style(s.TextColor(kindInk))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(issue.Key).Style(s.Font("monospace"), s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(issue.Title).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					// TODO(mygo 1.0): .TextColor(levelInk) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					glyph(level, 14).Style(s.TextColor(levelInk))
					if issue.Points > 0 {
						kit.Chip(fmt.Sprint(issue.Points), s.Palette.TextMuted)
					}
					if issue.Assignee != "" {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						display.Avatar(issue.Assignee, nil).Size(t.Space(6), t.Space(6)).Style(s.FontSize(t.Rem(0.6))).Tooltip(issue.Assignee)
					}
				})
				// TODO(mygo 1.0): ui.Drop is gone: use el.OnDrop(func(v T, at ui.Point) { … })
				if d, ok := ui.Drop[backlogDrag](row); ok && d.grid == *gridID {
					moveKey, moveTo = d.key, i
				}
			}
		})
	})
	if moveKey != "" {
		from := slices.IndexFunc(*issues, func(i Issue) bool { return i.Key == moveKey })
		if from >= 0 && from != moveTo {
			issue := (*issues)[from]
			*issues = slices.Insert(slices.Delete(*issues, from, from+1), moveTo, issue)
			root.SetChanged()
			sound.Play(sound.Drop)
			kit.Log("Backlog", "moved", "from", from, "to", moveTo)
		}
	}
	return root
}

type backlogDrag struct {
	grid *int
	key  string
}
