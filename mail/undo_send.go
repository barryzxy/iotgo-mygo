package mail

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UndoSendOptions are the sent toast labels.
type UndoSendOptions struct{ Sent, Undo string }

// UndoSend undoes a sent message; cue Close.
func UndoSend(visible *bool, o UndoSendOptions) ui.Element {
	c := ui.Current()
	if visible == nil {
		panic("mail: UndoSend needs state")
	}
	def(&o.Sent, "Message sent")
	def(&o.Undo, "Undo")
	t := ui.Untrack(c.Theme)
	on := ptrBool(visible)
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(2), t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
		Text), s.TextColor(s.Palette.
		Background), s.Shadow(s.BoxShadow{X: 0, Y: 4, Blur: 12, Spread: 0, Color: kit.Shade(0.18)})).Role(ui.RoleStatus)
	// The toast rises and fades with the state; both read one animated value, so
	// the view is not assembled again on the way.
	shown := ui.AnimateTo(func() float32 { return unit(on.Get()) }, ui.Snappy)
	root.Style(s.Opacity(func() float32 { return shown.Get() })).Style(s.Y(func() float32 { return t.Space(3) * (1 - shown.Get()) }))
	root.Children(func() {
		glyph("circle-check", 16).Style(s.TextColor(t.Success.Mix(t.Background, 0.25)))
		ui.Text(o.Sent).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
		undo := kit.Press(ui.ButtonBase().Label(o.Undo).Style(s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius), s.NoShrink(true)).Disabled(func() bool { return !on.Get() }))
		undoHot := kit.Hover(undo)

		undo.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Background.Alpha(0.12 * unit(undoHot.Get())) }, ui.Snappy).Get))
		undo.Style(s.TextColor(t.Accent.Mix(t.Background, 0.35))).Children(func() {
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				glyph("undo-2", 14)
				ui.Text(o.Undo).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
		undo.OnClick(func() {
			if !on.Peek() {
				return
			}
			on.Set(false)
			root.SetChanged()
			sound.Play(sound.Close)
			kit.Log("UndoSend", "undone")
		})
	})
	return root
}
