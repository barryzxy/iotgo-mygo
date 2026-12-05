package layout

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// PageFooter is a muted footer row; it fades in.
func PageFooter(c *ui.Context, content func()) ui.Element {
	t := c.Theme()
	// 横向留 0 是版式决定：这一行由外壳的 gutter 负责左右，档位只管它的呼吸。
	foot := ui.Row(c).FillWidth().Gap(t.Space(4)).Padding(theme.InsetCard.Pad(c), 0).TextColor(t.TextMuted).FontSize(t.Rem(0.85))
	return kit.Arrive(foot, ui.Pose{Fade: 1}, 0).Children(content)
}
