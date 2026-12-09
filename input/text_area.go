package input

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TextAreaOptions tune a TextArea.
type TextAreaOptions struct {
	// MinLines and MaxLines bound height; zero is 3-8.
	MinLines, MaxLines int
	Placeholder        string
	// Buffer edits lines in place of value.
	Buffer *ui.TextBuffer
	// ReadOnly keeps the lines selectable and copyable but out of reach, the same
	// quiet face TextInput gives a field you cannot type in.
	ReadOnly bool
}

// TextArea grows with its lines and transitions height.
func TextArea(value *string, o TextAreaOptions) ui.Element {
	c := ui.Current()
	if value == nil && o.Buffer == nil || value != nil && o.Buffer != nil {
		panic("input: TextArea needs exactly one of a value and a Buffer")
	}
	if o.MinLines == 0 && o.MaxLines == 0 {
		o.MinLines, o.MaxLines = 3, 8
	}
	if o.MinLines <= 0 || o.MaxLines < o.MinLines {
		panic("input: TextArea needs valid line bounds")
	}
	t := ui.Untrack(c.Theme)
	var raw *ui.TextAreaElement
	if o.Buffer != nil {
		raw = ui.TextAreaBuffer(o.Buffer)
	} else {
		raw = ui.TextArea(ptrString(value))
	}
	background := s.Palette.Background
	if o.ReadOnly {
		// 不能输入的格子保持安静：底色压一格，与 TextInput 同一口径。
		background = background.Mix(t.Text, 0.04)
	}
	raw.Style(s.Width(s.Fill), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Background(background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	raw.ReadOnly(o.ReadOnly)
	if o.ReadOnly {
		raw.Style(s.TextColor(s.Palette.TextMuted))
	}
	raw.Lines(o.MinLines, o.MaxLines)
	raw.Placeholder(o.Placeholder)
	raw.Style(ui.Animate(&ui.Transition{Size: true, Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}}))
	raw.OnChange(func() {
		sound.Play(sound.Tick)
	})
	return raw.Element
}
