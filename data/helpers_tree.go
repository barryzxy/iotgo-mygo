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

// treeGeom 是一行画祖先引导线要的数，由行自己算好递进来：
// indent 是每深一层的缩进，slot 是箭头那一格的边长，left 是第一层竖线之前
// 已经垫掉的横向距离（列表行的内衬加行自己那道左内衬），mid 是一行的中线。
// full 是整行的高：行高定得下来的件（TreeView）填上它，线就能在绑定里换长短；
// 随行伸缩的件（Tree 没给 RowHeight 的那些行）填 0，那一头只能按装配那一刻定，
// 反正它的列在折叠时整个重建。
// 线与箭头必须共用同一套数：indent 与 slot 不同也行，因为线是按绝对坐标铺的，
// 量的就是「祖先行那一格箭头的中心」，不是「本行往回数几个缩进」。
type treeGeom struct{ indent, slot, left, mid, full float32 }

// x 报第 d 层那根竖线该落在哪：量到祖先那一格箭头的中心，本行的字与箭头都不会
// 压到线上，因为线只走缩进那一段。
func (g treeGeom) x(d int) float32 { return g.left + g.indent*float32(d) + g.slot/2 }

// treeGuides 铺一行往上每一层的祖先引导线：竖线走满整行，只有「这根枝到本行为止」
// 的那一段收到中线，再补一横接进本行箭头那一格。亮不亮看光标是不是走在同一枝下面，
// 所以墨色读在绑定里：行是布局那一轮建出来的，装配时读一次光标既是裸读，线也不会
// 随光标换枝而亮。线不进无障碍树，与表里那几根装饰线同口径。
//
// chain 是本行往上的祖先 key（长度即深度），holds(d) 说第 d 层这根线下面还有没有
// 同一枝的内容：有就走满整行，没有就在这行的中线收口，不然它会挂进下一段去。
// Tree 手里摊平的列能直接答这句话（紧跟本行那一层有多深），TreeView 交不出那一列——
// 行是内核按 key 建的，件只知道谁摊开着，所以同一个画法把「问哪一行」换成宿主给的
// 一个判断函数，两边共用这套线。
func treeGuides[K comparable](g treeGeom, chain []K, holds func(d int) bool, spot func() K, chainOf func(K) []K) {
	for d := range chain {
		ingk := func() style.Color {
			hot := chainOf(spot())
			if d < len(hot) && hot[d] == chain[d] {
				return style.Palette.Accent
			}
			return style.Palette.Border
		}
		ink := style.Dynamic(func() style.Attr { return style.Background(ingk()) })
		// ZIndex(-1) 是让线可以铺在行的任何孩子之前或之后：负值排在兄弟之下、仍盖住父件
		// 底色，箭头与字永远画在上面，两个件就不必再抢装配顺序；指针命中跟着一起排，
		// 线不会把落在它那一格上的点击吃掉。
		line := ui.Box().Style(style.Position(style.Absolute), style.Top(0), style.Left(g.x(d)),
			style.Width(1), style.ZIndex(-1), ink).AccessHidden(true)
		// 长短也得读在绑定里：TreeView 的行按 key 复用、折叠时不重建，把更深的一枝摊开
		// 之后，本行「还是不是这一枝的最后一行」换了，线要自己接下去。只有行的总高
		// 数得出来（full）才做得到——两个分支只换 Height，不换属性的种类，
		// 否则旧的 Height 会留在样式里跟新的 Bottom 打架。
		if g.full > 0 {
			line.Style(style.Dynamic(func() style.Attr {
				if holds(d) {
					return style.Height(g.full)
				}
				return style.Height(g.mid)
			}))
		} else if holds(d) {
			line.Style(style.Bottom(0))
		} else {
			line.Style(style.Height(g.mid))
		}
		if d < len(chain)-1 {
			continue
		}
		// 只有父亲那一层补一横：从竖线走到本行箭头那格的中心，正好是一个缩进位。
		ui.Box().Style(style.Position(style.Absolute), style.Left(g.x(d)), style.Top(g.mid),
			style.Height(1), style.Width(g.indent), style.ZIndex(-1), ink).AccessHidden(true)
	}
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
