package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AlertDialogOptions tune an AlertDialog.
type AlertDialogOptions struct {
	// Buttons lists the actions, left to right; "OK" when empty.
	Buttons []string
	// Destructive marks the last button in the danger color.
	Destructive bool
	// OnChosen receives the index tapped, 0-based.
	OnChosen func(index int)
}

// AlertDialog shows a title and message over action buttons, like
// AppKit's alert. Chosen taps play a cue and report through OnChosen.
func AlertDialog(title, message string, open *bool, o AlertDialogOptions) ui.Element {
	c := ui.Current()
	if title == "" || open == nil {
		panic(fmt.Sprintf("overlay: AlertDialog %q needs open", title))
	}
	if len(o.Buttons) == 0 {
		o.Buttons = []string{"OK"}
	}
	t := c.Theme()
	root := ui.Box()
	// TODO(mygo 1.0): Dismissed() is gone: overlays close by their open signal
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if dialog(open, t.Space(100), title, nil, func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(1.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1)))
		kit.Muted(message)
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Justify(s.End)).Children(func() {
			for i, label := range o.Buttons {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				var b ui.Element
				switch {
				case i < len(o.Buttons)-1:
					b = button.Ghost(label)
				case o.Destructive:
					b = button.Destructive(label)
				default:
					b = button.Solid(label)
				}
				b.OnClick(func() {
					*open = false
					root.SetChanged()
					kit.Log("AlertDialog", "chose", "index", i)
					if o.OnChosen != nil {
						o.OnChosen(i)
					}
				})
			}
		})
	}).Dismissed() {
		root.SetChanged()
		kit.Log("AlertDialog", "dismissed")
	}
	if opened, _ := moved(root, *open, "AlertDialog"); opened {
		sound.Play(sound.Open)
	}
	return root
}
