package input

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/ui"
)

// TextFieldOptions tune a TextField.
type TextFieldOptions struct {
	// Placeholder, Help and Error are caller copy.
	Placeholder, Help, Error string
	// LeadingIcon is a kebab icon name inside the field.
	LeadingIcon string
	// Buffer edits indexed text in place of value.
	Buffer *ui.TextBuffer
	// ReadOnly keeps the text selectable and copyable but out of reach.
	ReadOnly bool
}

// TextField is a labeled input with a shaking error.
func TextField(c *ui.Context, label string, value *string, o TextFieldOptions) ui.Element {
	if value == nil && o.Buffer == nil || value != nil && o.Buffer != nil {
		panic("input: TextField needs exactly one of a value and a Buffer")
	}
	t := c.Theme()
	root := ui.Column(c).FillWidth().Gap(t.Space(1))
	last := ui.Local(root, "error", func() string { return o.Error })
	run := ui.Local(root, "run", func() uint64 { return 0 })
	if o.Error != *last {
		*last = o.Error
		(*run)++
	}
	return root.Children(func() {
		ui.Text(c, label).FontWeight(500)
		field, input := ui.Row(c), ui.Element{}
		hot := false
		field.Children(func() {
			if o.LeadingIcon != "" {
				ui.Icon(c, icon.Must(o.LeadingIcon)).Size(theme.IconSizePx, theme.IconSizePx).TextColor(t.TextMuted).Shrink(0)
			}
			if o.Buffer != nil {
				input = ui.TextInputBufferBase(c, o.Buffer)
			} else {
				input = ui.TextInputBase(c, value)
			}
			input.Grow(1).Placeholder(o.Placeholder)
			if o.ReadOnly {
				input.ReadOnly(true).TextColor(t.TextMuted)
			}
			hot = input.Focused()
			changed(root, input)
		})
		border := t.Border
		if o.Error != "" {
			border = t.Danger
		} else if hot {
			border = t.Accent
		}
		field.FillWidth().AlignItems(ui.Center).Gap(t.Space(2)).Padding(t.Space(2), t.Space(3)).
			Radius(t.Radius).Background(t.Background).Border(1, field.AnimateColor("border", border, ui.Snappy))
		if o.Error != "" {
			err := ui.Text(c, o.Error).TextColor(t.Danger).FontSize(t.Rem(0.85))
			shake := err.Keyframes("shake", []ui.Keyframe{
				{Value: 0}, {At: 50 * time.Millisecond, Value: -4}, {At: 100 * time.Millisecond, Value: 4},
				{At: 160 * time.Millisecond, Value: 0, Ease: ui.EaseOut},
			}, ui.KeyframeOptions{Run: *run})
			err.Translate(shake, 0)
		} else if o.Help != "" {
			kit.Muted(c, o.Help).FontSize(t.Rem(0.85))
		}
	})
}
