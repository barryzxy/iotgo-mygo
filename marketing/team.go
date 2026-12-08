package marketing

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Member is one person; nil Photo shows initials.
type Member struct {
	Name, Role string
	Photo      *ui.Bitmap
}

// TeamOptions word the grid; zero Columns is three.
type TeamOptions struct {
	Title, Text string
	Columns     int
}

// Team lays people out in a grid of lifting cards.
func Team(members []Member, o TeamOptions) ui.Element {
	c := ui.Current()
	if o.Columns == 0 {
		o.Columns = 3
	}
	if len(members) == 0 || o.Columns < 1 || o.Columns > 4 {
		panic(fmt.Sprintf("marketing: Team %q needs members and 1 to 4 columns", o.Title))
	}
	names := make([]string, len(members))
	for i, m := range members {
		names[i] = m.Name
	}
	unique("Team", names)
	t := c.Theme()
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		heading(o.Title, o.Text)
		grid := ui.Box().Style(s.Columns(s.Repeat(o.Columns, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(3)))
		grid.Children(func() {
			for i, m := range members {
				cell := ui.Column().Style(s.MinWidth(0)).Key(strconv.Quote(m.Name))
				kit.Stagger(grid, cell, i).Children(func() {
					face := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(4), t.Space(2)), s.Radius(t.Radius*1.5))
					faceHot := kit.Hover(
						face)

					face.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color {
						return t.Border.Mix(t.Accent, 0.5*unit(faceHot.Get()))
					}, ui.Snappy).Get))
					kit.Lift(face).Children(func() {
						avatar(m.Name, m.Photo, 16)
						ui.Text(m.Name).Style(s.FontSize(t.Rem(0.84)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center))
						if m.Role != "" {
							kit.Muted(m.Role).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.Wrap(true))
						}
					})
				})
			}
		})
	})
	return root
}
