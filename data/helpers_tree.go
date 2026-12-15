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

// branch 是一行树：缩进、箭头、内容。
// decorate 在内容建好之前先拿到行本身，好把它标成拖动源或
// 落点；传 nil 就原样留着。open 是宿主已经摊开的那些路径的
// 集合。onFolded 汇报箭头的每一次转动：懒交出行的宿主必须在
// 折叠之后重新摊平，而只装配一次的视图自己永远不会得知
// 这个集合变了。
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
			// 箭头认的是集合本身，不是构建时取到的值：
			// 在别处被打开的 branch 照样会转自己的箭头。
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

// kids 按 open 的说法把 branch 的孩子折进来、摊出去。1.0 在摊出期间把
// 这一列留着，所以它离开时与回来时的高度都由过渡自己定：
// ui.Show 是在 open 头一回为真时才把它建出来的。
func kids(open func() bool, children func()) {
	ui.Show(open, func() {
		ui.Column().Key("kids").Style(style.Width(style.Fill), style.Overflow(style.Clip), folds).Children(children)
	})
}

// named 校验同层兄弟名称彼此不同，且不含“/”。
func named(component, label string, names []string) {
	seen := map[string]bool{}
	for _, n := range names {
		if n == "" || strings.Contains(n, "/") || seen[n] {
			panic(fmt.Sprintf("data: %s %q names need text, no /, and no twins", component, label))
		}
		seen[n] = true
	}
}

// chevron 是一支随 open 转过去的箭头。open 每帧重读一次，因为视图在
// 1.0 里只装配一次，不然转过的角度会停在起手那一下。
func chevron(open func() bool) {
	turn := float32(90)
	if ui.Untrack(ui.Current().Direction) == ui.RightToLeft {
		turn = -90
	}
	ui.Icon(icon.Must("chevron-right")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.TextColor(style.Palette.TextMuted)).
		Style(style.Rotate(ui.AnimateTo(func() float32 { return turn * unit(open()) }, ui.Snappy).Get))
}

// folds 是 branch 的孩子进场与退场带的那点弹跳：它们是从空处
// 塌出来的，而不是在折叠的边口上被切断。
var folds = style.Of(
	style.Enter(style.Collapse(true)),
	style.Exit(style.Collapse(true)),
	ui.Animate(&ui.Transition{Animation: ui.Bouncy, Size: true}),
)

// unfold 是详情落进来、又塌出去的那一套：它下面的行是移动而不是
// 跳，那正是 0.x 里带 Enter 与 Exit 的过渡做过的事。
// drop 是它起手悬在所在位置上方多高。
func unfold(drop float32) style.Attr {
	return style.Of(
		style.Enter(style.Y(-drop)),
		style.Exit(style.Collapse(true)),
		ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true, Size: true}),
	)
}

// scalar 给出一个 JSON 标量的文字与颜色。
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
