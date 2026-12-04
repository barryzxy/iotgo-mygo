package kit

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/oneo-me/onevra/source/components"
)

// ChooseOptions 控制宽度、搜索和禁用；不保存任何构建轮元素。
// Width 为 0 时占用行内剩余空间，为正数时固定宽度，负值是调用错误。
// Search 为 true 时必须提供已翻译的 SearchLabel；其余文案为空时不显示。
// Query 可选：nil 时由控件保存搜索词；非 nil 时宿主可清空或跨隐藏保留搜索词。
type ChooseOptions struct {
	Width                         float32
	Disabled, Search              bool
	SearchLabel, Placeholder, EmptyText string
	Query                         *string
}

// Choose 构造可搜索的泛型选择器，选择写入 selected 并只上报真实变更。
// 调用前使用稳定 c.Key，身份不依赖可翻译的 label。values 中的值必须唯一；
// text 必须可格式化当前 selected，即使它不在 values 中。构建期间不修改 values。
func Choose[T comparable](c *ui.Context, label string, selected *T, values []T, text func(T) string, o ChooseOptions) bool {
	requireLabel(label)
	if selected == nil || text == nil {
		panic("kit.Choose: selected and text must not be nil")
	}
	if o.Width < 0 {
		panic("kit.Choose: width must not be negative")
	}
	if o.Search {
		requireLabel(o.SearchLabel)
	}
	sel := components.Select(c, selected)
	trigger := sel.Trigger.Label(label).Disabled(o.Disabled).Children(func() {
		components.Text(c, text(*selected)).SingleLine().Shrink(1).MinWidth(0)
	})
	if o.Width > 0 {
		trigger.Width(o.Width).Shrink(0)
	} else {
		trigger.Grow(1).MinWidth(c.Theme().Space(27.5))
	}
	query := o.Query
	if o.Search && query == nil {
		query = ui.Local(trigger, "search", func() string { return "" })
	}
	sel.Popup(func(panel ui.Element) {
		ui.Column(c).Gap(c.Theme().Space(.5)).Children(func() {
			want := ""
			if o.Search {
				// 搜索框先写回模型，再读取过滤词；列表和键盘高亮共享相同结果。
				c.Key("query")
				sel.SearchField(query).Label(o.SearchLabel).Placeholder(o.Placeholder)
				want = strings.ToLower(strings.TrimSpace(*query))
			}
			matched := 0
			for _, value := range values {
				word := text(value)
				if !strings.Contains(strings.ToLower(word), want) {
					continue
				}
				matched++
				c.Key(value)
				sel.Item(value).Label(word).Children(func() {
					components.Text(c, word).SingleLine()
				})
			}
			if matched == 0 && o.EmptyText != "" {
				components.Text(c, o.EmptyText).TextColor(c.Theme().TextMuted)
			}
		})
	})
	return sel.Trigger.Changed()
}

// ChooseFixed 用有界宽度避免工具条中的少量控件撑满整行。
func ChooseFixed[T comparable](c *ui.Context, label string, width float32, selected *T, values []T, text func(T) string) bool {
	if width <= 0 {
		panic("kit.ChooseFixed: width must be positive")
	}
	return Choose(c, label, selected, values, text, ChooseOptions{Width: width})
}
