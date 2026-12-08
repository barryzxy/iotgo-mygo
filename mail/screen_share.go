package mail

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScreenShareOptions word the bar; Detail is optional.
type ScreenShareOptions struct{ Sharing, Detail, Stop string }

// ScreenShare stops the active share; cue Close.
func ScreenShare(sharing *bool, o ScreenShareOptions) ui.Element {
	c := ui.Current()
	if sharing == nil {
		panic("mail: ScreenShare needs state")
	}
	def(&o.Sharing, "You are sharing")
	def(&o.Stop, "Stop")
	t := ui.Untrack(c.Theme)
	on := ptrBool(sharing)
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(2), t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
		Accent), s.TextColor(s.Palette.
		AccentText), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.08)})).Role(ui.RoleGroup)
	// The bar slides and fades as the share starts and stops; both are bindings
	// of one animated value, so nothing is assembled again on the way.
	shown := ui.AnimateTo(func() float32 { return unit(on.Get()) }, ui.Snappy)
	root.Style(s.Opacity(func() float32 { return shown.Get() })).Style(s.Y(func() float32 { return t.Space(2) * (1 - shown.Get()) }))
	// The dot beats only while the share runs: a loop asks for frames as long
	// as it moves, so it is stopped rather than left to spin behind a fading
	// bar.
	beat := ui.Loop(1200*time.Millisecond, ui.EaseInOut)
	if !on.Peek() {
		beat.Stop()
	}
	ui.Watch(on.Get, func(v, _ bool) {
		if v {
			beat.Play([]ui.Keyframe{{Value: 0}, {At: 1200 * time.Millisecond, Value: 1, Ease: ui.EaseInOut}}, ui.KeyframeOptions{Repeat: ui.RepeatForever})
			return
		}
		beat.Stop()
	})
	root.Children(func() {
		dot := ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2))).Style(s.NoShrink(true), s.Radius(999))
		dot.Style(s.Background(t.Danger.Mix(t.AccentText, 0.2))).Style(s.Opacity(func() float32 { return 0.4 + 0.6*(1-beat.Get()) }))
		glyph("monitor-up", 16)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
			ui.Text(o.Sharing).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
			if o.Detail != "" {
				ui.Text(o.Detail).Style(s.FontSize(t.Rem(0.72)), s.TextColor(s.Palette.AccentText.Alpha(0.8)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
			}
		})
		stop := kit.Press(ui.ButtonBase().Label(o.Stop).Style(s.Padding(t.Space(1.5), t.Space(3)), s.Radius(999), s.NoShrink(true), s.TextColor(s.Palette.
			Danger)).Disabled(func() bool { return !on.Get() }))
		stopHot := kit.Hover(stop)

		stop.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(stopHot.Get())) }, ui.Snappy).Get))
		stop.Children(func() {
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				glyph("square", 12)
				ui.Text(o.Stop).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
		stop.OnClick(func() {
			if !on.Peek() {
				return
			}
			on.Set(false)
			root.SetChanged()
			sound.Play(sound.Close)
			kit.Log("ScreenShare", "stopped")
		})
	})
	return root
}
