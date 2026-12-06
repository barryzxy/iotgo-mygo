package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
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
func AlertDialog(c *ui.Context, title, message string, open *bool, o AlertDialogOptions) ui.Element {
	if title == "" || open == nil {
		panic(fmt.Sprintf("overlay: AlertDialog %q needs open", title))
	}
	if len(o.Buttons) == 0 {
		o.Buttons = []string{"OK"}
	}
	t := c.Theme()
	root := ui.Box(c)
	if dialog(c, open, t.Space(100), title, nil, func() {
		ui.Text(c, title).Bold().FontSize(t.Rem(1.1))
		kit.Muted(c, message)
		ui.Row(c).FillWidth().Gap(t.Space(2)).Justify(ui.End).Children(func() {
			for i, label := range o.Buttons {
				c.Key(i)
				var b ui.Element
				switch {
				case i < len(o.Buttons)-1:
					b = button.Ghost(c, label)
				case o.Destructive:
					b = button.Destructive(c, label)
				default:
					b = button.Solid(c, label)
				}
				if b.Clicked() {
					*open = false
					root.SetChanged()
					kit.Log("AlertDialog", "chose", "index", i)
					if o.OnChosen != nil {
						o.OnChosen(i)
					}
				}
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
