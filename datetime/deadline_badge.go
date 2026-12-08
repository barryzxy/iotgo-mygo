package datetime

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DeadlineBadgeOptions tune a DeadlineBadge.
type DeadlineBadgeOptions struct {
	// Overdue and Today are copy; Later formats days left.
	Overdue, Today, Later string
}

// DeadlineBadge says how far off due is; overdue pulses.
func DeadlineBadge(due time.Time, o DeadlineBadgeOptions) ui.Element {
	c := ui.Current()
	if due.IsZero() {
		panic("datetime: DeadlineBadge needs a due date")
	}
	def(&o.Overdue, "Overdue")
	def(&o.Today, "Due today")
	def(&o.Later, "In %d d")
	t := ui.Untrack(c.Theme)
	// 剩几天只在午夜变：等到明天零点再算一次，平日不必每秒醒来。
	at := waking(func(now time.Time) time.Duration { return tomorrow(now).Sub(now) })
	left := func() int { return days(at.Get(), due) }
	text := func() string {
		switch n := left(); {
		case n < 0:
			return o.Overdue
		case n == 0:
			return o.Today
		default:
			return fmt.Sprintf(o.Later, n)
		}
	}
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999), s.TextColor(s.Palette.AccentText))
	// 底色与脉动都读「还剩几天」：过了午夜自己换一档，逾期那支才呼吸。
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color {
		switch n := left(); {
		case n < 0:
			return s.Palette.Danger
		case n == 0:
			return s.Palette.Warning
		default:
			return s.Palette.Accent
		}
	}, ui.Smooth).Get))
	// 呼吸只在逾期那支转：不逾期就停住，帧别白白地一直要下去。
	pulse := ui.Loop(1200*time.Millisecond, ui.Bounce(ui.EaseInOut))
	breath := []ui.Keyframe{{Value: 0}, {At: 1200 * time.Millisecond, Value: 1, Ease: ui.Bounce(ui.EaseInOut)}}
	ui.Watch(left, func(n, _ int) {
		if n < 0 {
			pulse.Play(breath, ui.KeyframeOptions{Repeat: ui.RepeatForever})
		} else {
			pulse.Stop()
		}
	})
	zoom := func() float32 {
		if left() < 0 {
			return 1 + 0.06*pulse.Get()
		}
		return 1
	}
	root.Style(s.ScaleX(zoom), s.ScaleY(zoom))
	return root.Children(func() {
		ui.Text(text).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold)).ContentTransition(ui.ContentTransition{})
	})
}
