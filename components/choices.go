package components

import (
	"github.com/egoist/mygo/ui"
)

// ToggleItem 描述一个 toggle 选项。
type ToggleItem[T comparable] struct {
	// Value 是选项的唯一标识。
	Value T
	// Label 是显示文字和无障碍名。
	Label string
	// Icon 是可选图标；nil 时只显示文字。
	Icon *ui.SVG
	// Disabled 禁止选择。
	Disabled bool
}

// ToggleGroupProps 配置 ToggleGroup 的行为。
type ToggleGroupProps[T comparable] struct {
	// Items 是选项列表。
	Items []ToggleItem[T]
	// Multiple 允许多选；false 为单选（与 ui.ToggleGroup 的互斥模式对应）。
	Multiple bool
	// Compact 使用小尺寸。
	Compact bool
	// Disabled 禁用整个组。
	Disabled bool
	// Label 是组的无障碍名称。
	Label string
}

// ToggleGroupResult 记录本轮 ToggleGroup 的交互。
type ToggleGroupResult[T comparable] struct {
	// Selected 是本轮变更后的已选值集合。
	Selected []T
	// Changed 为 true 表示本轮有选项被点击（不论是否改变集合）。
	Changed bool
}

// ToggleGroup 基于 ui.ToggleGroup 实现单选或多选 toggle 按钮组。
//
// selected 是调用方维护的已选值切片，在 Changed 时更新：
//   - Multiple=false：selected 只含一个元素，选中新项时替换旧项；
//   - Multiple=true：点击 toggle 已选项则移除，点击未选项则添加。
//
// 调用前需 c.Key("toggle-group") 给予稳定身份。
func ToggleGroup[T comparable](c *ui.Context, selected *[]T, p ToggleGroupProps[T]) ToggleGroupResult[T] {
	if selected == nil {
		panic("components.ToggleGroup: selected must not be nil")
	}
	t := c.Theme()
	label := orDefaultStr(p.Label, "Toggle group")
	root := ui.Row(c).Gap(2).AlignItems(ui.Center).Shrink(0).
		Padding(2).Radius(max(4, t.Radius)).Background(t.Text.Alpha(0.05)).
		Label(label).Tooltip(label)
	if p.Disabled {
		root.Opacity(0.5)
	}
	result := ToggleGroupResult[T]{}
	root.Children(func() {
		for _, item := range p.Items {
			isSelected := slices_Contains(*selected, item.Value)
			btn := ui.ButtonBase(c.Key(item.Value)).
				Label(item.Label).Tooltip(item.Label).
				Padding(6, 12).Radius(max(2, t.Radius-2)).
				Cursor(ui.CursorPointer).AlignItems(ui.Center).Gap(4).
				Disabled(p.Disabled || item.Disabled)
			if p.Compact {
				btn.Padding(4, 8)
			}
			if isSelected {
				btn.Background(t.Accent).TextColor(t.AccentText)
			} else if btn.Hovered() {
				btn.Background(t.Text.Alpha(0.07))
			}
			btn.Children(func() {
				if item.Icon != nil {
					ui.Icon(c, item.Icon).Size(14, 14)
				}
				ui.Text(c, item.Label).SingleLine()
			})
			if btn.Clicked() && !p.Disabled && !item.Disabled {
				result.Changed = true
				if p.Multiple {
					if isSelected {
						*selected = slices_Remove(*selected, item.Value)
					} else {
						*selected = append(*selected, item.Value)
					}
				} else {
					*selected = []T{item.Value}
				}
				result.Selected = *selected
			}
		}
	})
	return result
}

// ColorSwatch 描述一个颜色选项。
type ColorSwatch struct {
	// Value 是颜色的标识（如 CSS 变量名或 hex 字符串）。
	Value string
	// Color 是实际颜色值。
	Color ui.Color
	// Label 是无障碍名称；空时使用 Value。
	Label string
}

// ColorSwatchesProps 配置 ColorSwatches。
type ColorSwatchesProps struct {
	// Swatches 是颜色选项列表。
	Swatches []ColorSwatch
	// Size 是每个色块的大小；0 使用默认 28。
	Size float32
	// Disabled 禁止选择。
	Disabled bool
	// Label 是组无障碍名。
	Label string
}

