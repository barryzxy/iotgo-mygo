package data

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// unique checks items 非空且 distinct.
func unique(component, label string, items []string) {
	seen := map[string]bool{}
	for _, it := range items {
		if it == "" || seen[it] {
			panic(fmt.Sprintf("data: %s %q items need distinct text", component, label))
		}
		seen[it] = true
	}
}

// move puts 行之前的行 to.
func move(items []string, rows []int, to int) []string {
	picked, rest, k := []string{}, []string{}, to
	for i, it := range items {
		if slices.Contains(rows, i) {
			picked = append(picked, it)
			if i < to {
				k--
			}
		} else {
			rest = append(rest, it)
		}
	}
	return slices.Concat(rest[:k], picked, rest[k:])
}

// ruleCopy 给一行规则的各部分命名。
type ruleCopy struct{ field, op, value, remove string }

// ruleRow 编辑一条规则，并把发生了什么告诉调用方：1.0 的 handler 就运行调用方
// 的代码，所以一行报告的是「改了」或「删了」，而不是回一个 bool
// 让调用方事后去读。
func ruleRow(fields, ops []string, r *Rule, n int, say ruleCopy, edited, removed func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
		// 一处选择报告它做出的选择：它同时写入的那枚指针要过一个 tick 才落地，
		// 所以这一行先把它被告知的新值写下去，
		// 再告诉调用方规则变了。
		pick := func(label string, options []string, into *string) {
			choice.Select(label, choice.SelectOptions[string]{Items: options, Selected: into, Changed: func(v string) {
				*into = v
				edited()
			}})
		}
		pick(fmt.Sprintf(say.field, n), fields, &r.Field)
		pick(fmt.Sprintf(say.op, n), ops, &r.Op)
		value := bind(&r.Value)
		ui.TextInput(value).Label(fmt.Sprintf(say.value, n)).Style(style.Grow(1)).OnChange(func() {
			// 字段的信号已经存着刚敲进去的内容；它镜像的那枚指针要过一个 tick
			// 才落地。
			r.Value = value.Get()
			edited()
		})
		name := fmt.Sprintf(say.remove, n)
		b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(style.Width(t.Space(8)), style.Height(t.Space(8))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius)))
		bHot := kit.
			Hover(b)

		b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return style.Palette.SurfaceHover.Alpha(unit(bHot.Get())) }, ui.Snappy).Get)).Children(func() {
			ui.Icon(icon.Must("x")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.TextColor(style.Palette.TextMuted))
		})
		b.OnClick(removed)
	})
}

// rules 校验规则用的是递过来的那些字段与运算符。
func rules(component, label string, fields, ops []string, rs []Rule) {
	if len(fields) == 0 || len(ops) == 0 {
		panic(fmt.Sprintf("data: %s %q needs fields and operators", component, label))
	}
	unique(component, label, fields)
	unique(component, label, ops)
	for _, r := range rs {
		if !slices.Contains(fields, r.Field) || !slices.Contains(ops, r.Op) {
			panic(fmt.Sprintf("data: %s %q rules need an offered field and operator", component, label))
		}
	}
}

// marked 把 query 里的词在 s 中高亮出来。
func marked(t *ui.Theme, s, query string) []ui.Span {
	low := []rune(s)
	for i, r := range low {
		low[i] = unicode.ToLower(r)
	}
	hit := make([]bool, len(low))
	for _, w := range strings.Fields(query) {
		wr := []rune(w)
		for i, r := range wr {
			wr[i] = unicode.ToLower(r)
		}
		for i := 0; i+len(wr) <= len(low); i++ {
			if slices.Equal(low[i:i+len(wr)], wr) {
				for k := i; k < i+len(wr); k++ {
					hit[k] = true
				}
			}
		}
	}
	rs := []rune(s)
	var spans []ui.Span
	for i := 0; i < len(rs); {
		j := i
		for j < len(rs) && hit[j] == hit[i] {
			j++
		}
		sp := ui.Span{Text: string(rs[i:j])}
		if hit[i] {
			// A span carries 在 1.0 中其 look 为 style attributes：
			// 0.x 字段 set. 的 highlight、weight 和 rounding
			sp.Style = style.Of(style.Background(t.Warning.Alpha(0.3)), style.FontWeight(600), style.Radius(t.Space(0.5)))
		}
		spans = append(spans, sp)
		i = j
	}
	return spans
}

