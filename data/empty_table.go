package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EmptyTableOptions tune an EmptyTable.
type EmptyTableOptions struct {
	// Icon is a Lucide name; "inbox" when empty.
	Icon string
}

// EmptyTable is a table head over a message and action.
func EmptyTable(label string, cols []Column, text, action string, o EmptyTableOptions) (root, act ui.Element) {
	c := ui.Current()
	columns("EmptyTable", label, cols)
	if text == "" || action == "" {
		panic(fmt.Sprintf("data: EmptyTable %q needs text and an action", label))
	}
	def(&o.Icon, "inbox")
	icon.Must(o.Icon)
	t := c.Theme()
	root = frame(label)
	root.Children(func() {
		head(root, "EmptyTable", cols, nil, nil)
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetSection.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		box := ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(t.Space(3)), s.Padding(theme.InsetSection.Pad()))
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(box, s.Transform{Y: t.Space(2)}, 0).Children(func() {
			ui.Icon(icon.Must(o.Icon)).Style(s.Width(t.Space(6)), s.Height(t.Space(6))).Style(s.TextColor(s.Palette.TextMuted))
			kit.Muted(text)
			act = button.Solid(action).Style(s.AlignSelf(s.Center))
		})
	})
	act.OnClick(func() {
		kit.Log("EmptyTable", "action")
	})
	return root, act
}
