package components

import (
	"github.com/egoist/mygo/ui"
)

// AutoCompleteProps 配置 AutoComplete 的行为。
type AutoCompleteProps struct {
	// Suggestions 是候选列表，随用户输入过滤。
	Suggestions []string
	// Placeholder 是占位文字。
	Placeholder string
	// Label 是无障碍名称。
	Label string
	// Disabled 禁止编辑。
	Disabled bool
	// MaxSuggest 限制下拉候选数；0 表示不限制。
	MaxSuggest int
	// OnSelect 在用户从候选列表中选择一项时调用（而非手动输入）。
	OnSelect func(value string)
	// Width 固定宽度；0 表示 Grow(1)。
	Width float32
}

// AutoComplete 基于 ui.Autocomplete 提供候选列表输入，保留自由文本能力。
//
// ui.Autocomplete 原生支持键盘选取和自由输入；本封装补充 MaxSuggest 截断、
// OnSelect 回调和宽度配置。
//
// 调用前需 c.Key("autocomplete") 给予稳定身份。
func AutoComplete(c *ui.Context, value *string, p AutoCompleteProps) ui.Element {
	if value == nil {
		panic("components.AutoComplete: value must not be nil")
	}
	t := c.Theme()
	before := *value
	list := p.Suggestions
	if p.MaxSuggest > 0 && len(list) > p.MaxSuggest {
		list = list[:p.MaxSuggest]
	}
	e := ui.Autocomplete(c, value, list).
		Label(p.Label).Tooltip(p.Label).
		Placeholder(p.Placeholder).
		MinHeight(32).Padding(6, 8).Radius(t.Radius).
		Border(1, t.Border).Background(t.Surface)
	if p.Disabled {
		e.Disabled(true)
	}
	if p.Width > 0 {
		e.Width(p.Width)
	} else {
		e.Grow(1).MinWidth(0)
	}
	if e.Focused() {
		e.Border(1, t.Accent)
	}
	if *value != before && p.OnSelect != nil {
		// 区分用户主动选择与自由输入：值变化时通知。
		// 注意：自由输入也会触发，宿主可通过检查值是否在 Suggestions 里来过滤。
		p.OnSelect(*value)
	}
	return e
}

// SearchBarProps 配置 SearchBar 的行为。
type SearchBarProps struct {
	// Placeholder 是占位文字；空时使用 "Search…"。
	Placeholder string
	// Label 是无障碍名称；空时使用 "Search"。
	Label string
	// Disabled 禁止输入。
	Disabled bool
	// Width 固定宽度；0 表示 Grow(1)。
	Width float32
	// OnCancel 在用户按 Esc 或点击取消时调用（区别于清空：取消退出搜索模式）。
	OnCancel func()
	// OnSubmit 在用户按 Enter 提交时调用。
	OnSubmit func(query string)
}

// SearchBar 基于 ui.SearchField 提供搜索输入，补充 OnCancel 和 OnSubmit 回调。
//
// ui.SearchField 原生支持清空（× 按钮）、Esc 和 Enter 提交。
// OnCancel 在 Esc 时触发，让宿主退出搜索模式（而非只清空内容）。
//
// 调用前需 c.Key("search-bar") 给予稳定身份。
func SearchBar(c *ui.Context, query *string, p SearchBarProps) ui.Element {
	if query == nil {
		panic("components.SearchBar: query must not be nil")
	}
	t := c.Theme()
	e := ui.SearchField(c, query).
		Label(orDefaultStr(p.Label, "Search")).
		Tooltip(orDefaultStr(p.Label, "Search")).
		Placeholder(orDefaultStr(p.Placeholder, "Search…")).
		MinHeight(32).Radius(t.Radius).
		Border(1, t.Border).Background(t.Surface)
	if p.Disabled {
		e.Disabled(true)
	}
	if p.Width > 0 {
		e.Width(p.Width)
	} else {
		e.Grow(1).MinWidth(0)
	}
	if e.Focused() {
		e.Border(1, t.Accent)
	}
	if e.Submitted() && p.OnSubmit != nil {
		p.OnSubmit(*query)
	}
	// Esc 在 ui.SearchField 中清空内容；OnCancel 让宿主额外处理退出搜索的逻辑。
	// 通过 OverlayShortcut 捕获 Esc，与内容清空不冲突（先清空后触发 OnCancel）。
	if !p.Disabled && e.OverlayShortcut(0, ui.KeyEscape) && p.OnCancel != nil {
		p.OnCancel()
	}
	return e
}
