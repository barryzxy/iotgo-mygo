package dashboard

import (
	"fmt"
	"slices"
	"strings"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReportExportOptions word the card; Done takes the format.
type ReportExportOptions struct{ Title, Export, Done string }

// ReportExport picks a format and exports; cue Success.
func ReportExport(format *string, formats []string, exported *bool, o ReportExportOptions) (root, export ui.Element) {
	c := ui.Current()
	if format == nil || len(formats) == 0 || exported == nil {
		panic("dashboard: ReportExport needs a format, formats and an exported flag")
	}
	unique("ReportExport", formats)
	if !slices.Contains(formats, *format) {
		panic(fmt.Sprintf("dashboard: ReportExport format %q is not among %q", *format, formats))
	}
	def(&o.Title, "Export report")
	def(&o.Export, "Export")
	def(&o.Done, "%s report ready")
	t := c.Theme()
	root = card()
	root.Children(func() {
		kit.CardHead("download", o.Title, nil)
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetCard.Pad())).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			grid := ui.Box().Style(s.Columns(s.Repeat(min(len(formats), 4), s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(2)))
			grid.Children(func() {
				for i, choice := range formats {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(choice)
					on := choice == *format
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					b := kit.Press(ui.ButtonBase().Label(choice).Style(s.Direction(s.Vertical), s.Gap(t.Space(1.5)), s.Padding(t.Space(2.5), t.Space(1)), s.MinWidth(0), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
						Border)).Checked(on))
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					b.Background(b.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(b.Hovered())).Mix(s.Palette.Accent.Alpha(0.1), unit(on)), ui.Snappy)).
						BorderColor(b.AnimateColor("edge", t.Border.Mix(t.Accent, unit(on)), ui.Snappy)).
						TextColor(b.AnimateColor("ink", t.Text.Mix(t.Accent, unit(on)), ui.Snappy))
					kit.Stagger(grid, b, i).Children(func() {
						ui.Icon(icon.Must(formatGlyph(choice))).Size(20, 20)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .MaxWidth(t.Space(30)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(choice).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.MaxWidth(t.Space(30)), s.SingleLine(true))
					})
					// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
					if b.Clicked() && !on {
						*format = choice
						*exported = false
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("ReportExport", "format", "index", i)
					}
				}
			})
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if *exported {
				c.Key("done")
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(s.Palette.Success.Alpha(0.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				banner := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad()), s.Radius(t.Radius), s.Background(s.Palette.
					Success.Alpha(0.1)), s.TextColor(s.Palette.
					Success))
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(banner, s.Transform{Scale: 0.95}, 0).Children(func() {
					ui.Icon(icon.Must("circle-check")).Size(theme.IconSizePx, theme.IconSizePx).Style(s.NoShrink(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Textf(o.Done, *format).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0))
				})
			}
			c.Key("export")
			// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			export = kit.Press(ui.ButtonBase().Label(o.Export).Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(t.Space(2.5)), s.Radius(t.Radius), s.TextColor(s.Palette.AccentText)))
			export.Background(export.AnimateColor("bg", t.Accent.Mix(t.AccentHover, unit(export.Hovered())), ui.Snappy))
			export.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
					ui.Icon(icon.Must("download")).Size(theme.IconSizePx, theme.IconSizePx)
					ui.Text(o.Export).Style(s.FontWeight(s.Bold), s.NoShrink(true))
				})
			})
		})
	})
	if export.Clicked() {
		*exported = true
		root.SetChanged()
		sound.Play(sound.Success)
		kit.Log("ReportExport", "exported", "index", slices.Index(formats, *format))
	}
	return root, export
}

// formatGlyph is a file icon for a format name.
func formatGlyph(format string) string {
	switch strings.ToLower(format) {
	case "csv", "xlsx", "xls":
		return "file-spreadsheet"
	case "json":
		return "file-json"
	case "png", "jpg", "svg":
		return "file-image"
	case "pdf":
		return "file-text"
	}
	return "file"
}
