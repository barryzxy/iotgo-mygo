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
	t := ui.Untrack(c.Theme)
	// 格式与「已导出」都镜像成信号：勾选态、横幅、按钮文案都绑在它们上面，
	// 宿主指针仍由 ui.Watch 回写，点一下界面才跟着变。
	chosen := ptrString(format)
	done := ptrBool(exported)
	root = card()
	root.Children(func() {
		kit.CardHead("download", o.Title, nil)
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetCard.Pad())).Children(func() {
			grid := ui.Box().Style(s.Columns(s.Repeat(min(len(formats), 4), s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(2)))
			grid.Children(func() {
				for i, choice := range formats {
					on := func() bool { return chosen.Get() == choice }
					b := kit.Press(ui.ButtonBase().Label(choice).Style(s.Direction(s.Vertical), s.Gap(t.Space(1.5)), s.Padding(t.Space(2.5), t.Space(1)), s.MinWidth(0), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
						Border)).Checked(on)).Key(choice)
					bHot := kit.Hover(b)

					b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return s.Palette.SurfaceHover.Alpha(unit(bHot.Get())).Mix(s.Palette.Accent.Alpha(0.1), unit(on()))
					}, ui.Snappy).Get)).Style(s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on())) }, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
					kit.Stagger(grid, b, i).Children(func() {
						ui.Icon(icon.Must(formatGlyph(choice))).Style(s.Width(20), s.Height(20))
						ui.Text(choice).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.MaxWidth(t.Space(30)), s.SingleLine(true))
					})
					b.OnClick(func() {
						if !on() {
							chosen.Set(choice)
							done.Set(false)
							sound.Play(sound.Select)
							kit.Log("ReportExport", "format", "index", i)
						}
					})
				}
			})
			ui.Show(done.Get, func() {
				banner := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad()), s.Radius(t.Radius), s.Background(s.Palette.
					Success.Alpha(0.1)), s.TextColor(s.Palette.
					Success)).Key("done")
				kit.Arrive(banner, s.Transform{Scale: 0.95}, 0).Children(func() {
					ui.Icon(icon.Must("circle-check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.NoShrink(true))
					// 文案里的格式名跟着选择走：DynamicOn 只在换格式时重建这一行。
					ui.DynamicOn(chosen.Get, func(f string) {
						ui.Textf(o.Done, f).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0))
					})
				})
			})
			export = kit.Press(ui.ButtonBase().Label(o.Export).Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(t.Space(2.5)), s.Radius(t.Radius), s.TextColor(s.Palette.AccentText))).Key("export")
			exportHot := kit.Hover(export)
			export.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Accent.Mix(t.AccentHover, unit(exportHot.Get()))
			}, ui.Snappy).Get))
			export.Children(func() {
				ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
					ui.Icon(icon.Must("download")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
					ui.Text(o.Export).Style(s.FontWeight(s.Bold), s.NoShrink(true))
				})
			})
		})
	})
	export.OnClick(func() {
		done.Set(true)
		sound.Play(sound.Success)
		kit.Log("ReportExport", "exported", "index", slices.Index(formats, chosen.Get()))
	})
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
