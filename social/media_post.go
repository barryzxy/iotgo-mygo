package social

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MediaPost shows an image grid of up to four.
func MediaPost(images []ui.ImageSource) ui.Element {
	c := ui.Current()
	if len(images) == 0 || len(images) > 4 {
		panic(fmt.Sprintf("social: MediaPost needs one to four images, got %d", len(images)))
	}
	for i, image := range images {
		if image == nil {
			panic(fmt.Sprintf("social: MediaPost image %d is nil", i))
		}
	}
	t := c.Theme()
	gap := t.Space(1)
	// TODO(mygo 1.0): .Gap(gap) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.AspectRatio(16.0/10), s.Gap(gap), s.Align(s.Stretch), s.Radius(t.Radius), s.Overflow(s.Clip)).Role(ui.RoleGroup)
	cell := func(i int) {
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(i)
		box := ui.Box().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.MinHeight(0), s.Background(s.Palette.SurfaceHover), s.Overflow(s.Clip))
		kit.Stagger(root, box, i).Children(func() { ui.Image(images[i]).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)) })
	}
	// group lays cells from..to in a row or a column.
	group := func(e ui.Element, from, to int) {
		e.Grow(1).Basis(0).MinWidth(0).MinHeight(0).Gap(gap).AlignItems(s.Stretch).Children(func() {
			for i := from; i < to; i++ {
				cell(i)
			}
		})
	}
	root.Children(func() {
		switch len(images) {
		case 1:
			cell(0)
		case 2:
			cell(0)
			cell(1)
		case 3:
			cell(0)
			c.Key("side")
			group(ui.Column(), 1, 3)
		case 4:
			c.Key("grid")
			// TODO(mygo 1.0): .Gap(gap) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(gap), s.Align(s.Stretch)).Children(func() {
				c.Key("top")
				group(ui.Row(), 0, 2)
				c.Key("bottom")
				group(ui.Row(), 2, 4)
			})
		}
	})
	return root
}
