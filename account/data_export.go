package account

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ExportStatus is where a data export stands.
type ExportStatus int

const (
	ExportIdle ExportStatus = iota
	ExportPreparing
	ExportReady
)

// DataExportOptions word the card; URL is the finished archive.
type DataExportOptions struct{ Title, Note, Request, Preparing, Ready, Download, URL string }

// DataExport requests an export with status; cue Success.
func DataExport(status *ExportStatus, progress float64, o DataExportOptions) ui.Element {
	c := ui.Current()
	if status == nil || *status < ExportIdle || *status > ExportReady || !finite(progress) || progress < 0 || progress > 1 {
		panic(fmt.Sprintf("account: DataExport %q needs a status and progress in 0..1", o.Title))
	}
	if *status == ExportReady && o.URL == "" {
		panic(fmt.Sprintf("account: DataExport %q is ready without a URL", o.Title))
	}
	def(&o.Title, "Export your data")
	def(&o.Note, "Profile, orders, messages and files as a ZIP archive.")
	def(&o.Request, "Request export")
	def(&o.Preparing, "Preparing your archive…")
	def(&o.Ready, "Your archive is ready")
	def(&o.Download, "Download ZIP")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5))).Role(ui.RoleGroup)
	root.Children(func() {
		head("database", o.Title, o.Note)
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(*status)
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		state := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(state, s.Transform{Y: t.Space(1)}, 0).Children(func() {
			// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			switch *status {
			case ExportIdle:
				b := primary(o.Request, "file-archive").Style(s.Width(s.Fill))
				// TODO(mygo 1.0): this handler changes *status, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				b.OnClick(func() {
					*status = ExportPreparing
					root.SetChanged()
					sound.Play(sound.Success)
					kit.Log("DataExport", "requested")
				})
			case ExportPreparing:
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
					spin := glyph("loader-circle", 16).Style(s.TextColor(s.Palette.Accent))
					// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
					spin.Rotate(360 * float32(spin.Loop("spin", time.Second, ui.Linear)))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Preparing).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(fmt.Sprintf("%.0f%%", progress*100)).Style(s.FontSize(t.Rem(0.78)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
				meter(float32(progress), s.Palette.Accent)
			case ExportReady:
				note("circle-check", o.Ready, s.Palette.Success)
				b := primary(o.Download, "download").Style(s.Width(s.Fill))
				b.OnClick(func() {
					c.OpenURL(o.URL)
					root.SetChanged()
					sound.Play(sound.Tap)
					kit.Log("DataExport", "downloaded")
				})
			}
		})
	})
	return root
}
