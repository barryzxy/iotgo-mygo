package code

import (
	"encoding/base64"
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Base64ToolOptions are the copy knobs of Base64Tool.
type Base64ToolOptions struct {
	Encode, Decode, Invalid string
	// YourText and Base64 name the two panes.
	YourText, Base64, Copy string
}

// Base64Tool encodes or decodes between two panes; cue Tick.
func Base64Tool(label string, text *string, encode *bool, o Base64ToolOptions) (root, copy ui.Element) {
	c := ui.Current()
	if label == "" || text == nil || encode == nil {
		panic(fmt.Sprintf("code: Base64Tool %q needs a label and bound values", label))
	}
	def(&o.Encode, "Encode")
	def(&o.Decode, "Decode")
	def(&o.Invalid, "invalid base64")
	def(&o.YourText, "Text")
	def(&o.Base64, "Base64")
	def(&o.Copy, "Copy")
	t := c.Theme()
	var out string
	var err error
	// convert reads the text after its input applied edits.
	convert := func() {
		err = nil
		if *encode {
			out = base64.StdEncoding.EncodeToString([]byte(*text))
			return
		}
		var b []byte
		b, err = base64.StdEncoding.DecodeString(*text)
		out = string(b)
	}
	from, to := o.YourText, o.Base64
	if !*encode {
		from, to = to, from
	}
	root = kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup).Label(label)
	var enc, dec ui.Element
	root.Children(func() {
		kit.CardHead("binary", label, func() { enc, dec = pair(o.Encode, o.Decode, "lock", "lock-open", *encode) })
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3))).Children(func() {
			captioned(from, func() {
				// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				ui.TextArea(text).Lines(2, 5).Label(from).Style(s.Font("monospace"), s.Width(s.Fill)).OnChange(func() {
					edited(root, "Base64Tool")
				})
			})
			convert()
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				typography.Bytes(int64(len(*text))).Style(s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.TextMuted))
				arrow := ui.Icon(icon.Must("arrow-down")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				arrow.Style(s.Rotate(180 * arrow.AnimateTo("turn", unit(!*encode), ui.Snappy)))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				typography.Bytes(int64(len(out))).Style(s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.TextMuted))
			})
			fieldLabel(to)
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(1), t.Space(2), t.Space(3)), s.Background(s.Palette.
				Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
				Border), s.Radius(t.Radius)).Children(func() {
				switch {
				case err != nil:
					ui.Icon(icon.Must("circle-x")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.NoShrink(true), s.TextColor(s.Palette.Danger))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Invalid).Style(s.FontSize(t.Rem(0.85)), s.TextColor(s.Palette.Danger), s.Grow(1))
				default:
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(out).Style(s.Font("monospace"), s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0)).ContentTransition(ui.ContentTransition{})
				}
				copy = button.CopyButton(o.Copy, out).Disabled(err != nil || out == "")
			})
		})
	})
	flip := func(to bool, event string) {
		*encode = to
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("Base64Tool", event)
	}
	switch {
	case enc.Clicked() && !*encode:
		flip(true, "encode")
	case dec.Clicked() && *encode:
		flip(false, "decode")
	}
	copy.OnClick(func() {
		kit.Log("Base64Tool", "copied", "bytes", len(out))
	})
	return root, copy
}
