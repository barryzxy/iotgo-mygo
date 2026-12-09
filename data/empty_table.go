package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EmptyTableOptions 用于配置 EmptyTable。
type EmptyTableOptions struct {
	// Icon is a Lucide name; "inbox" when empty.
	Icon string
	// Act is what the action asks for, once the button is pressed.
	// The button keeps its own press — the cue and the note — so a
	// host that only needs the sentence to go away still hears the tap.
	Act func()
}

// EmptyTable is a table head over a message and action.
func EmptyTable(label string, cols []Column, text, action string, o EmptyTableOptions) ui.Element {
	c := ui.Current()
	columns("EmptyTable", label, cols)
	if text == "" || action == "" {
		panic(fmt.Sprintf("data: EmptyTable %q needs text and an action", label))
	}
	def(&o.Icon, "inbox")
	icon.Must(o.Icon)
	t := ui.Untrack(c.Theme)
	root := frame(label)
	root.Children(func() {
		head(root, "EmptyTable", cols, nil, nil, nil)
		box := ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(t.Space(3)), s.Padding(theme.InsetSection.Pad()))
		kit.Arrive(box, s.Transform{Y: t.Space(2)}, 0).Children(func() {
			ui.Icon(icon.Must(o.Icon)).Style(s.Width(t.Space(6)), s.Height(t.Space(6))).Style(s.TextColor(s.Palette.TextMuted))
			kit.Muted(text)
			act := button.Solid(action).Style(s.AlignSelf(s.Center))
			// 1.0 builds the view once, so the handler lives on the button the
			// component makes instead of on one handed back: the tap plays even
			// when the host has nothing to do but forget the table.
			act.OnClick(func() {
				sound.Play(sound.Tap)
				kit.Log("EmptyTable", "action")
				if o.Act != nil {
					o.Act()
				}
			})
		})
	})
	return root
}
