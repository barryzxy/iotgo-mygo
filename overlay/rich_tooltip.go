package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RichTooltip is a fading tooltip with title and text.
//
// The title may be empty, leaving a one-line tip: what an icon button's
// explanation usually is, with no heading repeating the label. Text must
// not be missing; an empty tip is a bug at the call site.
func RichTooltip(anchor ui.Element, title, text string) ui.Element {
	c := ui.Current()
	if text == "" {
		panic(fmt.Sprintf("overlay: RichTooltip %q has no text", title))
	}
	t := c.Theme()
	anchor.Description(text)
	ink, paper := s.Palette.Inverse, s.Palette.InverseText
	if ink == (s.Color{}) {
		ink, paper = s.Palette.Text, s.Palette.Background
	}
	// TODO(mygo 1.0): ui.TooltipBase takes the tip's text in 1.0, which also names the anchor for assistive technology: ui.TooltipBase(anchor, text, fn)
	return ui.TooltipBase(anchor, func(tip ui.Element) {
		tip.Style(s.Margin(0, 0, t.Space(1.5), 0)).Style(s.Padding(theme.InsetRow.Pad())).Style(s.Radius(t.Radius)).Style(s.Background(ink)).Style(s.TextColor(paper))
		if title == "" {
			// One line takes the room its words need; a heading gets a column
			// wide enough for the explanation to read as one.
			tip.Style(s.MaxWidth(t.Space(80)))
		} else {
			tip.Style(s.Width(t.Space(60)))
		}
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(tip, s.Transform{Y: t.Space(1)}, 0).Children(func() {
			if title == "" {
				ui.Text(text)
				return
			}
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Gap(t.Space(0.5))).Children(func() {
				ui.Text(title).Style(s.FontWeight(s.Bold))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(paper.Alpha(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(text).Style(s.FontSize(t.Rem(0.85)), s.TextColor(paper.Alpha(0.8)))
			})
		})
	})
}
