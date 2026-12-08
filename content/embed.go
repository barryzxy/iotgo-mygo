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
	t := ui.Untrack(c.Theme)
	root := card().Style(s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(title)
	return root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad()), s.Background(s.Palette.
			SurfaceHover), s.BorderColor(s.Palette.
			Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			glyph(o.Icon, 14).Style(s.TextColor(s.Palette.Accent))
			ui.Text(title).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			if o.Host != "" {
				ui.Text(o.Host).Style(s.Font("monospace"), s.FontSize(t.Rem(0.66)), s.TextColor(s.Palette.TextMuted), s.Padding(t.Space(0.25), t.Space(1.5)), s.Radius(999), s.Background(s.Palette.
					Background), s.NoShrink(true), s.MaxWidth(t.Space(36)), s.SingleLine(true))
			}
		})
		ui.Column().Style(s.Width(s.Fill), s.Padding(theme.InsetCard.Pad())).Children(body)
	})
}
