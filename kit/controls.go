// Package kit 提供不含业务状态的 MyGo / Onevra 通用组件封装。
//
// 文案由宿主翻译后传入，空的交互名称视为调用错误；参数类型由 Go 静态检查。
// 返回元素只在当前构建轮有效。值控件前使用 c.Key，按钮以父容器的 Key 保持身份。
package kit

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/oneo-me/onevra/source/components"

	"iotgo-mygo/tabsx"
)

// requireLabel 防止图标按钮等交互控件失去可访问名称。
func requireLabel(label string) {
	if strings.TrimSpace(label) == "" {
		panic("kit: label must not be empty")
	}
}

// Button 保持 Onevra 原生按钮的事件和主题，只要求显式的可访问名称。
// 在父容器上设置稳定 Key，不要在返回后给按钮重新设置 Key。
func Button(c *ui.Context, label string, variant components.ButtonVariant) ui.Element {
	requireLabel(label)
	return components.Button(c, label, variant).Label(label)
}

// BusyButton 在任务执行时禁用重复提交，名称在忙闲切换中保持一致。
// 它只展示状态，不管理任务；宿主仍须在业务入口防止重复执行。
func BusyButton(c *ui.Context, label string, variant components.ButtonVariant, busy bool) ui.Element {
	requireLabel(label)
	if !busy {
		return Button(c, label, variant)
	}
	b := components.Button(c, "", variant).Label(label).Disabled(true).Gap(c.Theme().Space(1.5)).Shrink(0)
	b.Children(func() {
		size := c.Theme().Space(3.5)
		components.Spinner(c, components.SpinnerSpokes).Size(size, size).Label(label)
		components.Text(c, label).SingleLine().Shrink(0)
	})
	return b
}

// IconButton 用 ButtonGhost + Icon + Tooltip 安全实现图标按钮，
// 避免 IconButtonPlain/Compact 的 Draw 回调在后续帧重放时访问过期句柄。
// 颜色、禁用等按需通过返回元素链式设置；compact 用于密集工具条。
func IconButton(c *ui.Context, icon *ui.SVG, label string, compact bool) ui.Element {
	requireLabel(label)
	if icon == nil {
		panic("kit.IconButton: icon must not be nil")
	}
	t := c.Theme()
	size := max(float32(32), t.Rem(2))
	glyph := t.Rem(1.25)
	if compact {
		size = max(float32(20), t.Rem(1.25))
		glyph = t.Rem(.875)
	}
	b := components.Button(c, "", components.ButtonGhost).
		Label(label).Size(size, size).Padding(0).Radius(t.Radius)
	b.Children(func() {
		components.Icon(c, icon).Size(glyph, glyph)
	})
	components.Tooltip(c, b, label)
	return b
}

// Badge 修正 Onevra 徽标在工具条中的对齐，状态由文字表达而非只靠颜色。
func Badge(c *ui.Context, text string, options components.BadgeOptions) ui.Element {
	requireLabel(text)
	return components.Badge(c, text, options).AlignSelf(ui.Center).Shrink(0)
}

// Segmented 用公共页签提供分段选择；仅用户真实切换时返回 true。
// selected 必须指向持久模型字段；空 labels 会把它归一为 -1。
func Segmented(c *ui.Context, selected *int, labels ...string) bool {
	return segment(c, selected, false, labels)
}

// DialogSegmented 不使用滑动指示器，适用于保留离场绘制的弹窗。
func DialogSegmented(c *ui.Context, selected *int, labels ...string) bool {
	return segment(c, selected, true, labels)
}

// segment 共享输入与归一化行为，避免普通版和弹窗版逐渐分叉。
func segment(c *ui.Context, selected *int, static bool, labels []string) bool {
	items := make([]tabsx.Item, len(labels))
	for i, label := range labels {
		requireLabel(label)
		items[i].Label = label
	}
	return tabsx.Tabs(c, selected, items, tabsx.Options{Type: tabsx.Segment, NoSlide: static}).Changed
}
