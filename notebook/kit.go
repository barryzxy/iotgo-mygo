package notebook

// 本文件是本包的「工具条脸等高」那一层：库件（button/display/feedback/appkit）
// 给每个件定了一张默认的脸，而一扇窗口里的二十颗图标按钮要等高、一个只有 18 DIP
// 的大纲列装不下 20 DIP 的方块。宿主那边同样的封装叫 ui_kit.go；本包把它收在自己
// 里面，因为需要这些形状的就只有笔记本这一扇窗口，摆进 appkit 反而替全库预设了
// 一种密度。名字去掉 app 前缀：在库里再叫 appButton 是自己叫自己。

import (
	"cmp"
	"slices"

	"github.com/barryzxy/iotgo-mygo/appkit"
	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/feedback"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// dash 是「没有那一个数」的占位，也是一句话被裁短时末尾的那三个点。
const dash = "—"

// themeOf 是拿不到主人时最后一手：读当前那一帧的主题。只在绘制轮次与事件回调里成立，
// 出了那里 ui.Current 直接 panic——本包的入口一律是 Book.themeFn（先看宿主接进来的那一份），
// 不要在绘制之外的那几条路上调它。
func themeOf() *ui.Theme {
	c := ui.Current()
	return ui.Untrack(c.Theme)
}

// iconVariant 是一枚裸图标按钮挤到什么程度。库给每个图标件同一张脸，剩下的旋钮只有
// 那一方格子的边长：工具条里一两颗取 iconPlain，一行二十颗取 iconCompact——同一张脸
// 缩一号，那一条才塞得进窗口。
type iconVariant uint8

const (
	iconPlain iconVariant = iota
	iconCompact
)

// iconBtn 是一颗只有图标的按钮。label 仍然是必给的可访问名：图标省的是文字占的宽度，
// 不是文字本身。
func iconBtn(iconName, label string, v iconVariant) ui.Element {
	return button.IconButton(label, iconName, button.IconButtonOptions{
		Flat:  true,
		Dense: v == iconCompact,
	})
}

// toggleBtn 是既是按钮又是开关的那一颗。库把亮态收在 Active 里，所以调用点不再传颜色
// ——颜色本来只想说「这一格开着」。
func toggleBtn(iconName, label string, on bool) ui.Element {
	return button.IconButton(label, iconName, button.IconButtonOptions{Flat: true, Active: on})
}

// foldBtn 是树里那一枚开合的三角。它不走 iconBtn：那颗最小的脸是 Space(5)（二十 DIP），
// 摆在只有一百八十 DIP 宽的大纲列里会把标题挤成两三个字，而它只负责折叠这一层，
// 不需要与工具条共用一张脸。
func foldBtn(iconName, label string) ui.Element {
	return button.IconButton(label, iconName, button.IconButtonOptions{Flat: true, Size: 18})
}

// textBtn 是一颗带字的按钮。不叫 btn：宿主那两千行里到处是 btn := appIconButton(...) 这种
// 局部变量，工具件与它同名就会在调用点被自己的变量遮蔽。
func textBtn(label string, variant button.ButtonVariant) ui.Element {
	return button.Button(label, button.ButtonOptions{Variant: variant})
}

// segmented 画一排互斥的按钮：选中那颗 Solid，其余 Ghost。它在调用点那一行里画自己那几颗，
// 不另起一行——那一排常与别的件同坐（范围那一挡右边还挂着一个机器名）。
//
// 不借 appkit 的分段件：那一个带着重排动画，读的是上一帧的元素句柄，而这里要的是「整排会
// 因为一个条件而有无」的那一种（认不出机器就不画），拆掉它的那一帧会读到过期的那一个。
// 按钮自身不给 key，key 交给外面那一行——库按钮的交互态在构造期解析。
//
// 只在索引真的挪了时才汇报 onPick：在同一颗上再点一次不该留下一笔空的变更记录。
func segmented(sel *int, onPick func(), labels ...string) {
	for i, one := range labels {
		variant := button.ButtonGhost
		if *sel == i {
			variant = button.ButtonSolid
		}
		btn := textBtn(one, variant)
		btn.OnClick(func() {
			if *sel == i {
				return
			}
			*sel = i
			if onPick != nil {
				onPick()
			}
		})
	}
}

// labeledBtn 是弹窗底部的写法：保留文字，前面叠一个和动作对应的 glyph。库的 Button
// 直接收 kebab 图标名，所以这里不再自绘 Children；Shrink(0) 是它坐在工具条里不被挤扁
// 的那一道——库给的是 AlignSelf(Start)，不管横向收缩。
func labeledBtn(iconName, label string, variant button.ButtonVariant) ui.Element {
	return button.Button(label, button.ButtonOptions{Variant: variant, Icon: iconName}).Style(style.Shrink(0))
}

// badge 是一枚状态小牌。居中是它替每个调用点做掉的那件事：牌坐在行里，行的
// align-items 未必是 center，而它自己不知道该跟谁对齐。
func badge(text string, options display.BadgeOptions) ui.Element {
	return display.Badge(text, options).Style(style.AlignSelf(style.Center)).Style(style.Shrink(0))
}

// warnLine 是那一句「这一库现在有点毛病」：写失败、文件不见了、太宽没接进来，
// 在人那里是同一种「我的字怎么样了」，所以只占一行、只说一次（见 Book.sayWarn）。
// 颜色走主题的 Danger 而不是自派一支：它得跟着明暗与高对比度走。
func warnLine(text string) ui.Element {
	if text == "" {
		return ui.Box().Style(style.Shrink(0))
	}
	return ui.Text(text).Style(style.FontSize(11.5), style.TextColor(style.Palette.Danger), style.NoShrink(true))
}

// emptyProps 是一句空态：为什么是空的，以及能动的那一句。page 说它要吃满剩余高度
// （整扇窗口空着）还是只占自己那一段（一列里没东西）。
type emptyProps struct {
	icon  string
	title string
	desc  string
	page  bool
}

// empty 是空态。库拿标题当整块内容的无障碍名，空着当场 panic；而两句话都是页面在
// 分支里算出来的，空一句是一处写漏，崩一扇窗口不如说一句「—」。
func empty(p emptyProps) ui.Element {
	root, _ := feedback.EmptyState(cmp.Or(p.icon, "inbox"), cmp.Or(p.title, dash), p.desc, "")
	if p.page {
		return root.Style(style.Grow(1)).Style(style.MinHeight(0))
	}
	return root.Style(style.Margin(24, 0, 24, 0))
}

// chooseFixed 是一个定宽的下拉。宽度是必给的：在横向行里让它 Grow(1) 会把下拉撑到
// 几百像素，而这一排按钮的高度与脸得齐。
func chooseFixed[T comparable](label string, width float32, selected *T, values []T, text func(T) string, changed ...func()) ui.Element {
	values, ok := chooseReady(selected, values, text)
	if !ok {
		return chooseVoid(label)
	}
	return appkit.ChooseFixed("choose-"+label, label, width, selected, values, text,
		fired[T](first(changed)), appkit.ChooseOptions{})
}

// chooseReady 把选项洗干净：没有文字的丢掉，同名的只留一项（要留的是当前选中那一项，
// 否则框里显示的文字会指向另一条记录）。一个都剩不下就返回 false，让调用点摆空位而不是
// 把空列表交给库件——它对空列表会 panic（它的身份与文字都要从选项里来）。
func chooseReady[T comparable](selected *T, values []T, text func(T) string) ([]T, bool) {
	seen := make(map[string]int, len(values))
	kept := make([]T, 0, len(values))
	for _, one := range values {
		n := text(one)
		if n == "" {
			continue
		}
		if at, dup := seen[n]; dup {
			if one == *selected {
				kept[at] = one
			}
			continue
		}
		seen[n] = len(kept)
		kept = append(kept, one)
	}
	return kept, len(kept) > 0
}

// chooseVoid 是一排没有可选项的下拉留下的空位：行还是那一行高，但什么都不接。
func chooseVoid(label string) ui.Element {
	return ui.Box().Key("choose-void-" + label).Style(style.Shrink(0))
}

// fired 把「值变了」那句回调接到库件的 onChange 上：先 Flush 让这一帧把新值画上去，
// 再跑宿主要做的事（落盘、重算索引）。没给回调就返回 nil，控件自己记状态。
func fired[T comparable](changed func()) func(T) {
	if changed == nil {
		return nil
	}
	return func(T) {
		ui.Flush()
		changed()
	}
}

func first(fs []func()) func() {
	if len(fs) == 0 {
		return nil
	}
	return fs[0]
}

// containsStr 是给标签名单那几处的小 helper：slices.Contains 要对切片直接可用，
// 而调用点手上常有 nil 的一份——那是「没有标签」，不是「含空串」。
func containsStr(hay []string, needle string) bool { return slices.Contains(hay, needle) }
