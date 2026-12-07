package typography

import (
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Footnote is a superscript number with a popover note.
func Footnote(number int, note string, open *bool) ui.Element {
	c := ui.Current()
	if number <= 0 || open == nil {
		panic("typography: Footnote needs a number and open state")
	}
	t := c.Theme()
	root := ui.Row().Style(s.AlignSelf(s.Start))
	return root.Children(func() {
		anchor := ui.ButtonBase().Label("Footnote " + strconv.Itoa(number)).Style(s.TextColor(s.Palette.Accent))
		kit.Press(anchor).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			ui.Text(strconv.Itoa(number)).Style(s.FontSize(t.Rem(0.75))).Style(s.Translate(0, -4))
		})
		kit.Click(anchor, sound.Open, func() {
			*open = !*open
			root.SetChanged()
			kit.Log("Footnote", "toggled", "open", *open)
		})
		panel := ui.Popover(anchor, open, func() {
			// TODO(mygo 1.0): .MaxWidth(t.Rem(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(note).Style(s.MaxWidth(t.Rem(24)))
		})
		if panel.Dismissed() {
			root.SetChanged()
			kit.Log("Footnote", "closed")
		}
	})
}
