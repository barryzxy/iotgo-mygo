package components

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/theme"
)

// KbdOptions 配置一枚键盘键帽。
type KbdOptions struct {
	// Keys 是要并排显示的键，如 {"Ctrl","K"}；多键组成一个组合键（chord）。
	Keys []string
	// Light 去掉默认底色，仅保留描边，用于叠在强调背景上时不喧宾夺主。
	Light bool
}

// Kbd 渲染原生键帽：每个键一个小圆角方块，组合键之间留细间距，
// 无障碍名是所有键用空格拼接的串（读屏可念出完整快捷键）。
//
// 键帽内的字形按原样显示（调用方传 "Ctrl"/"⌘"/"↑" 等），这是键帽本身的文字，
// 不是需要翻译或换成图标的界面文案，故不经 T()。调用前需给父容器 c.Key。
func Kbd(c *ui.Context, o KbdOptions) ui.Element {
	p := theme.Palette(c)
	t := c.Theme()
	bg := p.Muted
	fg := p.MutedForeground
	if o.Light {
		bg = ui.Color{}
	}
	label := strings.Join(o.Keys, " ")
	row := ui.Row(c).Shrink(0).Center().AlignSelf(ui.Start).
		Gap(theme.Space(c, 1)).MinHeight(theme.Space(c, 5)).
		Radius(theme.Radius(c, theme.RadiusSm)).Background(bg).TextColor(fg).
		Label(label).Tooltip(label)
	if !o.Light {
		row.Padding(0, theme.Space(c, 1))
	}
	row.Children(func() {
		for _, key := range o.Keys {
			ui.Text(c, key).FontWeight(500).FontSize(t.Rem(0.85)).SingleLine().
				Padding(1, theme.Space(c, 1)).
				Radius(theme.Radius(c, theme.RadiusSm)).
				Border(1, p.Border).Background(ui.Color{})
		}
	})
	return row
}
