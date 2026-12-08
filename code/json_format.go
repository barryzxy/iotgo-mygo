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
	bad := ui.NewSignal[string]("")
	root.Children(func() {
		kit.CardHead("braces", label, func() {
			typography.Bytes(int64(len(*text))).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted))
			if json.Valid([]byte(*text)) {
				kit.Chip(o.Valid, s.Palette.Success)
			} else {
				kit.Chip(o.Invalid, s.Palette.Danger)
			}
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3))).Children(func() {
			ui.TextArea(text).Lines(4, 10).Label(o.Text).Style(s.Font("monospace"), s.Width(s.Fill)).OnChange(func() {
				bad.Set("")
				edited(root, "JSONFormat")
			})
			if bad.Peek() != "" {
				ui.Row().Key("bad").Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.Danger.Alpha(0.08))).
					Transition(kit.Enter).Children(func() {
					ui.Icon(icon.Must("circle-x")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.NoShrink(true), s.TextColor(s.Palette.Danger))
					ui.Text(bad.Peek()).Style(s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.Danger), s.Grow(1), s.MinWidth(0))
				})
			}
			ui.Row().Style(s.Gap(t.Space(2))).Children(func() {
				format = action(o.Format, "wand-sparkles", true)
				minify = action(o.Minify, "fold-horizontal", false)
			}).Key("actions")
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
			bad.Set(o.FormatError(err))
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
		bad.Set("")
		root.SetChanged()
		sound.Play(sound.Success)
		kit.Log("JSONFormat", "reshaped", "pretty", pretty)
	}
	format.OnClick(func() {
		reshape(true)
	})
	minify.OnClick(func() {
		reshape(false)
	})
	return root, format, minify
}
