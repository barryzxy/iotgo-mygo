package overlay

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ActionSheetOptions tune an ActionSheet.
type ActionSheetOptions struct {
	Cancel string
}

// ActionSheet is a bottom list of actions with Cancel.
func ActionSheet(title string, actions []MenuItem, chosen *int, open *bool, o ActionSheetOptions) ui.Element {
	c := ui.Current()
	items("ActionSheet", title, actions, chosen)
	if open == nil {
		panic("overlay: ActionSheet needs open")
	}
	def(&o.Cancel, "Cancel")
	t := c.Theme()
	root := ui.Box()
	row := func(label string) ui.Element {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b := kit.Press(ui.ButtonBase().Label(label).Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad()), s.Radius(t.Radius)))
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		return b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(b.Hovered())) }, ui.Snappy).Get))
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if side(open, title, bottom(), s.Transform{Y: t.Space(60)}, func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(title).Style(s.FontSize(t.Rem(0.8)), s.AlignSelf(s.Center))
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical).Children(func() {
			for i, a := range actions {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				b := row(a.Label)
				b.Children(func() {
					if a.Icon != "" {
						ui.Icon(icon.Must(a.Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
					}
					ui.Text(a.Label).Style(s.Grow(1), s.SingleLine(true))
				})
				// TODO(mygo 1.0): this handler changes *chosen, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				b.OnClick(func() {
					*chosen, *open = i, false
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("ActionSheet", "chose", "index", i)
				})
			}
		})
		cancel := row(o.Cancel).Style(s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.SurfaceHover))
		cancel.Children(func() { ui.Text(o.Cancel).Style(s.FontWeight(s.Bold)) })
		// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		cancel.OnClick(func() {
			*open = false
			root.SetChanged()
			sound.Play(sound.Close)
		})
	}) {
		root.SetChanged()
	}
	moved(root, *open, "ActionSheet")
	return root
}
