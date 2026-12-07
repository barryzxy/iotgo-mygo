package overlay

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ConfirmPopoverOptions tune a ConfirmPopover.
type ConfirmPopoverOptions struct {
	Question, Yes, No string
}

// ConfirmPopover asks to confirm; yes reports Yes.
func ConfirmPopover(anchor ui.Element, open *bool, o ConfirmPopoverOptions) (root, yes ui.Element) {
	c := ui.Current()
	if open == nil {
		panic("overlay: ConfirmPopover needs open")
	}
	def(&o.Question, "Are you sure?")
	def(&o.Yes, "Yes")
	def(&o.No, "No")
	t := c.Theme()
	root = ui.Box()
	answer := func(said string) {
		*open = false
		root.SetChanged()
		sound.Play(sound.Tap)
		kit.Log("ConfirmPopover", said)
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if ui.PopoverBase(anchor, open, func(panel ui.Element) {
		panel.Style(s.Margin(t.Space(1.5), 0, 0, 0)).Style(s.Padding(t.Space(3))).Style(s.Gap(t.Space(2))).Style(s.Radius(t.Radius)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Style(s.Origin(0.5, 0))
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(panel, s.Transform{Scale: 0.95}, 0)
		ui.Text(o.Question).Style(s.FontWeight(s.Bold))
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(2)), s.Justify(s.End)).Children(func() {
			quiet(o.No).OnClick(func() {
				answer("no")
			})
			yes = primary(o.Yes, s.Palette.Danger, s.Palette.AccentText)
			yes.OnClick(func() {
				answer("yes")
			})
		})
	}).Dismissed() {
		root.SetChanged()
	}
	moved(root, *open, "ConfirmPopover")
	return root, yes
}
