package content

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EmbedOptions dress the frame's bar.
type EmbedOptions struct{ Icon, Host string }

// Embed frames embedded content under a titled bar.
func Embed(title string, o EmbedOptions, body func()) ui.Element {
	c := ui.Current()
	def(&o.Icon, "app-window")
	if strings.TrimSpace(title) == "" || body == nil {
		panic(fmt.Sprintf("content: Embed %q needs a title and a body", title))
	}
	t := c.Theme()
	root := card().Style(s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(title)
	return root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad()), s.Background(s.Palette.
			SurfaceHover), s.BorderColor(s.Palette.
			Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			glyph(o.Icon, 14).Style(s.TextColor(s.Palette.Accent))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(title).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			if o.Host != "" {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.66)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .MaxWidth(t.Space(36)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Host).Style(s.Font("monospace"), s.FontSize(t.Rem(0.66)), s.TextColor(s.Palette.TextMuted), s.Padding(t.Space(0.25), t.Space(1.5)), s.Radius(999), s.Background(s.Palette.
					Background), s.NoShrink(true), s.MaxWidth(t.Space(36)), s.SingleLine(true))
			}
		})
		// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Padding(theme.InsetCard.Pad())).Children(body)
	})
}
