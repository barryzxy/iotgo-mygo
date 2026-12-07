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
	t := c.Theme()
	text := fmt.Sprintf(o.Format, percent)
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	badge := ui.Row().Style(s.AlignSelf(s.Start), s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(0.75), t.Space(2.5)), s.Radius(999), s.Background(s.Palette.
		Danger), s.TextColor(s.Palette.
		AccentText)).Role(ui.RoleStatus).Label(text)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(badge, s.Transform{Scale: 0.6}, 0)
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
	wobble := badge.Keyframes("crychic.wobble", []ui.Keyframe{
		{Value: -10}, {At: 140 * time.Millisecond, Value: 8, Ease: ui.EaseOut}, {At: 280 * time.Millisecond, Value: -4, Ease: ui.EaseInOut},
		{At: 420 * time.Millisecond, Value: 0, Ease: ui.EaseOut},
	})
	// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
	return badge.Style(s.Rotate(wobble)).Children(func() {
		ui.Icon(icon.Must("tag")).Style(s.Width(12), s.Height(12))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(text).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
	})
}
