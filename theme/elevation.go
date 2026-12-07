// elevation.go 把投影 token 装到元素上。抬起来的面用「外阴影 + 内缘」两层：
// 外阴影给出它离开底面的距离，内缘那条 1 DIP 的暗（亮）边让边缘不至于糊掉。
package theme

import (
	"slices"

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
	if t := c.Theme(); t != nil {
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

// Paint 把某层投影画到元素上，按从低到高的顺序叠加。
// 1.0 把阴影收成一个 s.Shadow 属性，一层层链式调用反而会被后写的盖掉，
// 所以先把 token 列表换成 []s.BoxShadow 再一次装上。
// TODO(mygo 1.0): ShadowsOf 读的是装配那一轮的语言快照，切明暗不会重画；
// 需要跟随的元素应传 s.Shadow(func() []s.BoxShadow { … })。
func Paint(el ui.Element, layer Layer) ui.Element {
	list := ShadowsOf(layer)
	if len(list) == 0 {
		return el
	}
	boxes := make([]s.BoxShadow, 0, len(list))
	for _, sh := range list {
		boxes = append(boxes, s.BoxShadow{
			X: sh.X, Y: sh.Y, Blur: sh.Blur, Spread: sh.Spread,
			Color: sh.Color, Inset: sh.Inset,
		})
	}
	return el.Style(s.Shadow(boxes))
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
