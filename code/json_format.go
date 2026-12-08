package code

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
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
	t := ui.Untrack(c.Theme)
	root = kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup).Label(label)
	// 文本归宿主：输入框绑信号，Watch 把每次编辑搬回 *text。
	textSig := ui.NewSignal(*text)
	ui.Watch(textSig.Get, func(v, _ string) { *text = v })
	bad := ui.NewSignal("")
	root.Children(func() {
		kit.CardHead("braces", label, func() {
			typography.Bytes(func() int64 { return int64(len(textSig.Get())) }).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted))
			ui.Show(func() bool { return json.Valid([]byte(textSig.Get())) }, func() {
				kit.Chip(o.Valid, s.Palette.Success)
			}, func() {
				kit.Chip(o.Invalid, s.Palette.Danger)
			})
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3))).Children(func() {
			ed := ui.TextArea(textSig).Lines(4, 10)
			ed.Label(o.Text).Style(s.Font("monospace"), s.Width(s.Fill))
			ed.OnChange(func() {
				bad.Set("")
				edited("JSONFormat")
			})
			// 错误行只在解析失败时出现，用 Show 而不是装配时的 if。
			ui.Show(func() bool { return bad.Get() != "" }, func() {
				ui.Row().Key("bad").Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.Danger.Alpha(0.08)), kit.Enter).Children(func() {
					ui.Icon(icon.Must("circle-x")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.NoShrink(true), s.TextColor(s.Palette.Danger))
					ui.Text(bad.Get).Style(s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.Danger), s.Grow(1), s.MinWidth(0))
				})
			})
			ui.Row().Style(s.Gap(t.Space(2))).Children(func() {
				format = action(o.Format, "wand-sparkles", true)
				minify = action(o.Minify, "fold-horizontal", false)
			}).Key("actions")
		})
	})
	reshape := func(pretty bool) {
		src := []byte(strings.TrimSpace(textSig.Peek()))
		var v any
		dec := json.NewDecoder(bytes.NewReader(src))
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
			sound.Play(sound.Error)
			kit.Log("JSONFormat", "invalid")
			return
		}
		var out bytes.Buffer
		if pretty {
			err = json.Indent(&out, src, "", "  ")
		} else {
			err = json.Compact(&out, src)
		}
		if err != nil {
			panic(fmt.Sprintf("code: JSONFormat cannot reshape validated JSON: %v", err))
		}
		// 写宿主的同时写信号：文本域下一帧就显示新内容。
		*text = out.String()
		textSig.Set(*text)
		bad.Set("")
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