// pill是smallghostbutton； caller cues. 点击运行：1.0
// 单击 handler 是 caller 的 code，因此 button tells 而不是
// answering它是什么saw.
func pill(label string, on func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Key(label).Label(label).Style(style.Padding(t.Space(1), t.Space(2.5)), style.Radius(t.Radius)))
	bHot := kit.
		Hover(b)

	b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return style.Palette.SurfaceHover.Alpha(unit(bHot.Get())) }, ui.Snappy).Get)).Style(style.TextColor(style.Palette.Accent)).
		Children(func() {
			ui.Text(label).Style(style.FontSize(t.Rem(0.85)))
		})
	if on != nil {
		b.OnClick(on)
	}
	return b
}

// actionsValid checks actions 有 labels 和 known icons.
func actionsValid(component string, actions []Action) {
	if len(actions) == 0 {
		panic(fmt.Sprintf("data: %s needs actions", component))
	}
	for _, a := range actions {
		if a.Label == "" {
			panic(fmt.Sprintf("data: %s actions need labels", component))
		}
		icon.Must(a.Icon)
	}
}

// settle 是一行被重排后滑向新位置的那段滑行。1.0 的列表自己会挪动带 key 的行
// （MoveAnimation），所以会重排的列表把这个交给自己那份 MoveAnimation，
// 而不是手工去移行。
var settle = ui.Snappy

// menu 在触发钮 b 下面开合一叠动作面板。open 是宿主的标志；
// 弹层自己掌管退场，所以从外面点一下、或按 Escape 的关闭，
// 都经由那颗按钮写的同一支信号传回来。
//
// shown 是调用方用 host(open) 镜像好的那一路信号，不在这里再造一份：件里的底色
// 读数与 PopoverBase 必须读同一个源，否则弹层开了、按钮的亮态还跟着旧值。
func menu(root, b ui.Element, component, label string, actions []Action, shown *ui.Signal[bool], pick func(i int)) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	if shown == nil {
		panic("data: menu needs the mirrored open state")
	}
	kit.TrackOpen(shown)
	ui.Watch(shown.Get, func(v, was bool) {
		if was && !v {
			root.SetChanged()
			kit.Log(component, "dismissed")
		}
	})
	b.OnClick(func() {
		// 写信号而不是写指针：host 的 Watch 会把值落回宿主的 *open，两边始终同一个数。
		next := !shown.Peek()
		shown.Set(next)
		root.SetChanged()
		if next {
			sound.Play(sound.Open)
		}
		kit.Log(component, "toggled", "open", next)
	})
	ui.PopoverBase(b, shown, func(panel ui.Element) {
		panel.Style(style.Margin(t.Space(1), 0, 0, 0)).Style(style.Width(t.Space(48))).Style(style.Padding(t.Space(1))).Style(style.Radius(t.Radius)).Style(style.Background(style.Palette.Background)).Style(style.BorderWidth(1), style.BorderColor(style.Palette.Border)).Style(style.Shadow(style.BoxShadow{X: 0, Y: t.Space(2), Blur: t.Space(6), Spread: 0, Color: kit.Shade(0.16)})).Style(style.Origin(1, 0)).Role(ui.RoleMenu).Label(label)
		kit.Arrive(panel, style.Transform{Scale: 0.95}, 0)
		ui.Column().Style(style.Width(style.Fill)).FocusGroup(ui.Vertical).Children(func() {
			for i, a := range actions {
				item := kit.Press(ui.ButtonBase().Label(a.Label).Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(t.Space(1.5), t.Space(2.5)), style.Radius(t.Radius))).Key(i)
				itemHot := kit.
					Hover(item)

				item.Style(style.Background(ui.AnimateColorTo(func() style.Color { return style.Palette.SurfaceHover.Alpha(unit(itemHot.Get())) }, ui.Snappy).Get)).Children(func() {
					ui.Icon(icon.Must(a.Icon)).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx))
					ui.Text(a.Label)
				})
				item.OnClick(func() {
					shown.Set(false)
					root.SetChanged()
					pick(i)
				})
			}
		})
	})
}
