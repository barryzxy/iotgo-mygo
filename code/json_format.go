package code

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"io"
	"strings"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// JSONFormatOptions are the copy knobs of JSONFormat.
type JSONFormatOptions struct {
	Format, Minify, Valid, Invalid, Text string
	FormatError                          func(err error) string
}

// JSONFormat formats or minifies JSON; cue Success, Error.
func JSONFormat(label string, text *string, o JSONFormatOptions) (root, format, minify ui.Element) {
	c := ui.Current()
	if label == "" || text == nil {
		panic(fmt.Sprintf("code: JSONFormat %q needs a label and a bound text", label))
	}
	def(&o.Format, "Format")
	def(&o.Minify, "Minify")
	def(&o.Valid, "Valid")
	def(&o.Invalid, "Invalid")
	def(&o.Text, "JSON")
	if o.FormatError == nil {
		o.FormatError = func(err error) string { return "invalid JSON: " + err.Error() }
	}
	t := c.Theme()
	root = kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup).Label(label)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	bad := ui.Local(root, "bad", func() string { return "" })
	root.Children(func() {
		kit.CardHead("braces", label, func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			typography.Bytes(int64(len(*text))).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted))
			if json.Valid([]byte(*text)) {
				kit.Chip(o.Valid, s.Palette.Success)
			} else {
				kit.Chip(o.Invalid, s.Palette.Danger)
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3))).Children(func() {
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if ui.TextArea(text).Lines(4, 10).Label(o.Text).Style(s.Font("monospace"), s.Width(s.Fill)).Changed() {
				*bad = ""
				edited(root, "JSONFormat")
			}
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if *bad != "" {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(s.Palette.Danger.Alpha(0.08)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				ui.Row().Key("bad").Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.Danger.Alpha(0.08))).
					Transition(kit.Enter).Children(func() {
					ui.Icon(icon.Must("circle-x")).Size(theme.IconSizeSmallPx, theme.IconSizeSmallPx).Style(s.NoShrink(true), s.TextColor(s.Palette.Danger))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(*bad).Style(s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.Danger), s.Grow(1), s.MinWidth(0))
				})
			}
			// Keyed: the error row appearing must not move the actions.
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key("actions")
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(2))).Children(func() {
				format = action(o.Format, "wand-sparkles", true)
				minify = action(o.Minify, "fold-horizontal", false)
			})
		})
	})
	reshape := func(pretty bool) {
		var v any
		dec := json.NewDecoder(strings.NewReader(*text))
		dec.UseNumber()
		err := dec.Decode(&v)
		if err == nil {
			var extra any
			if dec.Decode(&extra) != io.EOF {
				err = fmt.Errorf("more than one JSON value")
			}
		}
		if err != nil {
			*bad = o.FormatError(err)
			root.SetChanged()
			sound.Play(sound.Error)
			kit.Log("JSONFormat", "invalid")
			return
		}
		var out bytes.Buffer
		src := []byte(strings.TrimSpace(*text))
		if pretty {
			err = json.Indent(&out, src, "", "  ")
		} else {
			err = json.Compact(&out, src)
		}
		if err != nil {
			panic(fmt.Sprintf("code: JSONFormat cannot reshape validated JSON: %v", err))
		}
		*text = out.String()
		*bad = ""
		root.SetChanged()
		sound.Play(sound.Success)
		kit.Log("JSONFormat", "reshaped", "pretty", pretty)
	}
	if format.Clicked() {
		reshape(true)
	}
	if minify.Clicked() {
		reshape(false)
	}
	return root, format, minify
}
