package components

import (
	"strconv"

	"github.com/egoist/mygo/ui"
)

// Tone 描述反馈类组件的语义色调，映射到当前主题色而非硬编码 hex，
// 这样浅色/深色主题与用户自定义强调色都能自动生效。
type Tone int

const (
	ToneNeutral Tone = iota
	ToneInfo
	ToneSuccess
	ToneWarning
	ToneDanger
)

// toneColor 把语义色调翻译成主题里的真实颜色。
func toneColor(t *ui.Theme, tone Tone) ui.Color {
	switch tone {
	case ToneSuccess:
		return t.Success
	case ToneWarning:
		return t.Warning
	case ToneDanger:
		return t.Danger
	case ToneInfo:
		return t.Accent
	default:
		return t.TextMuted
	}
}

// toneWord 是色调念给人听的那两个字，与 toneColor 成对：凡只靠 Tone 表达状态、
// 又没带说明文字的地方拿它兜底，免得出现「只有一块颜色，读屏什么也没念」。
func toneWord(tone Tone) string {
	switch tone {
	case ToneSuccess:
		return "Success"
	case ToneWarning:
		return "Warning"
	case ToneDanger:
		return "Danger"
	case ToneInfo:
		return "Info"
	default:
		return ""
	}
}

// TagProps 配置 Tag 外观。
type TagProps struct {
	Tone     Tone
	Icon     *ui.SVG
	Outline  bool
	Closable bool
}

// Tag 渲染一枚小标签；Closable 为真且用户点了关闭时返回 closed=true，
// 由调用方决定从列表移除——组件本身不改数据。调用前应 c.Key 给予稳定身份。
func Tag(c *ui.Context, text string, p TagProps) (el ui.Element, closed bool) {
	t := c.Theme()
	color := toneColor(t, p.Tone)
	row := ui.Row(c).Gap(4).AlignItems(ui.Center).Shrink(0).
		Padding(2, 8).Radius(t.Radius).Label(text)
	if p.Outline {
		row.Border(1, color)
	} else {
		row.Background(color.Alpha(0.16))
	}
	row.Children(func() {
		if p.Icon != nil {
			ui.Icon(c, p.Icon).Size(12, 12).TextColor(color)
		}
		ui.Text(c, text).FontSize(t.FontSize - 1).TextColor(color)
		if p.Closable {
			x := ui.ButtonBase(c).Label("Close "+text).Tooltip("Close").
				Size(14, 14).FontSize(t.FontSize).TextColor(color)
			if x.Clicked() {
				closed = true
			}
		}
	})
	return row, closed
}

// NoticeBadge 在内容右上角叠加一个小圆点或计数，用作未读/提醒指示。
// count<=0 时只显示圆点，>99 显示 "99+"。
func NoticeBadge(c *ui.Context, content func(), count int, tone Tone) ui.Element {
	t := c.Theme()
	color := toneColor(t, tone)
	box := ui.Box(c)
	box.Children(func() {
		content()
		label := ""
		w := float32(8)
		if count > 0 {
			label = formatCount(count)
			w = 16
		}
		ui.Row(c).Absolute().Top(-2).Right(-2).
			Height(16).Width(w).Radius(8).
			Background(color).Label(label).
			Children(func() {
				if label != "" {
					ui.Text(c, label).FontSize(t.FontSize - 3).TextColor(t.Background).
						AlignSelf(ui.Center)
				}
			})
	})
	return box
}

// AlertProps 配置 Alert 横幅。
type AlertProps struct {
	Tone     Tone
	Icon     *ui.SVG
	Title    string
	Closable bool
}

