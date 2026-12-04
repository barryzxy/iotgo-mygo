// Package lucide 提供内置的 Lucide 图标，全部返回 *ui.SVG，供 ui.Icon 直接绘制。
//
// 图标是 24×24、stroke="currentColor" 的矢量：颜色跟随所在元素的 TextColor，
// 尺寸由放置它的 ui.Icon(c, svg) 决定，无需为每个尺寸另出位图。
//
// 图标数据 vendored 自 lucide-static（ISC），生成形态参考 lobe-mygo（ISC）；
// 本包只用原生 github.com/egoist/mygo/ui 解析，不依赖任何第三方 UI 库。
// 同一 kebab 名只解析一次并缓存，返回的 *ui.SVG 可跨帧、跨窗口安全复用。
package lucide

import (
	"sync"

	"github.com/egoist/mygo/ui"
)

// svgOpen 是 Lucide 官方标准外壳：24×24 viewBox、currentColor 描边、圆角端点，
// 与 iconify/lucide 一致，使描边颜色随主题 TextColor 变化。
const (
	svgOpen  = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">`
	svgClose = `</svg>`
)

var (
	mu    sync.Mutex
	cache = map[string]*ui.SVG{}
)

// load 用 kebab 名缓存解析结果，避免每帧重复解析同一段 path。
// 返回的 *ui.SVG 是不可变共享值，可安全在多个 ui.Icon 中复用。
func load(name, shapes string) *ui.SVG {
	mu.Lock()
	defer mu.Unlock()
	if svg, ok := cache[name]; ok {
		return svg
	}
	svg := ui.MustParseSVG([]byte(svgOpen + shapes + svgClose))
	cache[name] = svg
	return svg
}
