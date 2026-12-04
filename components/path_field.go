package components

import (
	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/icons/lucide"
	"github.com/barryzxy/iotgo-mygo/theme"
)

// PathFieldProps 配置路径输入框。
type PathFieldProps struct {
	// Label 是无障碍名。
	Label string
	// Placeholder 空时的提示文字。
	Placeholder string
	// Disabled 禁止手动输入，仍可浏览。
	Disabled bool
	// Width 固定宽度；0 表示 Grow(1)。
	Width float32
	// BrowseLabel 浏览按钮的无障碍名；空时使用 "Browse"。
	BrowseLabel string
	// ShowBrowse 是否显示浏览按钮。
	ShowBrowse bool
	// OnBrowse 点击浏览时调用，返回选中的路径（空串表示取消）。
	// 宿主用它接入原生文件对话框，本组件不假设平台能力。
	OnBrowse func() string
	// MaxDisplay 输入框过宽时的显示截断阈值（字符数）；0 表示不截断。
	// 仅影响未聚焦时的展示，聚焦后显示全文以便编辑。
	MaxDisplay int
	// OnChange 在值变化时调用。
	OnChange func(path string)
}

// PathField 是一个路径输入框：可手动编辑，右侧可选浏览按钮，
// 未聚焦且过长时中间省略显示（保留头尾），聚焦后恢复全文以便编辑。
//
// *value 保存真实完整路径，显示截断只影响视觉、不改模型。
// 中间省略是纯函数 truncateMiddle，在该包内单测。调用前需 c.Key。
func PathField(c *ui.Context, value *string, p PathFieldProps) ui.Element {
	if value == nil {
		panic("components.PathField: value must not be nil")
	}
	pal := theme.Palette(c)
	label := orDefaultStr(p.Label, "Path")
	browseLabel := orDefaultStr(p.BrowseLabel, "Browse")

	row := ui.Row(c).AlignItems(ui.Center).MinHeight(32).Shrink(0).
		Radius(theme.Radius(c, theme.RadiusMd)).Border(1, pal.Border).Background(pal.Card).
		Label(label).Tooltip(*value)
	if p.Width > 0 {
		row.Width(p.Width)
	} else {
		row.Grow(1).MinWidth(0)
	}

	row.Children(func() {
		// editing 记住用户是否正在编辑：过长的路径默认只显示截断文本，
		// 点击后切到可编辑的全文输入框，失焦再回到截断显示。
		editing := ui.Local(row, "path-editing", func() bool { return false })
		truncated := p.MaxDisplay > 0 && runeLen(*value) > p.MaxDisplay
		var input ui.Element
		if truncated && !*editing {
			disp := ui.ButtonBase(c.Key("path-display")).
				Label(label).Tooltip(*value).
				Grow(1).Basis(0).MinWidth(0).Shrink(0).AlignItems(ui.Center).
				Padding(6, 8).Border(0, ui.Color{}).Background(ui.Color{}).
				Cursor(ui.CursorText)
			disp.Children(func() {
				ui.Text(c, truncateMiddle(*value, p.MaxDisplay)).SingleLine().Grow(1).Basis(0)
			})
			if disp.Clicked() && !p.Disabled {
				*editing = true
			}
		} else {
			input = ui.TextInput(c, value).Label(label).Tooltip(label).
				Placeholder(p.Placeholder).Grow(1).MinWidth(0).Padding(6, 8).
				Border(0, ui.Color{}).Background(ui.Color{})
			if p.Disabled {
				input.Disabled(true)
			}
			if input.Changed() && p.OnChange != nil {
				p.OnChange(*value)
			}
			if truncated && !input.Focused() && *editing {
				*editing = false
			}
		}
		if input.Valid() && input.Focused() {
			row.Border(1, pal.Accent)
		}
		if p.ShowBrowse {
			btn := ui.ButtonBase(c.Key("path-browse")).
				Label(browseLabel).Tooltip(browseLabel).Shrink(0).Size(32, 32).Padding(0).
				TextColor(pal.MutedForeground).Cursor(ui.CursorPointer).
				AlignItems(ui.Center).Justify(ui.Center)
			if btn.Hovered() {
				btn.Background(pal.Secondary).TextColor(pal.Foreground)
			}
			btn.Children(func() {
				ui.Icon(c, lucide.FolderOpen()).Size(theme.Space(c, 4), theme.Space(c, 4))
			})
			if btn.Clicked() && p.OnBrowse != nil {
				if chosen := p.OnBrowse(); chosen != "" {
					*value = chosen
					if p.OnChange != nil {
						p.OnChange(*value)
					}
				}
			}
		}
	})
	return row
}

// runeLen 返回 rune 数（非字节数），用于按字符判断是否截断。
func runeLen(s string) int { return len([]rune(s)) }

// truncateMiddle 保留首尾若干 rune、中间用省略号替代，总 rune 数不超过 max。
// max<=1 或长度不超阈值时原样返回。纯函数，供单测。
func truncateMiddle(s string, max int) string {
	r := []rune(s)
	if max <= 1 || len(r) <= max {
		return s
	}
	if max == 2 {
		return string(r[0]) + "…"
	}
	// 预留 1 个省略号位，头尾尽量对半分，头部多取。
	budget := max - 1
	head := (budget + 1) / 2
	tail := budget - head
	return string(r[:head]) + "…" + string(r[len(r)-tail:])
}
