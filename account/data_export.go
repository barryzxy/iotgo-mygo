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
func DataExport(status *ui.Signal[ExportStatus], progress float64, o DataExportOptions) ui.Element {
	c := ui.Current()
	if status == nil || status.Peek() < ExportIdle || status.Peek() > ExportReady || !finite(progress) || progress < 0 || progress > 1 {
		panic(fmt.Sprintf("account: DataExport %q needs a status and progress in 0..1", o.Title))
	}
	if status.Peek() == ExportReady && o.URL == "" {
		panic(fmt.Sprintf("account: DataExport %q is ready without a URL", o.Title))
	}
	def(&o.Title, "Export your data")
	def(&o.Note, "Profile, orders, messages and files as a ZIP archive.")
	def(&o.Request, "Request export")
	def(&o.Preparing, "Preparing your archive…")
	def(&o.Ready, "Your archive is ready")
	def(&o.Download, "Download ZIP")
	t := ui.Untrack(c.Theme)
	root := card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5))).Role(ui.RoleGroup)
	root.Children(func() {
		head("database", o.Title, o.Note)
		// 阶段变了就整块重来（入场也跟着重播），不必再镜像一个 phase 信号。
		ui.DynamicOn(status.Get, func(st ExportStatus) {
			state := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
			kit.Arrive(state, s.Transform{Y: t.Space(1)}, 0).Children(func() {
				switch st {
				case ExportIdle:
					b := primary(o.Request, "file-archive").Style(s.Width(s.Fill))
					b.OnClick(func() {
						status.Set(ExportPreparing)
						root.SetChanged()
						sound.Play(sound.Success)
						kit.Log("DataExport", "requested")
					})
				case ExportPreparing:
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						spin := glyph("loader-circle", 16).Style(s.TextColor(s.Palette.Accent))
						spin.Style(s.Rotate(func() float32 { return 360 * ui.Loop(time.Second, ui.Linear).Get() }))
						ui.Text(o.Preparing).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0))
						kit.Numeric(fmt.Sprintf("%.0f%%", progress*100)).Style(s.FontSize(t.Rem(0.78)), s.FontWeight(s.Bold), s.NoShrink(true))
					})
					meter(func() float32 { return float32(progress) }, s.Palette.Accent)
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
	})
	return root
}
