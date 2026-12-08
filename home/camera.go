package home

import (
	"fmt"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CameraOptions word the tile; Format lays out the frame time.
type CameraOptions struct{ Room, Live, Offline, Format string }

// Camera shows a live frame; nil frame is offline.
func Camera(name string, frame *ui.Bitmap, at time.Time, o CameraOptions) ui.Element {
	c := ui.Current()
	if strings.TrimSpace(name) == "" || frame != nil && at.IsZero() {
		panic(fmt.Sprintf("home: Camera %q needs a name and a frame time", name))
	}
	def(&o.Live, "LIVE")
	def(&o.Offline, "Offline")
	def(&o.Format, "15:04:05")
	t := ui.Untrack(c.Theme)
	root := card().Style(s.Overflow(s.Clip)).Role(ui.RoleGroup)
	root.Children(func() {
		view := ui.Box().Style(s.Width(s.Fill), s.AspectRatio(16.0/9), s.Overflow(s.Clip), s.Background(t.Text.Mix(t.Background, 0.15)))
		view.Children(func() {
			// The frame arrives by value, so live/offline is decided once at build;
			// a caller that streams flips it re-mounts the camera (see ui.Dynamic).
			if frame == nil {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(t.Space(1.5)), s.TextColor(s.Palette.Background.Alpha(0.7))).Children(func() {
					glyph("video-off", 24)
					ui.Text(o.Offline).Style(s.FontSize(t.Rem(0.78)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
				return
			}
			kit.Arrive(ui.Image(frame).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)), s.Transform{Scale: 1.04}, 0)
			ui.Row().Style(s.Position(s.Absolute), s.Left(t.Space(2.5)), s.Top(t.Space(2.5)), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.Danger), s.TextColor(s.Palette.AccentText)).Children(func() {
				// The badge dot fades on a made-once loop; the loop stops with the
				// component, and only a live camera makes one, so offline stays frame-quiet.
				pulse := ui.Loop(1200*time.Millisecond, ui.EaseInOut)
				dot := ui.Box().Style(s.Width(t.Space(1.5)), s.Height(t.Space(1.5)), s.NoShrink(true), s.Radius(999))
				dot.Draw(func(p *ui.Painter, r ui.Rect) {
					// Paint follows no signal; the loop asks the frames it needs.
					p.Fill(r, s.Palette.AccentText.Alpha(0.35+0.65*(1-pulse.Peek())), 999)
				})
				ui.Text(o.Live).Style(s.FontSize(t.Rem(0.68)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
			ui.Row().Style(s.Position(s.Absolute), s.Right(t.Space(2.5)), s.Bottom(t.Space(2.5)), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.Text.Alpha(0.55)), s.TextColor(s.Palette.Background)).Children(func() {
				kit.Numeric(at.Format(o.Format)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.68)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(3))).Children(func() {
			mark := "cctv"
			if frame == nil {
				mark = "video-off"
			}
			tile(mark, s.Palette.Accent, t.Space(9), func() bool { return frame != nil })
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
				ui.Text(name).Style(s.FontSize(t.Rem(0.88)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				if o.Room != "" {
					kit.Muted(o.Room).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				}
			})
		})
	})
	return root
}
