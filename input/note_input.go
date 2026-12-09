package input

import (
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NoteInput 是borderless text area with a fading placeholder。
func NoteInput(value *string, placeholder string) ui.Element {
	c := ui.Current()
	if value == nil {
		panic("input: NoteInput needs a value")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.Width(s.Fill), s.MinHeight(t.Rem(10)))
	return root.Children(func() {
		sig_value := ptrString(value)
		in := ui.TextAreaBase(sig_value)
		in.Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(t.Space(3)))
		focused := ui.NewSignal[bool](false)
		in.Element.OnFocus(func(on bool) { focused.Set(on) })
		in.OnChange(func() {
			root.SetChanged()
			sound.Play(sound.Tick)
		})
		// 说明：the placeholder only stands while the note is empty。
		ui.Show(func() bool { return sig_value.Get() == "" }, func() {
			placeholderText := ui.Text(placeholder)
			placeholderText.Style(s.Position(s.Absolute), s.Left(t.Space(3)), s.Top(t.Space(3)), s.TextColor(s.Palette.TextMuted))
			placeholderText.PassThrough(true)
			placeholderText.Style(ui.LiveOpacity(ui.AnimateTo(func() float32 {
				if focused.Get() {
					return 0.35
				}
				return 1
			}, ui.Snappy).Get))
		})
	})
}
