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
	t := ui.Untrack(c.Theme)
	// 横向留 0 是版式决定：这一行由外壳的 gutter 负责左右，档位只管它的呼吸。
	foot := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(4)), s.Padding(theme.InsetCard.Pad(), 0), s.TextColor(s.Palette.TextMuted), s.FontSize(t.Rem(0.85)))
	return kit.Arrive(foot, s.Transform{}, 0).Children(content)
}
