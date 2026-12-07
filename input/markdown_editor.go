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
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	last := ui.Local(root, "last", func() string { return *source })
	previous := ui.Local(root, "previous", func() string { return *source })
	return root.Children(func() {
		// TODO(mygo 1.0): .MinHeight(t.Rem(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		editor := ui.TextArea(source).Placeholder(o.Placeholder).Style(s.Grow(1), s.Basis(0), s.MinHeight(t.Rem(10)), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		editor.OnChange(func() {
			root.SetChanged()
			sound.Play(sound.Tick)
		})
		// TODO(mygo 1.0): .MinHeight(t.Rem(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		preview := ui.Box().Style(s.Grow(1), s.Basis(0), s.MinHeight(t.Rem(10)), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Surface))
		if *source != *last {
			*previous = *last
			*last = *source
			// TODO(mygo 1.0): animations keyed on an element are gone: Jump, Velocity and Settled are methods of the *ui.Animated made once (see docs/ui/migration.md#animation)
			preview.Jump("fade", 0)
		}
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		p := preview.AnimateTo("fade", 1, ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut})
		preview.Children(func() {
			// TODO(mygo 1.0): .Opacity(p) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Opacity(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			current := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Opacity(p))
			current.Children(func() { markdown.View(*source, nil) })
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if p < 1 {
				// TODO(mygo 1.0): .Opacity(1 - p) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Opacity(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				old := ui.Box().Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill), s.Opacity(1-p))
				old.Children(func() { markdown.View(*previous, nil) })
			}
		})
	})
}
