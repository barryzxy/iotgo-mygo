package input

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// codeInput is the shared boxed one-time-code input.
func codeInput(label string, value *string, length int, masked, success bool) ui.Element {
	c := ui.Current()
	if value == nil || length <= 0 || length > 12 {
		panic("input: code input needs a value and 1-12 boxes")
	}
	t := c.Theme()
	root := ui.Box().Style(s.AlignSelf(s.Start))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	wasFull := ui.Local(root, "full", func() bool { return utf8.RuneCountInString(*value) == length })
	return root.Children(func() {
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("field")
		in := ui.TextInput(value).Label(label).Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill), s.Opacity(0))
		if masked {
			in.Password()
		}
		changedNow := changed(root, in)
		if changedNow {
			clean := strings.Map(func(r rune) rune {
				if unicode.IsDigit(r) {
					return r
				}
				return -1
			}, *value)
			if utf8.RuneCountInString(clean) > length {
				clean = string([]rune(clean)[:length])
			}
			if clean != *value {
				*value = clean
				root.SetChanged()
			}
		}
		full := utf8.RuneCountInString(*value) == length
		if success && changedNow && full && !*wasFull {
			sound.Play(sound.Success)
		}
		*wasFull = full
		runes := []rune(*value)
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(2))).Children(func() {
			for i := range length {
				box := ui.Box().Key(i).Size(t.Space(10), t.Space(10)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(s.Palette.Background))
				border := s.Palette.Border
				if in.Focused() && i == min(len(runes), length-1) {
					border = s.Palette.Accent
				}
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				box.Border(1, box.AnimateColor("border", border, ui.Snappy)).Children(func() {
					// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
					if i < len(runes) {
						text := string(runes[i])
						if masked {
							text = "•"
						}
						textElement := ui.Text(text).ContentTransition(ui.ContentTransition{})
						// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
						kit.Arrive(textElement, s.Transform{Scale: 0.5}, 0)
					}
				})
			}
		})
	})
}

// OTPInputOptions tune an OTPInput.
type OTPInputOptions struct {
	// Label names the hidden input.
	Label string
}

// OTPInput is n digit boxes with paste and completion cues.
func OTPInput(value *string, length int, o OTPInputOptions) ui.Element {
	if o.Label == "" {
		o.Label = "One-time code"
	}
	return codeInput(o.Label, value, length, false, true)
}
