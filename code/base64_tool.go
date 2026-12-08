package code

import (
	"encoding/base64"
	"fmt"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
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
	t := ui.Untrack(c.Theme)
	// 文本与方向都归宿主所有：文本用信号接输入框（Watch 回写 *text），
	// 方向用 live 镜像 *encode，宿主自己在别处改了也能被搬进来。
	textSig := ui.NewSignal(*text)
	ui.Watch(textSig.Get, func(v, _ string) {
		*text = v
	})
	encSig := live(func() bool { return *encode })
	// 结果由文本与方向共同决定，算成 memo：谁变都重算一次，视图只管画。
	type converted struct {
		Out string
		Err bool
	}
	out := ui.NewMemoFunc(func() converted {
		if encSig.Get() {
			return converted{Out: base64.StdEncoding.EncodeToString([]byte(textSig.Get()))}
		}
		b, err := base64.StdEncoding.DecodeString(textSig.Get())
		if err != nil {
			return converted{Err: true}
		}
		return converted{Out: string(b)}
	}, func(a, b converted) bool { return a == b })
	// 两个窗格的名字随方向互换，所以给的是读值而不是句子。
	from := func() string {
		if encSig.Get() {
			return o.YourText
		}
		return o.Base64
	}
	to := func() string {
		if encSig.Get() {
			return o.Base64
		}
		return o.YourText
	}
	root = kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup).Label(label)
	var enc, dec ui.Element
	root.Children(func() {
		kit.CardHead("binary", label, func() { enc, dec = pair(o.Encode, o.Decode, "lock", "lock-open", encSig.Get) })
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3))).Children(func() {
			captioned(from, func() {
				area := ui.TextArea(textSig).Lines(2, 5)
				area.Label(from).Style(s.Font("monospace"), s.Width(s.Fill))
				area.OnChange(func() { edited("Base64Tool") })
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
				typography.Bytes(func() int64 { return int64(len(textSig.Get())) }).Style(s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.TextMuted))
				// 箭头随方向翻半圈：动画值在组件级建一次，属性读它。
				turn := ui.AnimateTo(func() float32 { return unit(!encSig.Get()) }, ui.Snappy)
				ui.Icon(icon.Must("arrow-down")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted), s.Rotate(func() float32 { return 180 * turn.Get() }))
				typography.Bytes(func() int64 { return int64(len(out.Get().Out)) }).Style(s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.TextMuted))
			})
			fieldLabel(to)
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(1), t.Space(2), t.Space(3)), s.Background(s.Palette.
				Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
				Border), s.Radius(t.Radius)).Children(func() {
				ui.Show(func() bool { return out.Get().Err }, func() {
					ui.Icon(icon.Must("circle-x")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.NoShrink(true), s.TextColor(s.Palette.Danger))
					ui.Text(o.Invalid).Style(s.FontSize(t.Rem(0.85)), s.TextColor(s.Palette.Danger), s.Grow(1))
				})
				ui.Show(func() bool { return !out.Get().Err }, func() {
					ui.Text(func() string { return out.Get().Out }).Style(s.Font("monospace"), s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0)).ContentTransition(ui.ContentTransition{})
					// 复制读的是点击那一刻的结果，所以交的是读值而不是句子；
					// 点击归 CopyButton，再挂 OnClick 会把写剪贴板那一段顶掉。
					copy = button.CopyButton(o.Copy, func() string { return out.Get().Out }).Disabled(func() bool { return out.Get().Out == "" })
				})
			})
		})
	})
	flip := func(to bool, event string) {
		*encode = to
		encSig.Set(to)
		sound.Play(sound.Tick)
		kit.Log("Base64Tool", event)
	}
	enc.OnClick(func() {
		if !encSig.Peek() {
			flip(true, "encode")
		}
	})
	dec.OnClick(func() {
		if encSig.Peek() {
			flip(false, "decode")
		}
	})
	return root, copy
}
