package devtools

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Attr is one span attribute.
type Attr struct {
	Key, Value string
}

// SpanDetailOptions word the card.
type SpanDetailOptions struct{ Ok, Failed, Attributes, Empty string }

// SpanDetail shows a span's timing and attributes.
func SpanDetail(span Span, attrs []Attr, o SpanDetailOptions) ui.Element {
	c := ui.Current()
	if span.Name == "" || span.Service == "" || span.Duration < 0 {
		panic(fmt.Sprintf("devtools: SpanDetail %q needs a name, service and duration", span.ID))
	}
	keys := make([]string, len(attrs))
	for i, a := range attrs {
		keys[i] = a.Key
	}
	if len(attrs) > 0 {
		unique("SpanDetail", keys)
	}
	def(&o.Ok, "OK")
	def(&o.Failed, "Error")
	def(&o.Attributes, "Attributes")
	def(&o.Empty, "No attributes")
	t := ui.Untrack(c.Theme)
	root := card().Role(ui.RoleGroup)
	root.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(4)), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				ui.Text(span.Name).Style(s.Font("monospace"), s.FontSize(t.Rem(0.95)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
				if span.Error {
					kit.Chip(o.Failed, s.Palette.Danger)
				} else {
					kit.Chip(o.Ok, s.Palette.Success)
				}
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
				ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
					glyph("server", 14)
					ui.Text(span.Service).Style(s.FontSize(t.Rem(0.78)), s.NoShrink(true))
				})
				ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
					glyph("timer", 14)
					kit.Numeric(took(span.Duration)).Style(s.FontSize(t.Rem(0.78)), s.NoShrink(true))
				})
			})
		})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(4), t.Space(4), t.Space(4)), s.Gap(t.Space(0.5)))
		list.Children(func() {
			kit.Muted(o.Attributes).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.Padding(0, 0, t.Space(1), 0))
			if len(attrs) == 0 {
				empty("tags", o.Empty)
			}
			for i, a := range attrs {
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Start), s.Padding(t.Space(1.25), t.Space(1.5)), s.Radius(t.Radius)).Key(a.Key)
				rowHot := kit.
					Hover(row)

				row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.Background.Mix(t.SurfaceHover, unit(rowHot.Get()))
				}, ui.Snappy).Get))
				kit.Stagger(list, row, i).Children(func() {
					kit.Muted(a.Key).Style(s.Font("monospace"), s.FontSize(t.Rem(0.72)), s.Width(t.Space(36)), s.NoShrink(true), s.Wrap(true))
					ui.Text(a.Value).Style(s.Font("monospace"), s.FontSize(t.Rem(0.75)), s.Grow(1), s.MinWidth(0))
				})
			}
		})
	})
	return root
}
