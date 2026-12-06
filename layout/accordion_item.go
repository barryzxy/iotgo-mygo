package layout

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// AccordionItem is a section of an Accordion: a header that folds
// content built by fn. Changed reports a click on the header.
func AccordionItem(c *ui.Context, title string, open *bool, fn func()) ui.Element {
	if title == "" || open == nil {
		panic("layout: AccordionItem needs a title and open")
	}
	t := c.Theme()
	root := ui.Column(c).FillWidth()
	return root.Children(func() {
		head := ui.ButtonBase(c).FillWidth().Justify(ui.Start).Gap(t.Space(2)).
			Padding(theme.InsetRow.Pad(c)).Expanded(*open)
		bg := t.Background
		if head.Hovered() {
			bg = t.SurfaceHover
		}
		head.Background(head.AnimateColor("bg", bg, ui.Snappy)).Children(func() {
			chevron := ui.Icon(c, icon.Must("chevron-down")).Size(theme.IconSizePx, theme.IconSizePx)
			chevron.Rotate(chevron.AnimateTo("turn", -90*unit(!*open), ui.Snappy))
			ui.Text(c, title).Bold()
		})
		if kit.Clicked(head, sound.Toggle) {
			*open = !*open
			root.SetChanged()
			kit.Log("AccordionItem", "toggled", "open", *open)
		}
		Collapse(c, *open, func() {
			ui.Column(c).Padding(theme.InsetCard.Pad(c)).Gap(t.Space(2)).Children(fn)
		})
		ui.Divider(c)
	})
}
