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
	t := c.Theme()
	now := c.Now()
	c.After(tomorrow(now).Sub(now))
	bg, edge, fg := s.Palette.Surface, s.Palette.Border, s.Palette.Text
	switch n := days(now, due); {
	case n < 0:
		bg, edge, fg = s.Palette.Danger, s.Palette.Danger, s.Palette.AccentText
	case n <= o.Soon:
		bg, edge, fg = s.Palette.Warning, s.Palette.Warning, s.Palette.AccentText
	}
	text := i18n.FormatDate(locale(), due, i18n.DateOptions{Skeleton: "MMMd"})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Gap(t.Space(1.5)), s.Padding(t.Space(0.5), t.Space(2.5)), s.Radius(999)).Role(ui.RoleText).Label(text)
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Smooth).Get)).Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return edge }, ui.Smooth).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return fg }, ui.Smooth).Get))
	return root.Children(func() {
		ui.Icon(icon.Must("calendar")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		ui.Text(text).Style(s.FontSize(t.Rem(0.85)))
	})
}
