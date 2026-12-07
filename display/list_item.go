package display

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ListItemOptions tune a ListItem.
type ListItemOptions struct {
	// Icon leads the row; Clickable gives it a tap cue.
	Icon      string
	Clickable bool
}

// ListItem is an icon, text and trailing slot row.
func ListItem(title, subtitle string, o ListItemOptions, trailing func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	var root ui.Element
	if o.Clickable {
		root = ui.ButtonBase().Label(title).Style(s.Width(s.Fill), s.Justify(s.Start))
	} else {
		root = ui.Row().Style(s.Width(s.Fill))
	}
	root.Style(s.Gap(t.Space(3))).Style(s.Padding(theme.InsetRow.Pad())).Style(s.Radius(t.Radius))
	bg := s.Palette.Background.Alpha(0)
	if root.Hovered() {
		bg = s.Palette.SurfaceHover
	}
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Children(func() {
		if o.Icon != "" {
			ui.Icon(icon.Must(o.Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
		}
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Grow(1), s.Gap(t.Space(0.5))).Children(func() {
			ui.Text(title)
			if subtitle != "" {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(subtitle).Style(s.FontSize(t.Rem(0.85)))
			}
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if trailing != nil {
			ui.Row().Children(trailing)
		}
	})
	if o.Clickable {
		kit.Clicked(root, sound.Tap)
	}
	return root
}
