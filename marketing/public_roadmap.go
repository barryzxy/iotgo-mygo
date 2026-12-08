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
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		heading(o.Title, o.Text)
		ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(t.Space(3)), style.Align(style.Start)).Children(func() {
			for s := range 3 {
				var col []RoadItem
				for _, it := range items {
					if int(it.Stage) == s {
						col = append(col, it)
					}
				}
				lane := ui.Column().Style(style.Grow(1), style.Basis(t.Space(40)), style.MinWidth(0), style.Gap(t.Space(2)), style.Padding(t.Space(3)), style.Radius(t.Radius*1.5), style.Background(style.Palette.
					SurfaceHover.Alpha(0.6)))
				lane.Children(func() {
					ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(0, 0, t.Space(1), 0), style.TextColor(inks[s])).Children(func() {
						glyph(marks[s], 16)
						ui.Text(o.Stages[s]).Style(style.FontSize(t.Rem(0.84)), style.FontWeight(style.Bold), style.TextColor(style.Palette.Text), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
						kit.Chip(strconv.Itoa(len(col)), inks[s])
					})
					if len(col) == 0 {
						kit.Muted(o.Empty).Style(style.FontSize(t.Rem(0.78)), style.Width(style.Fill), style.TextAlign(style.Center), style.Padding(t.Space(4), 0), style.Wrap(true))
						return
					}
					cards := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)))
					cards.Children(func() {
						for i, it := range col {
							box := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1)), style.Padding(t.Space(3)), style.Radius(t.Radius), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Background(style.Palette.
								Background)).Key(strconv.Quote(it.Title))
							kit.Stagger(cards, box, i).Children(func() {
								ui.Text(it.Title).Style(style.FontSize(t.Rem(0.84)), style.FontWeight(style.Bold), style.Width(style.Fill))
								if it.Text != "" {
									kit.Muted(it.Text).Style(style.FontSize(t.Rem(0.76)), style.Width(style.Fill), style.Wrap(true))
								}
								if it.Votes > 0 {
									ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(t.Space(1)), style.Align(style.Center), style.TextColor(style.Palette.TextMuted)).Children(func() {
										glyph("thumbs-up", 12)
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
