package content

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QuoteOptions add the speaker's role and the work cited.
type QuoteOptions struct{ Role, Cite string }

// Quote is a pull quote with its source.
func Quote(text, source string, o QuoteOptions) ui.Element {
	c := ui.Current()
	if strings.TrimSpace(text) == "" || strings.TrimSpace(source) == "" {
		panic(fmt.Sprintf("content: Quote by %q needs text and a source", source))
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(2), t.Space(2), t.Space(2), t.Space(5)), s.BorderColor(s.Palette.
		Accent.Alpha(0.5)), s.BorderWidth(0, 0, 0, t.Space(1))).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{X: -t.Space(2)}, 0)
	return root.Children(func() {
		kit.Arrive(glyph("quote", 24).Style(s.TextColor(s.Palette.Accent)), s.Transform{Scale: 0.5, Rotate: -15}, 100)
		ui.Text(text).Style(s.FontSize(t.Rem(1.1)), s.LineHeight(1.5), s.Width(s.Fill))
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Width(t.Space(5)), s.Height(1), s.NoShrink(true), s.Background(s.Palette.TextMuted))
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
				ui.Text(source).Style(s.FontSize(t.Rem(0.84)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				meta(o.Role, o.Cite)
			})
		})
	})
}
