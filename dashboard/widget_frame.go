package dashboard

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WidgetFrameOptions word the frame; Note sits by the title.
type WidgetFrameOptions struct{ Menu, Refresh, Icon, Note string }

// WidgetFrame frames a widget; menu refresh reloads it; cue Tap.
func WidgetFrame(title string, o WidgetFrameOptions, content func()) ui.Element {
	c := ui.Current()
	if title == "" || content == nil {
		panic(fmt.Sprintf("dashboard: WidgetFrame %q needs a title and content", title))
	}
	def(&o.Menu, "Widget actions")
	def(&o.Refresh, "Refresh")
	def(&o.Icon, "layout-dashboard")
	t := c.Theme()
	root := card()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	loads := ui.Local(root, "loads", func() int { return 0 })
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(2), t.Space(2), t.Space(3)), s.BorderColor(s.Palette.
			Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Icon(icon.Must(o.Icon)).Size(theme.IconSizeSmallPx, theme.IconSizeSmallPx).Style(s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(title).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			if o.Note != "" {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Note).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
			}
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key("menu")
			menu := kit.Press(ui.ButtonBase().Label(o.Menu).Tooltip(o.Menu).Size(t.Space(7), t.Space(7)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			menu.Background(menu.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(menu.Hovered())), ui.Snappy))
			menu.Children(func() { ui.Icon(icon.Must("ellipsis")).Size(theme.IconSizePx, theme.IconSizePx) })
			menu.Menu(func(m *ui.Menu) {
				if m.Item(o.Refresh).Chosen() {
					*loads++
					root.SetChanged()
					sound.Play(sound.Tap)
					kit.Log("WidgetFrame", "refreshed", "loads", *loads)
				}
			})
		})
		c.Key(*loads)
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		body := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(theme.InsetCard.Pad()))
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(body, s.Transform{Y: t.Space(1)}, 0).Children(content)
	})
	return root
}
