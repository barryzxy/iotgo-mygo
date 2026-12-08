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
	t := ui.Untrack(c.Theme)
	var root ui.Element
	if o.Clickable {
		root = ui.ButtonBase().Label(title).Style(s.Width(s.Fill), s.Justify(s.Start))
	} else {
		root = ui.Row().Style(s.Width(s.Fill))
	}
	hovered := ui.NewSignal(false)
	root.OnHover(hovered.Set)
	root.Style(s.Gap(t.Space(3))).Style(s.Padding(theme.InsetRow.Pad())).Style(s.Radius(t.Radius))
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color {
		if hovered.Get() {
			return s.Palette.SurfaceHover
		}
		return s.Palette.Background.Alpha(0)
	}, ui.Snappy).Get)).Children(func() {
		if o.Icon != "" {
			ui.Icon(icon.Must(o.Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
		}
		ui.Column().Style(s.Grow(1), s.Gap(t.Space(0.5))).Children(func() {
			ui.Text(title)
			if subtitle != "" {
				kit.Muted(subtitle).Style(s.FontSize(t.Rem(0.85)))
			}
		})
		if trailing != nil {
			ui.Row().Children(trailing)
		}
	})
	if o.Clickable {
		kit.Click(root, sound.Tap, func() {})
	}
	return root
}
