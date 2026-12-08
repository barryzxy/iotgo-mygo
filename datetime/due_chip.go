package datetime

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DueChipOptions tune a DueChip.
type DueChipOptions struct {
	// Soon is the days ahead that warn; 2 when zero.
	Soon int
}

// DueChip shows a due date tinted by its nearness.
func DueChip(due time.Time, o DueChipOptions) ui.Element {
	c := ui.Current()
	if due.IsZero() || o.Soon < 0 {
		panic(fmt.Sprintf("datetime: DueChip needs a due date and Soon >= 0, not %d", o.Soon))
	}
	if o.Soon == 0 {
		o.Soon = 2
	}
	t := ui.Untrack(c.Theme)
	loc := locale()
	// 近不近只在午夜换档：等明天零点再算，不必为它守着秒针。
	at := waking(func(now time.Time) time.Duration { return tomorrow(now).Sub(now) })
	left := func() int { return days(at.Get(), due) }
	text := i18n.FormatDate(loc, due, i18n.DateOptions{Skeleton: "MMMd"})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Gap(t.Space(1.5)), s.Padding(t.Space(0.5), t.Space(2.5)), s.Radius(999)).Role(ui.RoleText).Label(text)
	// 三档颜色都读「还剩几天」，过了午夜自己换一身。
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color {
		if n := left(); n < 0 {
			return s.Palette.Danger
		} else if n <= o.Soon {
			return s.Palette.Warning
		}
		return s.Palette.Surface
	}, ui.Smooth).Get)).Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color {
		if n := left(); n < 0 {
			return s.Palette.Danger
		} else if n <= o.Soon {
			return s.Palette.Warning
		}
		return s.Palette.Border
	}, ui.Smooth).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color {
		if left() <= o.Soon {
			return s.Palette.AccentText
		}
		return s.Palette.Text
	}, ui.Smooth).Get))
	return root.Children(func() {
		ui.Icon(icon.Must("calendar")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		ui.Text(text).Style(s.FontSize(t.Rem(0.85)))
	})
}
