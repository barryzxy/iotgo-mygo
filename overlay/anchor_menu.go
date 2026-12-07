package overlay

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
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
func AnchorMenu(trigger ui.Element, label string, list []MenuItem, chosen *int, open *bool) ui.Element {
	c := ui.Current()
	items("AnchorMenu", label, list, chosen)
	if open == nil {
		panic("overlay: AnchorMenu needs open")
	}
	t := c.Theme()
	root := ui.Box().Style(s.AlignSelf(s.Start))
	shown := *chosen
	root.Children(func() {
		trigger = trigger.Expanded(*open)
		trigger.OnClick(func() {
			*open = !*open
			root.SetChanged()
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if ui.PopoverBase(trigger, open, func(panel ui.Element) {
			panel.Style(s.Margin(t.Space(1), 0, 0, 0)).Style(s.Padding(t.Space(1))).Style(s.Radius(t.Radius)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Style(s.Origin(0.5, 0))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(panel, s.Transform{Scale: 0.95}, 0)
			entries(list, shown, func(i int) {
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
