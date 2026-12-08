package input

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TextFieldOptions tune a TextField.
type TextFieldOptions struct {
	// Placeholder and Help are caller copy.
	Placeholder, Help string
	// Error is the validation message, empty while the value is good. A 1.0 view
	// runs once, so the message is read through a function and follows the app.
	Error func() string
	// LeadingIcon is a kebab icon name inside the field.
	LeadingIcon string
	// Buffer edits indexed text in place of value.
	Buffer *ui.TextBuffer
	// ReadOnly keeps the text selectable and copyable but out of reach.
	ReadOnly bool
}

// heldText reads an option that may be absent.
func heldText(get func() string) string {
	if get == nil {
		return ""
	}
	return get()
}

// TextField is a labeled input with a shaking error.
func TextField(label string, value *string, o TextFieldOptions) ui.Element {
	c := ui.Current()
	if value == nil && o.Buffer == nil || value != nil && o.Buffer != nil {
		panic("input: TextField needs exactly one of a value and a Buffer")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column()
	root.Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		field := ui.Row()
		focused := ui.NewSignal[bool](false)
		field.Children(func() {
			if o.LeadingIcon != "" {
				ui.Icon(icon.Must(o.LeadingIcon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
			}
			var input *ui.TextInputElement
			if o.Buffer != nil {
				input = ui.TextInputBufferBase(o.Buffer)
			} else {
				input = ui.TextInputBase(ptrString(value))
			}
			input.Style(s.Grow(1))
			input.Placeholder(o.Placeholder)
			if o.ReadOnly {
				input.ReadOnly(true)
				input.Style(s.TextColor(s.Palette.TextMuted))
			}
			input.OnFocus(func(on bool) { focused.Set(on) })
			wireChanged(root, input, nil)
		})
		// The border is the field's state, so it is a binding the focus moves and
		// not a colour picked once.
		field.Style(s.Width(s.Fill)).Style(s.Align(s.Center)).Style(s.Gap(t.Space(2))).Style(s.Padding(t.Space(2), t.Space(3))).Style(s.Radius(t.Radius)).Style(s.Background(s.Palette.Background))
		field.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color {
			if heldText(o.Error) != "" {
				return s.Palette.Danger
			}
			if focused.Get() {
				return s.Palette.Accent
			}
			return s.Palette.Border
		}, ui.Snappy).Get))
		// The message and the help share one slot, which the app's validation
		// moves, so the branch and its text are read live.
		ui.Show(func() bool { return heldText(o.Error) != "" }, func() {
			err := ui.Text(func() string { return heldText(o.Error) })
			err.Style(s.TextColor(s.Palette.Danger), s.FontSize(t.Rem(0.85)))
			// The shake is one animated value the error text is made with, so it
			// plays as the message appears; the old per-frame Run counter could
			// not survive a view that runs once.
			shake := ui.Keyframes([]ui.Keyframe{
				{Value: 0}, {At: 50 * time.Millisecond, Value: -4}, {At: 100 * time.Millisecond, Value: 4},
				{At: 160 * time.Millisecond, Value: 0, Ease: ui.EaseOut},
			})
			err.Style(s.X(shake.Get))
		}, func() {
			if o.Help == "" {
				return
			}
			kit.Muted(o.Help).Style(s.FontSize(t.Rem(0.85)))
		})
	})
}
