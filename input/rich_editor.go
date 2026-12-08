package input

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
)

// RichEditor is a rich text editor with a styled toolbar.
func RichEditor(doc *richtext.Document) ui.Element {
	c := ui.Current()
	if doc == nil {
		panic("input: RichEditor needs a document")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column()
	root.Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	return root.Children(func() {
		ui.Row().Style(s.Gap(t.Space(1))).Children(func() {
			// doc.Formatting is a binding reads, so the toolbar is rebuilt as it moves
			ui.Dynamic(func() {
				format := doc.Formatting()
				for _, action := range []struct {
					label, icon string
					on          bool
					run         func()
				}{
					{"Bold", "bold", format.Bold == richtext.FormatOn, doc.ToggleBold},
					{"Italic", "italic", format.Italic == richtext.FormatOn, doc.ToggleItalic},
					{"Underline", "underline", format.Underline == richtext.FormatOn, doc.ToggleUnderline},
				} {
					on := action.on
					button := ui.ButtonBase()
					button.Label(action.label)
					button.Style(s.Padding(t.Space(1)), s.Radius(t.Radius))
					button.Checked(on)
					kit.Press(button).Style(s.Background(ui.AnimateColorTo(func() s.Color {
						if on {
							return s.Palette.Accent.Alpha(0.14)
						}
						return s.Palette.Background.Alpha(0)
					}, ui.Snappy).Get)).Children(func() {
						ui.Icon(icon.Must(action.icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
					})
					kit.Click(button, sound.Toggle, func() {
						action.run()
						root.SetChanged()
						kit.Log("RichEditor", "toggled", "action", action.label)
					})
				}
			})
		})
		editor := richtext.Editor(doc)
		editor.Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(t.Rem(12)))
		editor.OnChange(func() {
			root.SetChanged()
			sound.Play(sound.Tick)
		})
	})
}
