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
	t := c.Theme()
	root := card().Style(s.Overflow(s.Clip)).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Background(t.Text.Mix(t.Background, 0.15)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		view := ui.Box().Style(s.Width(s.Fill), s.AspectRatio(16.0/9), s.Overflow(s.Clip), s.Background(t.Text.Mix(t.Background, 0.15)))
		view.Children(func() {
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if frame == nil {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(s.Palette.Background.Alpha(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(t.Space(1.5)), s.TextColor(s.Palette.Background.Alpha(0.7))).Children(func() {
					glyph("video-off", 24)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Offline).Style(s.FontSize(t.Rem(0.78)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
				return
			}
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(ui.Image(frame).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)), s.Transform{Scale: 1.04}, 0)
			// TODO(mygo 1.0): .Left(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Top(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Position(s.Absolute), s.Left(t.Space(2.5)), s.Top(t.Space(2.5)), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.
				Danger), s.TextColor(s.Palette.
				AccentText)).Children(func() {
				dot := ui.Box().Style(s.Width(t.Space(1.5)), s.Height(t.Space(1.5))).Style(s.NoShrink(true), s.Radius(999), s.Background(s.Palette.AccentText))
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
				beat := dot.Loop("beat", 1200*time.Millisecond, ui.EaseInOut)
				// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
				dot.Style(ui.LiveOpacity(0.35 + 0.65*(1-beat)))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.68)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Live).Style(s.FontSize(t.Rem(0.68)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
			// TODO(mygo 1.0): .Right(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Right(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Bottom(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Bottom(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Background(s.Palette.Text.Alpha(0.55)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Position(s.Absolute), s.Right(t.Space(2.5)), s.Bottom(t.Space(2.5)), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.
				Text.Alpha(0.55)), s.TextColor(s.Palette.
				Background)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.68)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(at.Format(o.Format)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.68)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
		// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(3))).Children(func() {
			mark := "cctv"
			if frame == nil {
				mark = "video-off"
			}
			tile(mark, s.Palette.Accent, t.Space(9), frame != nil)
			// TODO(mygo 1.0): .Gap(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.88)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(name).Style(s.FontSize(t.Rem(0.88)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				if o.Room != "" {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Room).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				}
			})
		})
	})
	return root
}
