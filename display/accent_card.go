package display

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AccentCard is a card with an accent border growing in.
func AccentCard(content func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	root := kit.Card().Style(s.Width(s.Fill), s.Overflow(s.Clip))
	return root.Children(func() {
		// TODO(mygo 1.0): .Width(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): a transform's origin is an attribute in 1.0 (s.Origin(x, y), fractions of the box, its center when not set)
		bar := ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Bottom(0), s.Width(t.Space(1)), s.Background(s.Palette.Accent)).TransformOrigin(0.5, 0)
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
		p := bar.Keyframes("grow", []ui.Keyframe{{Value: 0}, {At: 200 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		bar.Style(s.ScaleX(1), s.ScaleY(p))
		// 四边取同一档，只在左边多让出 Space(3) 避开左侧的强调色块：
		// 那个额外量是避让，不是另一个内衬尺度。
		pad := theme.InsetCard.Pad()
		// TODO(mygo 1.0): .Padding(pad) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Padding(pad, pad, pad, pad+t.Space(3))).Children(content)
	})
}
