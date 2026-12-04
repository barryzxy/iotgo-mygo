package components

// tooltip.go 只有一层薄薄的样式：提示的出现时机、跟随焦点、被菜单挤掉
// 这些麻烦事由 ui.TooltipBase 负责（它比主题的默认样子更懂锚点），
// 我们决定「长什么样」——反色面板、圆角、投影、最大宽度。

import (
	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/theme"
)

// TooltipProps 配置 Tooltip。
type TooltipProps struct {
	// MaxWidth 是提示内容换行前的宽度（DIP）；0 用 theme 默认的紧凑值。
	// 提示不该撑满窗口，所以默认就在两三行内说完。
	MaxWidth float32
	// Accent 用强调色而不是反色面板，适合「这是可点的」这种提示。
	Accent bool
}

// Tooltip 给 anchor 挂一段提示文字，返回 anchor 以便继续链式布局。
//
// text 为空时什么都不挂，方便宿主按状态决定要不要提示（例如「请先选择串口」）。
// 注意：已经用 .Tooltip() 设过文字的锚点不要再套这一层，一个锚点挂两条提示
// 会互相顶掉。图标按钮的无障碍名走 ButtonProps 的 label/tip，不在这里重复。
// 调用前需 c.Key 给予稳定身份。
func Tooltip(c *ui.Context, anchor ui.Element, text string, p TooltipProps) ui.Element {
	if text == "" {
		return anchor
	}
	maxWidth := p.MaxWidth
	if maxWidth <= 0 {
		maxWidth = theme.Scale(c, 260)
	}
	ui.TooltipBase(c, anchor, func(tip ui.Element) {
		pal := theme.Palette(c)
		bg, fg := pal.Inverse, pal.InverseFg
		if p.Accent {
			bg, fg = pal.Primary, pal.PrimaryFg
		}
		tip.Padding(theme.Space(c, 1.5), theme.Space(c, 2)).
			Radius(theme.Radius(c, theme.RadiusSm)).
			MaxWidth(maxWidth).
			Background(bg).TextColor(fg).
			FontWeight(500)
		theme.Paint(tip, c, theme.LayerTooltip)
		tip.Children(func() {
			ui.Text(c, text).FontSize(theme.FontSize(c, .85)).Grow(1).MinWidth(0)
		})
	})
	return anchor
}