// Alert 渲染一条带标题与正文的提示横幅；Closable 且被关闭时返回 dismissed=true。
func Alert(c *ui.Context, message string, p AlertProps) (el ui.Element, dismissed bool) {
	t := c.Theme()
	color := toneColor(t, p.Tone)
	col := ui.Column(c).Gap(2).Shrink(0).AlignSelf(ui.Stretch).
		Padding(10, 12).Radius(t.Radius).
		Background(color.Alpha(0.12)).Border(1, color.Alpha(0.35))
	col.Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Start).Children(func() {
			if p.Icon != nil {
				ui.Icon(c, p.Icon).Size(16, 16).TextColor(color)
			}
			ui.Column(c).Gap(2).Grow(1).Children(func() {
				if p.Title != "" {
					ui.Text(c, p.Title).Bold().TextColor(color)
				}
				ui.Text(c, message).TextColor(t.Text).MaxWidthPercent(100)
			})
			if p.Closable {
				x := ui.ButtonBase(c).Label("Dismiss").Tooltip("Dismiss").Size(16, 16).TextColor(color)
				if x.Clicked() {
					dismissed = true
				}
			}
		})
	})
	return col, dismissed
}

// EmptyProps 配置空态。Action 若非 nil 会在末尾绘制一块操作区。
type EmptyProps struct {
	Icon    *ui.SVG
	Title   string
	Message string
	Action  func()
}

// Empty 渲染居中的空态：图标 + 标题 + 说明 + 可选操作。
func Empty(c *ui.Context, p EmptyProps) ui.Element {
	t := c.Theme()
	col := ui.Column(c).Gap(8).Grow(1).AlignItems(ui.Center).Justify(ui.Center)
	col.Children(func() {
		if p.Icon != nil {
			ui.Icon(c, p.Icon).Size(40, 40).TextColor(t.TextMuted)
		}
		ui.Text(c, p.Title).Bold().FontSize(t.FontSize + 2).TextColor(t.Text)
		if p.Message != "" {
			ui.Text(c, p.Message).TextColor(t.TextMuted).AlignSelf(ui.Center)
		}
		if p.Action != nil {
			ui.Row(c).Gap(8).Margin(4).Children(func() { p.Action() })
		}
	})
	return col
}

// ResultProps 配置结果页。Extra 用于放后续操作按钮。
type ResultProps struct {
	Tone    Tone
	Icon    *ui.SVG
	Title   string
	Message string
	Extra   func()
}

// Result 渲染成功/失败等整块结果反馈。
func Result(c *ui.Context, p ResultProps) ui.Element {
	t := c.Theme()
	color := toneColor(t, p.Tone)
	col := ui.Column(c).Gap(10).Grow(1).AlignItems(ui.Center).Justify(ui.Center)
	col.Children(func() {
		if p.Icon != nil {
			ui.Icon(c, p.Icon).Size(56, 56).TextColor(color)
		}
		ui.Text(c, p.Title).Bold().FontSize(t.FontSize + 6).TextColor(t.Text)
		if p.Message != "" {
			ui.Text(c, p.Message).TextColor(t.TextMuted)
		}
		if p.Extra != nil {
			ui.Row(c).Gap(8).Margin(6).Children(func() { p.Extra() })
		}
	})
	return col
}

// GuideCardProps 配置引导卡片。
type GuideCardProps struct {
	Icon    *ui.SVG
	Title   string
	Message string
	Action  func()
}

// GuideCard 渲染一张带图标、文案与操作的引导卡，常用于空功能的首次引导。
func GuideCard(c *ui.Context, p GuideCardProps) ui.Element {
	t := c.Theme()
	card := ui.Row(c).Gap(10).AlignItems(ui.Center).Shrink(0).AlignSelf(ui.Stretch).
		Padding(12, 14).Radius(t.Radius).Border(1, t.Border).Background(t.Surface)
	card.Children(func() {
		if p.Icon != nil {
			ui.Icon(c, p.Icon).Size(24, 24).TextColor(t.Accent)
		}
		ui.Column(c).Gap(2).Grow(1).Children(func() {
			ui.Text(c, p.Title).Bold().TextColor(t.Text)
			if p.Message != "" {
				ui.Text(c, p.Message).TextColor(t.TextMuted)
			}
		})
		if p.Action != nil {
			p.Action()
		}
	})
	return card
}

// formatCount 把计数渲染为最多 "99+" 的短字符串，避免徽标被撑宽。
func formatCount(n int) string {
	if n > 99 {
		return "99+"
	}
	return strconv.Itoa(n)
}
