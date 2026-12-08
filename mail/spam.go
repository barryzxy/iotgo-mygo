package mail

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SpamOptions word the banner and its button.
type SpamOptions struct{ Warning, Detail, NotSpam string }

// Spam marks a message as not spam; cue Tap.
func Spam(spam *bool, o SpamOptions) ui.Element {
	c := ui.Current()
	if spam == nil {
		panic("mail: Spam needs state")
	}
	def(&o.Warning, "This message looks like spam")
	def(&o.Detail, "Be careful with its links and attachments.")
	def(&o.NotSpam, "Not spam")
	t := ui.Untrack(c.Theme)
	on := ptrBool(spam)
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(2.5), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
		Warning.Alpha(0.1)), s.BorderWidth(1), s.BorderColor(s.Palette.
		Warning.Alpha(0.5))).Role(ui.RoleGroup)
	// The banner drops in from above and fades as it is flagged; both follow one
	// animated value, so nothing is assembled again on the way.
	shown := ui.AnimateTo(func() float32 { return unit(on.Get()) }, ui.Snappy)
	root.Style(s.Opacity(func() float32 { return shown.Get() })).Style(s.Y(func() float32 { return -t.Space(2) * (1 - shown.Get()) }))
	root.Children(func() {
		tile("shield-alert", s.Palette.Warning)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
			ui.Text(o.Warning).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill))
			kit.Muted(o.Detail).Style(s.FontSize(t.Rem(0.75)), s.Wrap(true), s.Width(s.Fill))
		})
		b := kit.Press(ui.ButtonBase().Label(o.NotSpam).Style(s.Padding(t.Space(1.5), t.Space(3)), s.Radius(999), s.NoShrink(true)).Disabled(func() bool { return !on.Get() }))
		bHot := kit.Hover(b)

		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())) }, ui.Snappy).Get))
		b.Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Children(func() {
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				glyph("check", 14).Style(s.TextColor(s.Palette.Success))
				ui.Text(o.NotSpam).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
		b.OnClick(func() {
			if !on.Peek() {
				return
			}
			on.Set(false)
			root.SetChanged()
			sound.Play(sound.Tap)
			kit.Log("Spam", "notSpam")
		})
	})
	return root
}
