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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	return root.Children(func() {
		format := doc.Formatting()
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(1))).Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for _, action := range []struct {
				label, icon string
				on          bool
				run         func()
			}{
				{"Bold", "bold", format.Bold == richtext.FormatOn, doc.ToggleBold},
				{"Italic", "italic", format.Italic == richtext.FormatOn, doc.ToggleItalic},
				{"Underline", "underline", format.Underline == richtext.FormatOn, doc.ToggleUnderline},
			} {
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				button := ui.ButtonBase().Label(action.label).Style(s.Padding(t.Space(1)), s.Radius(t.Radius)).Checked(action.on)
				bg := s.Palette.Background.Alpha(0)
				if action.on {
					bg = s.Palette.Accent.Alpha(0.14)
				}
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): .Background(button.AnimateColor("bg", bg, ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Press(button).Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Children(func() {
					ui.Icon(icon.Must(action.icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
				})
				kit.Click(button, sound.Toggle, func() {
					action.run()
					root.SetChanged()
					kit.Log("RichEditor", "toggled", "action", action.label)
				})
			}
		})
		editor := richtext.Editor(doc).Fill().MinHeight(t.Rem(12))
		editor.OnChange(func() {
			root.SetChanged()
			sound.Play(sound.Tick)
		})
	})
}
