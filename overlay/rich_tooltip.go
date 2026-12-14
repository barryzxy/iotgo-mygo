package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RichTooltip 是一条带标题与正文的淡入提示。
//
// 标题可以留空，那就只剩一行提示：icon 按钮的说明通常就是这样，
// 不必再拿一个标题去重复它的标签。正文不能缺失：一条空提示是调用点
// 上的缺陷。
func RichTooltip(anchor ui.Element, title, text string) ui.Element {
	c := ui.Current()
	if text == "" {
		panic(fmt.Sprintf("overlay: RichTooltip %q has no text", title))
	}
	t := ui.Untrack(c.Theme)
	anchor.Description(text)
	ink, paper := s.Palette.Inverse, s.Palette.InverseText
	if ink == (s.Color{}) {
		ink, paper = s.Palette.Text, s.Palette.Background
	}
	tipLabel := text
	if title != "" {
		tipLabel = title
	}
	ui.TooltipBase(anchor, tipLabel, func(tip ui.Element) {
		tip.Style(s.Margin(0, 0, t.Space(1.5), 0)).Style(s.Padding(theme.InsetRow.Pad())).Style(s.Radius(t.Radius)).Style(s.Background(ink)).Style(s.TextColor(paper))
		if title == "" {
			// 一行提示只占它的字需要的宽度；带标题就开一列，
			// 宽到足以让说明读成一行。
			tip.Style(s.MaxWidth(t.Space(80)))
		} else {
			tip.Style(s.Width(t.Space(60)))
		}
		kit.Arrive(tip, s.Transform{Y: t.Space(1)}, 0).Children(func() {
			if title == "" {
				ui.Text(text)
				return
			}
			ui.Column().Style(s.Gap(t.Space(0.5))).Children(func() {
				ui.Text(title).Style(s.FontWeight(s.Bold))
				ui.Text(text).Style(s.FontSize(t.Rem(0.85)), s.TextColor(paper.Alpha(0.8)))
			})
		})
	})
	return anchor
}
