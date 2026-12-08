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
	grow := ui.Keyframes([]ui.Keyframe{
		{Value: 0},
		{At: 200 * time.Millisecond, Value: 1, Ease: ui.EaseOut},
	})
	root := kit.Card().Style(s.Width(s.Fill), s.Overflow(s.Clip))
	return root.Children(func() {
		t := ui.Untrack(func() *ui.Theme { return ui.Current().Theme() })
		bar := ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Bottom(0), s.Width(t.Space(1)), s.Background(s.Palette.Accent)).Style(s.Origin(0.5, 0))
		bar.Style(s.ScaleX(1), s.ScaleY(func() float32 { return grow.Get() }))
		pad := theme.InsetCard.Pad()
		ui.Column().Style(s.Padding(pad, pad, pad, pad+t.Space(3))).Children(content)
	})
}
