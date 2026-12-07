package layout

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PageFooter is a muted footer row; it fades in.
func PageFooter(content func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// 横向留 0 是版式决定：这一行由外壳的 gutter 负责左右，档位只管它的呼吸。
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	foot := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(4)), s.Padding(theme.InsetCard.Pad(), 0), s.TextColor(s.Palette.TextMuted), s.FontSize(t.Rem(0.85)))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	return kit.Arrive(foot, s.Transform{}, 0).Children(content)
}
