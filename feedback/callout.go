package feedback

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var grow = []ui.Keyframe{{Value: 0}, {At: 320 * time.Millisecond, Value: 1, Ease: ui.EaseOut}}

// Callout is a tinted box whose left border grows in.
func Callout(tone Tone, title string, content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("feedback: Callout needs content")
	}
	t := ui.Untrack(c.Theme)
	col, _ := look(t, tone)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(theme.InsetCard.Pad()), s.PaddingStart(t.Space(5)), s.Radius(t.Radius), s.Background(col.Alpha(0.06)))
	return root.Children(func() {
		edge := ui.Box().Style(s.Position(s.Absolute), s.InsetStart(0), s.Top(0), s.Bottom(0), s.Width(t.Space(1)), s.Background(col), s.Radius(t.Radius, 0, 0, t.Radius)).Style(s.Origin(0.5, 0))
		growAnim := ui.Keyframes(grow)
		edge.Style(s.ScaleX(1), s.ScaleY(func() float32 { return growAnim.Get() }))
		if title != "" {
			ui.Text(title).Style(s.FontWeight(s.Bold), s.TextColor(t.Text.Mix(col, 0.3)))
		}
		content()
	})
}
