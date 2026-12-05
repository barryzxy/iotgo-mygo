package display

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

// AccentCard is a card with an accent border growing in.
func AccentCard(c *ui.Context, content func()) ui.Element {
	t := c.Theme()
	root := kit.Card(c).FillWidth().Clip()
	return root.Children(func() {
		bar := ui.Box(c).Absolute().Left(0).Top(0).Bottom(0).Width(t.Space(1)).Background(t.Accent).TransformOrigin(0.5, 0)
		p := bar.Keyframes("grow", []ui.Keyframe{{Value: 0}, {At: 200 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
		bar.Scale(1, p)
		// 四边取同一档，只在左边多让出 Space(3) 避开左侧的强调色块：
		// 那个额外量是避让，不是另一个内衬尺度。
		pad := theme.InsetCard.Pad(c)
		ui.Column(c).Padding(pad, pad, pad, pad+t.Space(3)).Children(content)
	})
}
