package data

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// branch 是树行：indent，箭头，content. decorate 获取行
// itself 在构建 content 之前，将其作为拖动 source 或 mark 或
// 一滴target； nil 离开该行，因为它 is. open 是主机的设置
// paths folded out. onFolded 报告箭头的turn：主机
// 交出折叠处的行 lazily must 重新flatten，以及
// 通过 itself. 查看该集合的 change 中的 assembled 一次，从未查看过 learns
func branch(root ui.Element, component, expand, path string, depth int, kids bool, open *ui.Set[string],
	decorate func(ui.Element), onFolded func(path string, open bool), content func()) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1)), style.Align(style.Center), style.Padding(0, t.Space(1), 0, t.Space(1)+t.Space(4)*float32(depth)))
	if decorate != nil {
		decorate(row)
	}
	row.Children(func() {
		if !kids {
			ui.Box().Style(style.Width(t.Space(6)), style.Height(t.Space(6))).Style(style.NoShrink(true))
		} else {
			// 箭头的 state 是集合的，而不是构建时的值
			// 时间：branch打开了elsewhere仍然会自己转动arrow.
			folded := func() bool { return open.Has(path) }
			b := kit.Press(ui.ButtonBase().Label(expand).Style(style.Width(t.Space(6)), style.Height(t.Space(6))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius))).Expanded(folded)
			b.Children(func() { chevron(folded) })
			b.OnClick(func() {
				was := folded()
				toggle(open, path)
				root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log(component, "toggled", "depth", depth, "open", !was)
				if onFolded != nil {
					onFolded(path, !was)
				}
			})
		}
		content()
	})
}

// kids 将 branch 的 children 折叠成打开状态 says. 1.0 保持
// 列 alive 当它出来时，所以它离开的高度和 returns 到
// 是transition自己的：ui.Show构建它第一次打开是true.
func kids(open func() bool, children func()) {
	ui.Show(open, func() {
		ui.Column().Key("kids").Style(style.Width(style.Fill), style.Overflow(style.Clip), folds).Children(children)
	})
}

// named checks sibling 名称为distinct，不带“/”。
func named(component, label string, names []string) {
	seen := map[string]bool{}
	for _, n := range names {
		if n == "" || strings.Contains(n, "/") || seen[n] {
			panic(fmt.Sprintf("data: %s %q names need text, no /, and no twins", component, label))
		}
		seen[n] = true
	}
}

// chevron 是一个箭头 turning open. open 会再次读取每一帧，因为视图
// 在 1.0 中构建一次，turn 将在 started. 的位置 otherwise stay
func chevron(open func() bool) {
	turn := float32(90)
	if ui.Untrack(ui.Current().Direction) == ui.RightToLeft {
		turn = -90
	}
	ui.Icon(icon.Must("chevron-right")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.TextColor(style.Palette.TextMuted)).
		Style(style.Rotate(ui.AnimateTo(func() float32 { return turn * unit(open()) }, ui.Snappy).Get))
}

// 折叠是 bounce a branch 的 children arrive 和 leave ，其中：
// collapse 从 nothing 开始，而不是在折叠的 edge. 处被切断
var folds = style.Of(
	style.Enter(style.Collapse(true)),
	style.Exit(style.Collapse(true)),
	ui.Animate(&ui.Transition{Animation: ui.Bouncy, Size: true}),
)

// unfold 是详细信息 drops 输入和 collapses 输出的方式：其下方的行 move
// 而不是 jump，即 0.x transition 与 Enter 和 Exit named
// did. 落差是starts 高于place. 的高度
func unfold(drop float32) style.Attr {
	return style.Of(
		style.Enter(style.Y(-drop)),
		style.Exit(style.Collapse(true)),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true, Size: true}),
	)
}

// scalar 是 JSON scalar 的文本，color.
func scalar(t *ui.Theme, v any) (string, style.Color) {
	switch v := v.(type) {
	case string:
		return strconv.Quote(v), t.Success
	case float64:
		return strconv.FormatFloat(v, 'g', -1, 64), t.Accent
	case bool:
		return strconv.FormatBool(v), t.Warning
	case nil:
		return "null", t.TextMuted
	case map[string]any, []any:
		return "", t.TextMuted
	}
	panic(fmt.Sprintf("data: JSONTree cannot show %T", v))
}
