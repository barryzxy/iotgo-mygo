// elevation.go 把投影 token 装到元素上。抬起来的面用「外阴影 + 内缘」两层：
// 外阴影给出它离开底面的距离，内缘那条 1 DIP 的暗（亮）边让边缘不至于糊掉。
package theme

import (
	"slices"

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

// ShadowsOf 返回某层在当前明暗下的投影层，从低到高。
// 返回值属于调用方：可以改，不会影响发布中的语言。
func ShadowsOf(c *ui.Context, layer Layer) []Shadow {
	dark := false
	if t := c.Theme(); t != nil {
		dark = t.Dark
	}
	return shadowsFor(snap().Elevation, layer, dark)
}

// Paint 把某层投影画到元素上，按从低到高的顺序叠加。
func Paint(el ui.Element, c *ui.Context, layer Layer) ui.Element {
	for _, sh := range ShadowsOf(c, layer) {
		if sh.Inset {
			el = el.InsetShadow(sh.X, sh.Y, sh.Blur, sh.Spread, sh.Color)
			continue
		}
		el = el.Shadow(sh.X, sh.Y, sh.Blur, sh.Spread, sh.Color)
	}
	return el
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
