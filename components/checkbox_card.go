package components

import (
	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/icons/lucide"
	"github.com/barryzxy/iotgo-mygo/theme"
)

// CheckboxCardProps 配置卡片式勾选/单选项。
type CheckboxCardProps struct {
	// Checked 绑定选中态，不能为 nil。
	Checked *bool
	// Title 是卡片主标题与无障碍名。
	Title string
	// Description 是次级说明文字，可空。
	Description string
	// Icon 是可选左侧图标，nil 时不占位。
	Icon *ui.SVG
	// Radio 用圆点指示器（单选语义）替代方框对勾（多选语义）。
	Radio bool
	// Disabled 禁止点击。
	Disabled bool
	// Width 固定宽度；0 表示 Grow(1)。
	Width float32
	// OnToggle 在用户切换选中时调用，参数为切换后的值。
	OnToggle func(checked bool)
}

// CheckboxCard 是一个卡片式勾选/单选项：整卡可点，左上角图标、标题、说明，
// 右上角指示器用对勾/圆点表达选中，不只靠边框颜色（满足无障碍）。
//
// 多个 CheckboxCard 组成单选组时，宿主设 Radio=true 并在 OnToggle 里互斥清掉其他项。
// 调用前需 c.Key 给予稳定身份。
func CheckboxCard(c *ui.Context, p CheckboxCardProps) ui.Element {
	if p.Checked == nil {
		panic("components.CheckboxCard: Checked must not be nil")
	}
	pal := theme.Palette(c)
	label := orDefaultStr(p.Title, "Option")
	checked := *p.Checked

	card := ui.ButtonBase(c.Key("checkbox-card")).
		Label(label).Tooltip(label).
		Grow(1).MinWidth(0).Shrink(0).AlignItems(ui.Start).
		Gap(theme.Space(c, 3)).Padding(theme.Space(c, 3)).
		Radius(theme.Radius(c, theme.RadiusLg)).
		Background(pal.Card).TextColor(pal.Foreground).
		Cursor(ui.CursorPointer).Disabled(p.Disabled)
	if p.Width > 0 {
		card.Grow(0).Width(p.Width)
	}
	if checked {
		card.Border(2, pal.Accent)
	} else {
		card.Border(1, pal.Border)
		if !p.Disabled && card.Hovered() {
			card.Background(pal.Secondary)
		}
	}

	card.Children(func() {
		if p.Icon != nil {
			ui.Icon(c, p.Icon).Size(theme.Space(c, 5), theme.Space(c, 5)).
				Shrink(0).TextColor(pal.MutedForeground)
		}
		ui.Column(c).Grow(1).MinWidth(0).Gap(theme.Space(c, 0.5)).AlignItems(ui.Start).Children(func() {
			ui.Text(c, p.Title).FontWeight(600).FontSize(theme.FontSize(c, 1)).SingleLine()
			if p.Description != "" {
				ui.Text(c, p.Description).FontSize(theme.FontSize(c, 0.85)).
					TextColor(pal.MutedForeground).Grow(1).MinWidth(0)
			}
		})
		drawIndicator(c, pal, theme.Space(c, 5), checked, p.Radio, false)
	})

	if card.Clicked() && !p.Disabled {
		*p.Checked = !checked
		if p.OnToggle != nil {
			p.OnToggle(*p.Checked)
		}
	}
	return card
}

// drawIndicator 画选中指示器：单选为圆点，多选为方框对勾；
// 未选中时只画描边空框，保证选中态不单独依赖颜色。side 是已经算好的
// 边长（卡片用 theme.Space，表单里的 Checkbox/Radio 用 theme.Icon），
// 内部尺寸按比例算，不各写一套像素。
func drawIndicator(c *ui.Context, pal theme.Colors, side float32, checked, radio, hover bool) {
	b := ui.Box(c).Shrink(0).Size(side, side).
		Justify(ui.Center).AlignItems(ui.Center).
		Radius(theme.Radius(c, radioKind(radio))).Border(theme.Scale(c, 1.5), indColor(pal, checked, hover)).
		Label(indicatorLabel(radio, checked))
	b.Children(func() {
		switch {
		case checked && radio:
			ui.Box(c).Size(side/2, side/2).
				Radius(theme.Radius(c, theme.RadiusFull)).Background(pal.Accent)
		case checked:
			ui.Box(c).Absolute().Left(0).Top(0).Right(0).Bottom(0).
				Radius(theme.Radius(c, theme.RadiusSm)).Background(pal.Accent)
			glyph := side * .7
			ui.Icon(c, lucide.Check()).Size(glyph, glyph).TextColor(pal.AccentFg)
		}
	})
}

// radioKind 让单选指示器复用较小圆角档位（多选方框用 Sm）。
func radioKind(radio bool) theme.RadiusKind {
	if radio {
		return theme.RadiusFull
	}
	return theme.RadiusSm
}

// indColor 返回指示器边框色：选中用强调色，未选中用输入边框色，
// 悬停时提前用强调色描边，让「这里可以点」不只靠底色表达。
func indColor(pal theme.Colors, checked, hover bool) ui.Color {
	switch {
	case checked, hover:
		return pal.Accent
	default:
		return pal.Input
	}
}

// indicatorLabel 给指示器一个读屏可念的状态名，避免只靠视觉传达。
func indicatorLabel(radio, checked bool) string {
	kind := "checkbox"
	if radio {
		kind = "radio"
	}
	if checked {
		return kind + " selected"
	}
	return kind + " not selected"
}
