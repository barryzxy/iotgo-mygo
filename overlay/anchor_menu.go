package overlay

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// AnchorMenu opens a menu list under a trigger the caller built.
//
// Usage:
//
//	trigger := button.Button(c, "Device", button.ButtonOptions{Variant: button.ButtonQuiet})
//	menu := []overlay.MenuItem{{Label: "Export", Icon: "download"}, {Label: "Wipe", Icon: "trash", Disabled: true}}
//	overlay.AnchorMenu(c, trigger, "Device", menu, &a.picked, &a.open)
//
// The host owns both pointers and starts picked at -1, the "nothing chosen yet"
// value: a number outside [-1, len(menu)] is refused, and every label has to be
// readable on its own because an icon-only item cannot be announced.
func AnchorMenu(c *ui.Context, trigger ui.Element, label string, list []MenuItem, chosen *int, open *bool) ui.Element {
	items("AnchorMenu", label, list, chosen)
	if open == nil {
		panic("overlay: AnchorMenu needs open")
	}
	t := c.Theme()
	root := ui.Box(c).AlignSelf(ui.Start)
	shown := *chosen
	root.Children(func() {
		trigger = trigger.Expanded(*open)
		if trigger.Clicked() {
			*open = !*open
			root.SetChanged()
		}
		if ui.PopoverBase(c, trigger, open, func(panel ui.Element) {
			panel.Margin(t.Space(1), 0, 0, 0).Padding(t.Space(1)).Radius(t.Radius).Background(t.Background).
				Border(1, t.Border).Shadow(0, 8, 24, 0, kit.Shade(0.16)).TransformOrigin(0.5, 0)
			kit.Arrive(panel, ui.Pose{Scale: 0.95, Fade: 1}, 0)
			entries(c, list, shown, func(i int) {
				*chosen, *open = i, false
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("AnchorMenu", "chose", "index", i)
			})
		}).Dismissed() {
			root.SetChanged()
		}
	})
	if opened, _ := moved(root, *open, "AnchorMenu"); opened {
		sound.Play(sound.Open)
	}
	return root
}
