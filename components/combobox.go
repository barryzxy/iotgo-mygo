package components

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/icons/lucide"
	"github.com/barryzxy/iotgo-mygo/theme"
)

// ComboBoxOption 描述一个候选项。Value 是回写值，Label 是显示与无障碍名。
type ComboBoxOption struct {
	Value    string
	Label    string
	Disabled bool
}

// ComboBoxProps 配置 ComboBox。
type ComboBoxProps struct {
	// Options 是候选列表，随输入过滤。
	Options []ComboBoxOption
	// Value 是单选结果（Multiple=false 时使用），不能为 nil。
	Value *string
	// Values 是多选结果（Multiple=true 时使用），不能为 nil。
	Values *[]string
	// Multiple 允许多选；选中项以 chip 显示在输入框内，可点 × 移除。
	Multiple bool
	// Placeholder 空时的提示文字。
	Placeholder string
	// Label 是无障碍名。
	Label string
	// Disabled 禁止编辑。
	Disabled bool
	// Width 固定宽度；0 表示 Grow(1)。
	Width float32
	// MaxHeight 下拉最大高度；0 使用 260。
	MaxHeight float32
	// EmptyText 无匹配时的提示；空时使用 "No matches"。
	EmptyText string
	// OnSelect 在选中集合变化时调用（单选传该值，多选传当前全部值）。
	OnSelect func(values []string)
}

// ComboBox 是可搜索的下拉选择：单选取一、多选可增删 chip，
// 键盘 Up/Down 移动、Enter/点击选取、Esc 关闭（由原生 ComboboxBase 提供）。
//
// 与 AutoComplete 的区别：ComboBox 限定从 Options 中选值，AutoComplete 允许自由文本。
// 过滤是纯函数 filterComboBox，在该包内单测。调用前需 c.Key 给予稳定身份。
func ComboBox(c *ui.Context, p ComboBoxProps) ui.Element {
	if p.Options == nil {
		panic("components.ComboBox: Options must not be nil")
	}
	if p.Multiple && p.Values == nil {
		panic("components.ComboBox: Values must not be nil when Multiple")
	}
	if !p.Multiple && p.Value == nil {
		panic("components.ComboBox: Value must not be nil when not Multiple")
	}
	pal := theme.Palette(c)
	label := orDefaultStr(p.Label, "Select")

	root := ui.Row(c).AlignItems(ui.Center).MinHeight(32).Shrink(0).
		Radius(theme.Radius(c, theme.RadiusMd)).Border(1, pal.Border).Background(pal.Card).
		Label(label).Tooltip(label)
	// query 绑定到 root（在构建树内），跨帧保持，不保存 Element。
	query := ui.Local(root, "combo-query", func() string { return "" })
	if p.Width > 0 {
		root.Width(p.Width)
	} else {
		root.Grow(1).MinWidth(0)
	}
	if p.Disabled {
		root.Opacity(0.5)
	}

	root.Children(func() {
		// 多选时先绘制已选 chip，再放搜索输入。
		if p.Multiple {
			for _, v := range *p.Values {
				drawValueChip(c, optionLabel(p.Options, v), p.Disabled, func() {
					*p.Values = slices_Remove(*p.Values, v)
					emitSelect(p)
				})
			}
		}
		cb := ui.ComboboxBase(c.Key("combo-input"), query)
		input := cb.Input.Label(label).Tooltip(label).
			Placeholder(placeholderFor(p, *query)).Grow(1).MinWidth(60).
			Padding(6, 4).Border(0, ui.Color{}).Background(ui.Color{}).
			FontSize(theme.FontSize(c, 0.95))
		if p.Disabled {
			input.Disabled(true)
		}
		cb.Popup(func(panel ui.Element) {
			panel.Grow(1).MaxHeight(orDefault(p.MaxHeight, 260)).
				Background(pal.Popover).Border(1, pal.Border).
				Radius(theme.Radius(c, theme.RadiusMd)).Padding(4)
			panel.Children(func() {
				matches := filterComboBox(p.Options, *query)
				if len(matches) == 0 {
					ui.Text(c, orDefaultStr(p.EmptyText, "No matches")).
						TextColor(pal.MutedForeground).Padding(6, 8).
						FontSize(theme.FontSize(c, 0.9))
					return
				}
				for _, opt := range matches {
					drawComboItem(c, cb, pal, opt, isSelected(p, opt.Value))
				}
			})
		})
		if v, ok := cb.Chosen(); ok {
			chooseCombo(p, v)
			if p.Multiple {
				*query = ""
				cb.SetOpen(true) // 多选保持展开，便于连续选择
			} else {
				*query = optionLabel(p.Options, v)
			}
		}
		// 单选且下拉收起时，把输入框文本回显为当前选中项，避免残留半截输入。
		if !p.Multiple && !cb.Open() && !input.Focused() && *p.Value != "" {
			*query = optionLabel(p.Options, *p.Value)
		}
		// 右侧箭头按钮：点击切换下拉。
		toggle := ui.ButtonBase(c.Key("combo-toggle")).
			Label(label).Tooltip(label).Shrink(0).Size(28, 28).Padding(0).
			TextColor(pal.MutedForeground).Cursor(ui.CursorPointer).
			AlignItems(ui.Center).Justify(ui.Center).Disabled(p.Disabled)
		toggle.Children(func() {
			ui.Icon(c, lucide.ChevronDown()).Size(theme.Space(c, 4), theme.Space(c, 4))
		})
		if toggle.Clicked() {
			cb.SetOpen(!cb.Open())
		}
	})
	return root
}

