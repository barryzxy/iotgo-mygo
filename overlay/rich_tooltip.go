package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RichTooltip 是fading tooltip with title and text。
//
// 说明：The title may be empty, leaving a one-line tip: what an icon button's。
// 说明 usually is, with no 标题 repeating the label. Text must。
// not be 缺失; an 空 tip is a 缺陷 at the call site。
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
			// One line takes the room its words need; a 标题 gets a 列。
			// wide enough for the 说明 to 读取 as one。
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
