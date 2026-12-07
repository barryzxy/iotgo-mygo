package input

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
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
func TextField(label string, value *string, o TextFieldOptions) ui.Element {
	c := ui.Current()
	if value == nil && o.Buffer == nil || value != nil && o.Buffer != nil {
		panic("input: TextField needs exactly one of a value and a Buffer")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	last := ui.Local(root, "error", func() string { return o.Error })
	run := ui.Local(root, "run", func() uint64 { return 0 })
	if o.Error != *last {
		*last = o.Error
		(*run)++
	}
	return root.Children(func() {
		ui.Text(label).Style(s.FontWeight(500))
		field, input := ui.Row(), ui.Element{}
		hot := false
		field.Children(func() {
			if o.LeadingIcon != "" {
				ui.Icon(icon.Must(o.LeadingIcon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
			}
			if o.Buffer != nil {
				input = ui.TextInputBufferBase(o.Buffer)
			} else {
				input = ui.TextInputBase(value)
			}
			input.Style(s.Grow(1)).Placeholder(o.Placeholder)
			if o.ReadOnly {
				input.ReadOnly(true).Style(s.TextColor(s.Palette.TextMuted))
			}
			hot = input.Focused()
			changed(root, input)
		})
		border := s.Palette.Border
		if o.Error != "" {
			border = s.Palette.Danger
		} else if hot {
			border = s.Palette.Accent
		}
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .AlignItems is an attribute now: put s.AlignItems(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .FillWidth is an attribute now: put s.FillWidth(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		field.Style(s.Width(s.Fill)).Style(s.Align(s.Center)).Style(s.Gap(t.Space(2))).Style(s.Padding(t.Space(2), t.Space(3))).Style(s.Radius(t.Radius)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return border }, ui.Snappy).Get))
		if o.Error != "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			err := ui.Text(o.Error).Style(s.TextColor(s.Palette.Danger), s.FontSize(t.Rem(0.85)))
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
			shake := err.Keyframes("shake", []ui.Keyframe{
				{Value: 0}, {At: 50 * time.Millisecond, Value: -4}, {At: 100 * time.Millisecond, Value: 4},
				{At: 160 * time.Millisecond, Value: 0, Ease: ui.EaseOut},
			}, ui.KeyframeOptions{Run: *run})
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			err.Style(s.Translate(shake, 0))
		} else if o.Help != "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Help).Style(s.FontSize(t.Rem(0.85)))
		}
	})
}
