package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// RichTooltip is a fading tooltip with title and text.
//
// The title may be empty, leaving a one-line tip: what an icon button's
// explanation usually is, with no heading repeating the label. Text must
// not be missing; an empty tip is a bug at the call site.
func RichTooltip(c *ui.Context, anchor ui.Element, title, text string) ui.Element {
	if text == "" {
		panic(fmt.Sprintf("overlay: RichTooltip %q has no text", title))
	}
	t := c.Theme()
	anchor.Description(text)
	ink, paper := t.Inverse, t.InverseText
	if ink == (ui.Color{}) {
		ink, paper = t.Text, t.Background
	}
	return ui.TooltipBase(c, anchor, func(tip ui.Element) {
		tip.Margin(0, 0, t.Space(1.5), 0).Padding(theme.InsetRow.Pad(c)).Radius(t.Radius).
			Background(ink).TextColor(paper)
		if title == "" {
			// One line takes the room its words need; a heading gets a column
			// wide enough for the explanation to read as one.
			tip.MaxWidth(t.Space(80))
		} else {
			tip.Width(t.Space(60))
		}
		kit.Arrive(tip, ui.Pose{Y: t.Space(1), Fade: 1}, 0).Children(func() {
			if title == "" {
				ui.Text(c, text)
				return
			}
			ui.Column(c).Gap(t.Space(0.5)).Children(func() {
				ui.Text(c, title).Bold()
				ui.Text(c, text).FontSize(t.Rem(0.85)).TextColor(paper.Alpha(0.8))
			})
		})
	})
}