// ColorSwatches 绘制一组可选色块，返回本轮选中的 swatch.Value，未点击时返回 ""。
//
// 调用前需 c.Key("color-swatches") 给予稳定身份。
func ColorSwatches(c *ui.Context, selected *string, p ColorSwatchesProps) string {
	if selected == nil {
		panic("components.ColorSwatches: selected must not be nil")
	}
	t := c.Theme()
	size := orDefault(p.Size, 28)
	root := ui.Row(c).Gap(6).AlignItems(ui.Center).Shrink(0).
		Label(orDefaultStr(p.Label, "Color swatches"))
	if p.Disabled {
		root.Opacity(0.5)
	}
	chosen := ""
	root.Children(func() {
		for _, sw := range p.Swatches {
			label := orDefaultStr(sw.Label, sw.Value)
			btn := ui.ButtonBase(c.Key(sw.Value)).Label(label).Tooltip(label).
				Size(size, size).Padding(0).Radius(size / 2).
				Background(sw.Color).Cursor(ui.CursorPointer).
				Disabled(p.Disabled)
			if sw.Value == *selected {
				btn.Border(2, t.Accent)
			} else if btn.Hovered() {
				btn.Border(1, t.Border)
			}
			if btn.Clicked() {
				*selected = sw.Value
				chosen = sw.Value
			}
		}
	})
	return chosen
}

// ImageSelectItem 描述一个图片选项。
type ImageSelectItem struct {
	// Value 是唯一标识。
	Value string
	// Label 是无障碍名。
	Label string
	// Image 是选项图片。
	Image *ui.Bitmap
	// Disabled 禁止选择。
	Disabled bool
}

// ImageSelectProps 配置 ImageSelect。
type ImageSelectProps struct {
	Items    []ImageSelectItem
	CellW    float32 // 每格宽；0 使用 80
	CellH    float32 // 每格高；0 使用 60
	Disabled bool
	Label    string
}

// ImageSelect 绘制图片网格选择器，返回本轮选中的 item.Value，未点击时返回 ""。
//
// 调用前需 c.Key("image-select") 给予稳定身份。
func ImageSelect(c *ui.Context, selected *string, p ImageSelectProps) string {
	if selected == nil {
		panic("components.ImageSelect: selected must not be nil")
	}
	t := c.Theme()
	cw, ch := orDefault(p.CellW, 80), orDefault(p.CellH, 60)
	root := ui.Row(c).Gap(8).Wrap().Shrink(0).Label(orDefaultStr(p.Label, "Image select"))
	if p.Disabled {
		root.Opacity(0.5)
	}
	chosen := ""
	root.Children(func() {
		for _, item := range p.Items {
			btn := ui.ButtonBase(c.Key(item.Value)).Label(item.Label).Tooltip(item.Label).
				Size(cw, ch).Padding(2).Radius(t.Radius).
				Border(1, t.Border).Cursor(ui.CursorPointer).
				Disabled(p.Disabled || item.Disabled).
				AlignItems(ui.Center).Justify(ui.Center)
			if item.Value == *selected {
				btn.Border(2, t.Accent)
			} else if btn.Hovered() {
				btn.Background(t.Text.Alpha(0.04))
			}
			btn.Children(func() {
				if item.Image != nil {
					ui.Image(c, item.Image).Size(cw-4, ch-4).Radius(max(2, t.Radius-2))
				} else {
					ui.Text(c, item.Label).FontSize(11).SingleLine().TextColor(t.TextMuted)
				}
			})
			if btn.Clicked() {
				*selected = item.Value
				chosen = item.Value
			}
		}
	})
	return chosen
}

// slices_Contains 是泛型切片的 contains 实现，避免引入 "slices" 包（Go 1.21 的 slices 包可用，
// 但此处保持简洁以兼容更多场景）。
func slices_Contains[T comparable](s []T, v T) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

// slices_Remove 从切片中移除第一个等于 v 的元素。
func slices_Remove[T comparable](s []T, v T) []T {
	out := make([]T, 0, len(s))
	for _, x := range s {
		if x != v {
			out = append(out, x)
		}
	}
	return out
}
