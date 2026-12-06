package input

import (
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// TextAreaOptions tune a TextArea.
type TextAreaOptions struct {
	// MinLines and MaxLines bound height; zero is 3-8.
	MinLines, MaxLines int
	Placeholder        string
	// Buffer edits lines in place of value.
	Buffer *ui.TextBuffer
}

// TextArea grows with its lines and transitions height.
func TextArea(c *ui.Context, value *string, o TextAreaOptions) ui.Element {
	if value == nil && o.Buffer == nil || value != nil && o.Buffer != nil {
		panic("input: TextArea needs exactly one of a value and a Buffer")
	}
	if o.MinLines == 0 && o.MaxLines == 0 {
		o.MinLines, o.MaxLines = 3, 8
	}
	if o.MinLines <= 0 || o.MaxLines < o.MinLines {
		panic("input: TextArea needs valid line bounds")
	}
	var raw ui.Element
	if o.Buffer != nil {
		raw = ui.TextAreaBuffer(c, o.Buffer)
	} else {
		raw = ui.TextArea(c, value)
	}
	in := raw.FillWidth().Lines(o.MinLines, o.MaxLines).Placeholder(o.Placeholder).
		Padding(c.Theme().Space(3)).Radius(c.Theme().Radius).Background(c.Theme().Background).Border(1, c.Theme().Border).
		Transition(ui.ElementTransition{Size: true})
	if in.Changed() {
		sound.Play(sound.Tick)
	}
	return in
}
