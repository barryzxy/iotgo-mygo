package overlay

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MenuItem is a label, Lucide icon, shortcut text, group heading and whether it
// can be taken at all. Disabled keeps the row visible: hiding
// rows the host cannot run would make the menu change shape
// under the cursor. Such a row reads as ink on paper and takes no click.
type MenuItem struct {
	Label, Icon, Keys, Group string
	Disabled                 bool
}

// Menu is a button opening a styled list of items.
func Menu(label string, list []MenuItem, chosen *int, open *bool) ui.Element {
	c := ui.Current()
	items("Menu", label, list, chosen)
	if open == nil {
		panic("overlay: Menu needs open")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.AlignSelf(s.Start))
	openSig := hostOpen(root, open)
	mark := hostInt(root, chosen)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		trigger := kit.Press(ui.ButtonBase().Label(label).Style(s.Gap(t.Space(1.5)), s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius))).Expanded(openSig)
		triggerHot := wireHover(trigger)
		trigger.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(openSig.Get() || triggerHot.Get())) }, ui.Snappy).Get)).Children(func() {
			ui.Text(label).Style(s.SingleLine(true))
			turn := ui.AnimateTo(func() float32 { return unit(openSig.Get()) }, ui.Snappy)
			ui.Icon(icon.Must("chevron-down")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx), s.Rotate(func() float32 { return 180 * turn.Get() }))
		})
		trigger.OnClick(func() {
			openSig.Set(!openSig.Get())
			root.SetChanged()
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		ui.PopoverBase(trigger, openSig, func(panel ui.Element) {
			panel.Style(s.Margin(t.Space(1), 0, 0, 0)).Style(s.Padding(t.Space(1))).Style(s.Radius(t.Radius)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Style(s.Origin(0.5, 0))
			kit.Arrive(panel, s.Transform{Scale: 0.95}, 0)
			entries(list, mark.Get, func(i int) {
				*chosen = i
				openSig.Set(false)
				sound.Play(sound.Select)
				kit.Log("Menu", "chose", "index", i)
			})
		})
		onClosed(openSig, func() { root.SetChanged() })
	})
	moved(openSig, "Menu", func() { sound.Play(sound.Open) }, nil)
	return root
}
