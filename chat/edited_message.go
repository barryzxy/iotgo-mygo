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
	t := c.Theme()
	full := i18n.FormatDate(c.Region().FormatLocale(c.Locale()), at, i18n.DateOptions{Date: i18n.MediumStyle, Time: i18n.ShortStyle})
	// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Muted(o.Mark).Style(s.FontSize(t.Rem(0.75)), s.Italic(true), s.AlignSelf(s.Start)).Tooltip(full)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	return kit.Arrive(root, s.Transform{}, 0)
}
