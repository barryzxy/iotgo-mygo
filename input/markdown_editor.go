package input

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

// MarkdownEditorOptions tune a MarkdownEditor.
type MarkdownEditorOptions struct {
	// Placeholder is caller copy.
	Placeholder string
}

// MarkdownEditor edits Markdown beside a cross-fading preview.
func MarkdownEditor(source *string, o MarkdownEditorOptions) ui.Element {
	c := ui.Current()
	if source == nil {
		panic("input: MarkdownEditor needs a source")
	}
	if o.Placeholder == "" {
		o.Placeholder = "Write Markdown"
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Start))
	sig_source := ptrString(source)
	last := ui.NewSignal(*source)
	previous := ui.NewSignal(*source)
	// fade crosses the old render out and the new one in whenever the source moves
	fade := ui.NewAnimated(1, ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut})
	ui.Watch(func() string { return sig_source.Get() }, func(text, was string) {
		if text == was {
			return
		}
		previous.Set(was)
		last.Set(text)
		fade.Jump(0)
		fade.Animate(1, ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut})
	})
	return root.Children(func() {
		// TODO(mygo 1.0): .MinHeight(t.Rem(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		editor := ui.TextAreaBase(sig_source)
		editor.Placeholder(o.Placeholder)
		editor.Style(s.Grow(1), s.Basis(0), s.MinHeight(t.Rem(10)), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		editor.OnChange(func() {
			root.SetChanged()
			sound.Play(sound.Tick)
		})
		// TODO(mygo 1.0): .MinHeight(t.Rem(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		preview := ui.Box().Style(s.Grow(1), s.Basis(0), s.MinHeight(t.Rem(10)), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Surface))
		preview.Children(func() {
			current := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
			current.Style(ui.LiveOpacity(fade))
			current.Children(func() { markdown.View(last, nil) })
			// the render being left stands only while the cross-fade runs
			ui.Show(func() bool { return fade.Get() < 1 }, func() {
				old := ui.Box().Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill))
				old.Style(ui.LiveOpacity(func() float32 { return 1 - fade.Get() }))
				old.Children(func() { markdown.View(previous, nil) })
			})
		})
	})
}