// drawValueChip 绘制一个可移除的已选标签：文字 + × 按钮。
// onRemove 为 nil（或禁用态）时不绘制 × 按钮。
func drawValueChip(c *ui.Context, text string, disabled bool, onRemove func()) {
	pal := theme.Palette(c)
	chip := ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(theme.Space(c, 1)).
		MinHeight(theme.Space(c, 4)).Radius(theme.Radius(c, theme.RadiusFull)).
		Padding(0, theme.Space(c, 2)).Background(pal.Muted).TextColor(pal.MutedForeground).
		Label(text).Tooltip(text)
	chip.Children(func() {
		ui.Text(c, text).SingleLine().FontSize(theme.FontSize(c, 0.85))
		if !disabled && onRemove != nil {
			x := ui.ButtonBase(c.Key("chip-remove-"+text)).
				Label("Remove "+text).Tooltip("Remove "+text).
				Size(theme.Space(c, 3.5), theme.Space(c, 3.5)).Padding(0).Shrink(0).
				Cursor(ui.CursorPointer).AlignItems(ui.Center).Justify(ui.Center).
				Radius(theme.Radius(c, theme.RadiusFull))
			if x.Hovered() {
				x.Background(pal.Foreground.Alpha(0.12))
			}
			x.Children(func() {
				ui.Icon(c, lucide.X()).Size(theme.Space(c, 3), theme.Space(c, 3))
			})
			if x.Clicked() {
				onRemove()
			}
		}
	})
}

// drawComboItem 绘制一个候选行：左侧对勾（已选），中间文字。
func drawComboItem(c *ui.Context, cb ui.ComboboxParts, pal theme.Colors, opt ComboBoxOption, selected bool) {
	item := cb.Item(opt.Value).Padding(6, 8).Radius(theme.Radius(c, theme.RadiusSm)).
		AlignItems(ui.Center).Gap(theme.Space(c, 2)).Shrink(0).
		Label(opt.Label).Tooltip(opt.Label).Disabled(opt.Disabled)
	if opt.Disabled {
		item.Opacity(0.5)
	} else if item.Highlighted() {
		item.Background(pal.Accent).TextColor(pal.AccentFg)
	}
	item.Children(func() {
		// 用图标表达选中态，不只靠颜色，满足无障碍要求。
		if selected {
			ui.Icon(c, lucide.Check()).Size(theme.Space(c, 4), theme.Space(c, 4))
		} else {
			ui.Box(c).Size(theme.Space(c, 4), theme.Space(c, 4))
		}
		ui.Text(c, opt.Label).SingleLine().Grow(1).Basis(0)
	})
}

// chooseCombo 把选中的 value 写回模型：单选替换，多选增删切换。
func chooseCombo(p ComboBoxProps, v string) {
	if p.Multiple {
		if slices_Contains(*p.Values, v) {
			*p.Values = slices_Remove(*p.Values, v)
		} else {
			*p.Values = append(*p.Values, v)
		}
	} else {
		*p.Value = v
	}
	emitSelect(p)
}

// emitSelect 触发 OnSelect 回调，统一传当前选中集合。
func emitSelect(p ComboBoxProps) {
	if p.OnSelect == nil {
		return
	}
	if p.Multiple {
		p.OnSelect(append([]string(nil), *p.Values...))
	} else {
		p.OnSelect([]string{*p.Value})
	}
}

// isSelected 判断某候选是否已选。
func isSelected(p ComboBoxProps, v string) bool {
	if p.Multiple {
		return slices_Contains(*p.Values, v)
	}
	return p.Value != nil && *p.Value == v
}

// optionLabel 返回某 value 的显示文字，找不到时返回 value 本身。
func optionLabel(options []ComboBoxOption, v string) string {
	for _, o := range options {
		if o.Value == v {
			return o.Label
		}
	}
	return v
}

// placeholderFor 在多选中已有 chip 且未输入时收起占位文字，避免过长。
func placeholderFor(p ComboBoxProps, query string) string {
	if p.Multiple && p.Values != nil && len(*p.Values) > 0 && query == "" {
		return ""
	}
	return p.Placeholder
}

// filterComboBox 按不区分大小写的子串匹配过滤候选，保持原顺序。
// 空查询返回全部。纯函数，供单测。
func filterComboBox(options []ComboBoxOption, query string) []ComboBoxOption {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return options
	}
	out := make([]ComboBoxOption, 0, len(options))
	for _, o := range options {
		if strings.Contains(strings.ToLower(o.Label), q) ||
			strings.Contains(strings.ToLower(o.Value), q) {
			out = append(out, o)
		}
	}
	return out
}
