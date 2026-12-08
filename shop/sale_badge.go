package shop

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SaleBadgeOptions word the badge, "%d" taking the percent.
type SaleBadgeOptions struct{ Format string }

// SaleBadge is a tagged discount badge that wobbles in.
func SaleBadge(percent int, o SaleBadgeOptions) ui.Element {
	c := ui.Current()
	if percent <= 0 || percent > 100 {
		panic(fmt.Sprintf("shop: SaleBadge percent %d is outside 1..100", percent))
	}
	def(&o.Format, "-%d%%")
	t := ui.Untrack(c.Theme)
	text := fmt.Sprintf(o.Format, percent)
	badge := ui.Row().Style(s.AlignSelf(s.Start), s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(0.75), t.Space(2.5)), s.Radius(999), s.Background(s.Palette.Danger), s.TextColor(s.Palette.AccentText)).Role(ui.RoleStatus).Label(text)
	kit.Arrive(badge, s.Transform{Scale: 0.6}, 0)
	// 入场摆动改成一次性的 ui.Keyframes：旧代码挂在 badge 上的按帧动画在 1.0 收进动画值，
	// 摆动角度经 s.Rotate 绑定它每帧的读数。
	wobble := ui.Keyframes([]ui.Keyframe{
		{Value: -10}, {At: 140 * time.Millisecond, Value: 8, Ease: ui.EaseOut}, {At: 280 * time.Millisecond, Value: -4, Ease: ui.EaseInOut},
		{At: 420 * time.Millisecond, Value: 0, Ease: ui.EaseOut},
	})
	return badge.Style(s.Rotate(func() float32 { return wobble.Get() })).Children(func() {
		ui.Icon(icon.Must("tag")).Style(s.Width(12), s.Height(12))
		ui.Text(text).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
	})
}
