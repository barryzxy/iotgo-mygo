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
	t := ui.Untrack(c.Theme)
	root := ui.Box()
	root.Style(s.AlignSelf(s.Start))
	wasFull := ui.NewSignal[bool](utf8.RuneCountInString(*value) == length)
	focused := ui.NewSignal[bool](false)
	return root.Children(func() {
		sig_value := ptrString(value)
		in := ui.TextInput(sig_value)
		in.Label(label)
		in.Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill), s.Opacity(0))
		in.Key("field")
		if masked {
			in.Password(true)
		}
		in.OnFocus(func(on bool) { focused.Set(on) })
		wireChanged(root, in, func() {
			clean := strings.Map(func(r rune) rune {
				if unicode.IsDigit(r) {
					return r
				}
				return -1
			}, sig_value.Get())
			if utf8.RuneCountInString(clean) > length {
				clean = string([]rune(clean)[:length])
			}
			if clean != sig_value.Get() {
				sig_value.Set(clean)
				root.SetChanged()
			}
			full := utf8.RuneCountInString(sig_value.Peek()) == length
			if success && full && !wasFull.Peek() {
				sound.Play(sound.Success)
			}
			wasFull.Set(full)
		})
		ui.Row().Style(s.Gap(t.Space(2))).Children(func() {
			for i := range length {
				box := ui.Box()
				box.Key(i)
				box.Style(s.Width(t.Space(10)), s.Height(t.Space(10)))
				box.Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(s.Palette.Background))
				box.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color {
					if focused.Get() && i == min(len([]rune(sig_value.Get())), length-1) {
						return s.Palette.Accent
					}
					return s.Palette.Border
				}, ui.Snappy).Get)).Children(func() {
					// Each box shows its own digit, so it is redrawn whenever the
					// code under it changes; the view body would freeze the first.
					ui.Dynamic(func() {
						runes := []rune(sig_value.Get())
						if i >= len(runes) {
							return
						}
						text := string(runes[i])
						if masked {
							text = "•"
						}
						textElement := ui.Text(text).ContentTransition(ui.ContentTransition{})
						kit.Arrive(textElement, s.Transform{Scale: 0.5}, 0)
					})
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
