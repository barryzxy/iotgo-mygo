package content

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// APIRowOptions mark a deprecated route.
type APIRowOptions struct {
	Deprecated bool
	Label      string
}

// APIRow is a method, a path and a description.
func APIRow(method, path, text string, o APIRowOptions) ui.Element {
	c := ui.Current()
	def(&o.Label, "Deprecated")
	method = strings.ToUpper(strings.TrimSpace(method))
	if method == "" || !strings.HasPrefix(path, "/") {
		panic(fmt.Sprintf("content: APIRow %q needs a method and a path starting with /", path))
	}
	t := c.Theme()
	ink := map[string]s.Color{"GET": s.Palette.Success, "POST": s.Palette.Accent, "PUT": s.Palette.Warning, "PATCH": s.Palette.Warning, "DELETE": s.Palette.Danger}[method]
	if ink.A == 0 {
		ink = s.Palette.TextMuted
	}
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Direction(s.Horizontal), s.Gap(t.Space(3)), s.Padding(theme.InsetCard.Pad()), s.Align(s.Start)).Role(ui.RoleGroup)
	return root.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Width(t.Space(16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(ink.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(method).Style(s.Font("monospace"), s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.TextColor(ink), s.Width(t.Space(16)), s.NoShrink(true), s.TextAlign(s.Center), s.Padding(t.Space(0.75), t.Space(1)), s.Radius(t.Radius), s.Background(ink.Alpha(0.12)), s.SingleLine(true))
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				var spans []ui.Span
				for _, seg := range strings.Split(path[1:], "/") {
					col := s.Palette.Text
					if strings.HasPrefix(seg, "{") || strings.HasPrefix(seg, ":") {
						col = s.Palette.Accent
					}
					spans = append(spans, ui.Span{Text: "/", Style: s.TextColor(s.Palette.TextMuted)}, ui.Span{Text: seg, Style: s.Of(s.TextColor(col), s.FontWeight(600))})
				}
				// TODO(mygo 1.0): .FontSize(t.Rem(0.84)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				p := ui.Spans(spans).Style(s.Font("monospace"), s.FontSize(t.Rem(0.84)), s.Grow(1), s.MinWidth(0), s.Wrap(true))
				if o.Deprecated {
					// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .Strikethrough is an attribute now: put s.Strikethrough(…) in the element's Style, given a signal or a function of the state
					p.Style(s.Strikethrough(true)).Style(ui.LiveOpacity(0.7))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.66)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Background(s.Palette.Warning.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .MaxWidth(t.Space(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Label).Style(s.FontSize(t.Rem(0.66)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Warning), s.Padding(t.Space(0.25), t.Space(1.5)), s.Radius(999), s.Background(s.Palette.
						Warning.Alpha(0.12)), s.NoShrink(true), s.MaxWidth(t.Space(24)), s.SingleLine(true))
				}
			})
			if text != "" {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(text).Style(s.FontSize(t.Rem(0.8)), s.Width(s.Fill), s.Wrap(true))
			}
		})
	})
}
