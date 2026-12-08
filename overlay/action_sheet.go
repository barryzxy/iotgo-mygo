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
	t := ui.Untrack(c.Theme)
	root := ui.Box()
	row := func(label string) ui.Element {
		b := kit.Press(ui.ButtonBase().Label(label).Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad()), s.Radius(t.Radius)))
		rowHot := wireHover(b)
		return b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(rowHot.Get())) }, ui.Snappy).Get))
	}
	var down *leaving
	down = side(root, open, title, bottom(), s.Transform{Y: t.Space(60)}, func() {
		kit.Muted(title).Style(s.FontSize(t.Rem(0.8)), s.AlignSelf(s.Center))
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical).Children(func() {
			for i, a := range actions {
				b := row(a.Label).Key(i)
				b.Children(func() {
					if a.Icon != "" {
						ui.Icon(icon.Must(a.Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
					}
					ui.Text(a.Label).Style(s.Grow(1), s.SingleLine(true))
				})
				b.OnClick(func() {
					*chosen = i
					down.Choose()
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("ActionSheet", "chose", "index", i)
				})
			}
		})
		cancel := row(o.Cancel).Style(s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.SurfaceHover))
		cancel.Children(func() { ui.Text(o.Cancel).Style(s.FontWeight(s.Bold)) })
		cancel.OnClick(func() {
			down.Choose()
			root.SetChanged()
			sound.Play(sound.Close)
		})
	}, func() { root.SetChanged() })
	moved(down.Signal, "ActionSheet", nil, nil)
	return root
}
