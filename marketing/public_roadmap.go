package marketing

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RoadStage places a roadmap item.
type RoadStage int

const (
	RoadPlanned RoadStage = iota
	RoadBuilding
	RoadShipped
)

// RoadItem is one roadmap card; zero Votes hides the count.
type RoadItem struct {
	Title, Text string
	Stage       RoadStage
	Votes       int
}

// PublicRoadmapOptions word the board; Vote is the singular.
type PublicRoadmapOptions struct {
	Title, Text, Empty, Vote, Votes string
	Stages                          [3]string
}

// PublicRoadmap shows planned, in progress and done.
func PublicRoadmap(items []RoadItem, o PublicRoadmapOptions) ui.Element {
	c := ui.Current()
	def(&o.Empty, "Nothing here yet")
	def(&o.Vote, "%d vote")
	def(&o.Votes, "%d votes")
	for i, d := range [3]string{"Planned", "In progress", "Done"} {
		def(&o.Stages[i], d)
	}
	titles := make([]string, len(items))
	for i, it := range items {
		if it.Stage < RoadPlanned || it.Stage > RoadShipped || it.Votes < 0 {
			panic(fmt.Sprintf("marketing: PublicRoadmap %q item %q needs a known stage and votes of 0 or more", o.Title, it.Title))
		}
		titles[i] = it.Title
	}
	unique("PublicRoadmap", titles)
	t := c.Theme()
	marks := [3]string{"circle-dashed", "loader-circle", "circle-check"}
	inks := [3]style.Color{style.Palette.TextMuted, style.Palette.Accent, style.Palette.Success}
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		heading(o.Title, o.Text)
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(t.Space(3)), style.Align(style.Start)).Children(func() {
			for s := range 3 {
				var col []RoadItem
				for _, it := range items {
					if int(it.Stage) == s {
						col = append(col, it)
					}
				}
				// TODO(mygo 1.0): .Basis(t.Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Basis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(style.Palette.SurfaceHover.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				lane := ui.Column().Style(style.Grow(1), style.Basis(t.Space(40)), style.MinWidth(0), style.Gap(t.Space(2)), style.Padding(t.Space(3)), style.Radius(t.Radius*1.5), style.Background(style.Palette.
					SurfaceHover.Alpha(0.6)))
				lane.Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(inks[s]) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(0, 0, t.Space(1), 0), style.TextColor(inks[s])).Children(func() {
						glyph(marks[s], 16)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.84)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(o.Stages[s]).Style(style.FontSize(t.Rem(0.84)), style.FontWeight(style.Bold), style.TextColor(style.Palette.Text), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
						kit.Chip(strconv.Itoa(len(col)), inks[s])
					})
					if len(col) == 0 {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(o.Empty).Style(style.FontSize(t.Rem(0.78)), style.Width(style.Fill), style.TextAlign(style.Center), style.Padding(t.Space(4), 0), style.Wrap(true))
						return
					}
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					cards := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)))
					cards.Children(func() {
						for i, it := range col {
							// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
							c.Key(strconv.Quote(it.Title))
							// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							box := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1)), style.Padding(t.Space(3)), style.Radius(t.Radius), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Background(style.Palette.
								Background))
							kit.Stagger(cards, box, i).Children(func() {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.84)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(it.Title).Style(style.FontSize(t.Rem(0.84)), style.FontWeight(style.Bold), style.Width(style.Fill))
								if it.Text != "" {
									// TODO(mygo 1.0): .FontSize(t.Rem(0.76)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
									kit.Muted(it.Text).Style(style.FontSize(t.Rem(0.76)), style.Width(style.Fill), style.Wrap(true))
								}
								if it.Votes > 0 {
									// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
									ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(t.Space(1)), style.Align(style.Center), style.TextColor(style.Palette.TextMuted)).Children(func() {
										glyph("thumbs-up", 12)
										// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
										kit.Muted(counted(it.Votes, o.Vote, o.Votes)).Style(style.FontSize(t.Rem(0.7)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
									})
								}
							})
						}
					})
				})
			}
		})
	})
	return root
}
