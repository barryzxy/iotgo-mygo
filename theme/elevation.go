// elevation.go 把投影 token 装到元素上。抬起来的面用「外阴影 + 内缘」两层：
// 外阴影给出它离开底面的距离，内缘那条 1 DIP 的暗（亮）边让边缘不至于糊掉。
package theme

import (
	"slices"
	"sync/atomic"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Layer 是要画哪一层的投影。
type Layer uint8

const (
	// LayerCard 是卡片与静态面，LayerField 是描边控件，
	// LayerOverlay 是浮层、弹窗与抽屉，LayerTooltip 是气泡，
	// LayerPanel 是拖拽面板与侧栏这类较大的浮动块。
	LayerCard Layer = iota
	LayerField
	LayerOverlay
	LayerTooltip
	LayerPanel
)

// Material 是表面材质档。零值 MaterialElevated 保持现有浮起表现。
type Material uint8

const (
	// MaterialElevated 用外投影表达层级。
	MaterialElevated Material = iota
	// MaterialFlat 去掉外投影，靠描边与内缘区分面。
	MaterialFlat
)

// IsFlat 报告发布中的语言是否平面材质（组件可据此改画描边）。
func IsFlat() bool { return snap().Effects.Material == MaterialFlat }

// ShadowsOf 返回某层在当前明暗下的投影层，从低到高。
// 返回值属于调用方：可以改，不会影响发布中的语言。
func ShadowsOf(layer Layer) []Shadow {
	c := ui.Current()
	dark := false
	if t := ui.Untrack(c.Theme); t != nil {
		dark = t.Dark
	}
	list := shadowsFor(snap().Elevation, layer, dark)
	if snap().Effects.Material == MaterialFlat {
		list = onlyInset(list)
	}
	return list
}

// onlyInset 丢掉外投影、保留内缘：平面材质靠描边而不是抬升。
func onlyInset(sh []Shadow) []Shadow {
	out := make([]Shadow, 0, len(sh))
	for _, item := range sh {
		if item.Inset {
			out = append(out, item)
		}
	}
	return out
}

// castEntry 是某层某明暗已经建好的投影属性，连着它属于哪一份语言一起记。
// 命中的判据是语言指针：Use 发布时把整份语言连同投影层都深拷贝了一份
// （language.clone），旧的那份不会再被人改，所以指针相同就可以断定表未变。
//
// 连同 boxes 一起存着不是为了重建，是为了让本包的测试能核对「深色那一格装的
// 确实是深色的墨」：s.Attr 里只有一个指向链表的指针，每次新建的地址都不一样，
// 拿它比「两个模式交回了同一个东西」是白比的——错了也不红。
type castEntry struct {
	lang  *Language
	attr  s.Attr
	boxes []s.BoxShadow
}

// casts 按层号与明暗各存一份。层号上限就是 LayerPanel：越界的层号归到
// LayerCard（shadowsFor 的 default 走的也是它），否则一个野数字就占一次重建。
var casts [LayerPanel + 1][2]atomic.Pointer[castEntry]

// Cast 返回某层投影的属性，可以直接交给 Element.Style，不必自己把 token 列表
// 换成 []s.BoxShadow：
//
//	panel.Style(s.Radius(t.Radius), theme.Cast(theme.LayerOverlay))
//
// 为什么需要它：s.Shadow 收多于一层的列表时把值按指针存着，每调一次就新建一次
// 链表（style 自己的文档就写着「share them as package variables」），而本库
// 的库盘上有一百多处投影要装。这里的表把「一份语言 × 一层 × 明暗」的转换只
// 做一次，此后零分配——它不新建 s.Attr，而是把先前那一个复制回来（Attr 是个
// 32 字节的值，里面的链表只读不改）。
//
// 它读的是调用那一手的当前明暗与发布中的语言，交回的是算好的值而不是 token：
// 换明暗或换语言要把用到它的那一块重画一轮（接 shell 的窗口由 Theme 钩子代劳）。
func Cast(layer Layer) s.Attr {
	c := ui.Current()
	dark := false
	if t := ui.Untrack(c.Theme); t != nil {
		dark = t.Dark
	}
	side := 0
	if dark {
		side = 1
	}
	idx := int(layer)
	if idx > int(LayerPanel) {
		idx = int(LayerCard)
	}
	lang := snap()
	e := casts[idx][side].Load()
	if e != nil && e.lang == lang {
		return e.attr
	}
	// 两个人同时算也不紧：谁先存进谁的那份，后写的被顶回去重读那一份。attr
	// 里存的链表从头到尾没人改，所以两份等价而只留一份也不会让错乱。
	ent := &castEntry{lang: lang}
	ent.attr, ent.boxes = attrFor(*lang, Layer(idx), dark)
	if casts[idx][side].CompareAndSwap(e, ent) {
		return ent.attr
	}
	return casts[idx][side].Load().attr
}

// attrFor 把某层某明暗的 token 列表转成一个投影属性，连同它编码了哪几条一起交回。
// 空列表交回零值属性：它什么都不设，与「没调用过 Cast」同义，不会把一个零
// BoxShadow 当作指令画上去。
func attrFor(lang Language, layer Layer, dark bool) (s.Attr, []s.BoxShadow) {
	list := shadowsFor(lang.Elevation, layer, dark)
	if lang.Effects.Material == MaterialFlat {
		list = onlyInset(list)
	}
	if len(list) == 0 {
		return s.Attr{}, nil
	}
	boxes := make([]s.BoxShadow, len(list))
	for i, sh := range list {
		boxes[i] = s.BoxShadow{
			X: sh.X, Y: sh.Y, Blur: sh.Blur, Spread: sh.Spread,
			Color: sh.Color, Inset: sh.Inset,
		}
	}
	return s.Shadow(boxes), boxes
}

// Paint 把某层投影画到元素上，按从低到高的顺序叠加。
// 1.0 把阴影收成一个 s.Shadow 属性，一层层链式调用反而会被后写的盖掉，
// 所以先把 token 列表换成 []s.BoxShadow 再一次装上。属性本身由 Cast 记忆化，
// 本节只负责往元素上贴。需要跟随的元素应传 s.Shadow(func() []s.BoxShadow { … })。
func Paint(el ui.Element, layer Layer) ui.Element {
	return el.Style(Cast(layer))
}

func shadowsFor(e Elevation, layer Layer, dark bool) []Shadow {
	var s Shadows
	switch layer {
	case LayerField:
		s = e.Field
	case LayerOverlay:
		s = e.Overlay
	case LayerTooltip:
		s = e.Tooltip
	case LayerPanel:
		s = e.Panel
	default:
		s = e.Resting
	}
	if dark {
		return slices.Clone(s.Dark)
	}
	return slices.Clone(s.Light)
}
