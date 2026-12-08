package chat

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EditedMessageOptions tune an EditedMessage mark.
type EditedMessageOptions struct {
	Mark string
}

// EditedMessage is an "(edited)" mark whose tip shows the time.
func EditedMessage(at time.Time, o EditedMessageOptions) ui.Element {
	c := ui.Current()
	if at.IsZero() {
		panic("chat: EditedMessage needs a time")
	}
	def(&o.Mark, "(edited)")
	t := ui.Untrack(c.Theme)
	region := ui.Untrack(c.Region).Peek()
	full := i18n.FormatDate(region.FormatLocale(c.Locale()), at, i18n.DateOptions{Date: i18n.MediumStyle, Time: i18n.ShortStyle})
	root := kit.Muted(o.Mark).Style(s.FontSize(t.Rem(0.75)), s.Italic(true), s.AlignSelf(s.Start)).Tooltip(full)
	return kit.Arrive(root, s.Transform{}, 0)
}
