package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// AccordionListOptions tune an AccordionList.
type AccordionListOptions struct {
	// AllowCollapse lets a click close the open row. nil defaults to true;
	// set it to false to always keep exactly one row expanded.
	AllowCollapse *bool
}

// AccordionList opens one row's detail at a time.
func AccordionList(c *ui.Context, label string, titles []string, open *int, detail func(i int), o AccordionListOptions) ui.Element {
	if label == "" || len(titles) == 0 || open == nil || detail == nil || *open < -1 || *open >= len(titles) {
		panic(fmt.Sprintf("data: AccordionList %q needs titles, an open row or -1, and a detail", label))
	}
	allowCollapse := o.AllowCollapse == nil || *o.AllowCollapse
	unique("AccordionList", label, titles)
	t := c.Theme()
	root := frame(c, label).Dividers(1, t.Border)
	shown := *open
	return root.Children(func() {
		for i, title := range titles {
			c.Key(title)
			on := i == shown
			ui.Column(c).FillWidth().Children(func() {
				b := kit.Press(ui.ButtonBase(c).Label(title).FillWidth().Gap(t.Space(2)).AlignItems(ui.Center).
					Padding(t.Space(2.5), t.Space(3))).Expanded(on)
				b.Background(b.AnimateColor("bg", t.SurfaceHover.Alpha(unit(b.Hovered())), ui.Snappy)).Children(func() {
					ui.Text(c, title).Bold().Grow(1)
					chevron(c, on)
				})
				if b.Clicked() {
					next := i
					if on && allowCollapse {
						next = -1
					}
					if next != *open {
						*open = next
						root.SetChanged()
						sound.Play(sound.Toggle)
						kit.Log("AccordionList", "toggled", "index", i, "open", next >= 0)
					}
				}
				kids(c, on, func() {
					ui.Column(c).FillWidth().Gap(t.Space(1)).Padding(0, t.Space(3), t.Space(3), t.Space(3)).Children(func() { detail(i) })
				})
			})
		}
	})
}
