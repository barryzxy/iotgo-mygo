package input

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// inlineEdit is the shared click-to-edit behavior.
func inlineEdit(value *string, size float32, bold bool, placeholder string) ui.Element {
	c := ui.Current()
	if value == nil {
		panic("input: inline edit needs a value")
	}
	t := c.Theme()
	root := ui.Box().Style(s.Width(s.Fill))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	editing := ui.NewSignal[bool](false)
	draft := ui.Local(root, "draft", func() string { return *value })
	saved := ui.NewSignal[bool](false)
	return root.Children(func() {
		if saved.Peek() {
			saved.Set(false)
			root.SetChanged()
			sound.Play(sound.Success)
			kit.Log("EditableText", "saved", "count", len([]rune(*value)))
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if !editing.Peek() {
			text := *value
			if text == "" {
				text = placeholder
			}
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			button := ui.ButtonBase().Label("Edit text").Style(s.Width(s.Fill), s.Justify(s.Start), s.Padding(t.Space(1), 0), s.TextColor(s.Palette.Text))
			kit.Press(button).Children(func() {
				e := ui.Text(text).Style(s.FontSize(size))
				if bold {
					// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
					e.Style(s.FontWeight(s.Bold))
				}
			})
			// The field opening is heard, matching every other surface that
			// appears on a tap.
			kit.Click(button, sound.Open, func() {
				*draft = *value
				editing.Set(true)
			})
			return
		}
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		in := ui.TextInput(draft).Placeholder(placeholder).Style(s.Width(s.Fill), s.Padding(t.Space(1), 0)).AutoFocus()
		in.OnTextKey(func(k ui.TextKey) bool {
			switch k.Key {
			case ui.KeyEnter:
				*draft = k.Text()
				*value = *draft
				editing.Set(false)
				saved.Set(true)
				return true
			case ui.KeyEscape:
				*draft = *value
				editing.Set(false)
				// Back to the read view without a save: Close, not Success.
				sound.Play(sound.Close)
				return true
			default:
				return false
			}
		})
	})
}

// EditableTextOptions tune an EditableText.
type EditableTextOptions struct {
	// Placeholder shows while the value is empty.
	Placeholder string
}

// EditableText turns text into an input and saves with Enter.
func EditableText(value *string, o EditableTextOptions) ui.Element {
	c := ui.Current()
	if o.Placeholder == "" {
		o.Placeholder = "Empty text"
	}
	return inlineEdit(value, c.Theme().FontSize, false, o.Placeholder)
}
