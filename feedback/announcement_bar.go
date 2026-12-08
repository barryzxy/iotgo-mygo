package feedback

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AnnouncementBarOptions tune an AnnouncementBar.
type AnnouncementBarOptions struct {
	// Every is how long each message shows; 4 s.
	Every time.Duration
}

// AnnouncementBar slides messages up in turn.
func AnnouncementBar(messages []string, o AnnouncementBarOptions) ui.Element {
	c := ui.Current()
	if len(messages) == 0 {
		panic("feedback: AnnouncementBar needs messages")
	}
	for _, m := range messages {
		if m == "" {
			panic("feedback: AnnouncementBar messages need text")
		}
	}
	if o.Every == 0 {
		o.Every = 4 * time.Second
	}
	if o.Every < 0 {
		panic("feedback: AnnouncementBar needs a positive Every")
	}
	t := ui.Untrack(c.Theme)
	h := t.Space(9)
	root := ui.Box().Style(s.Width(s.Fill), s.Height(h), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.Overflow(s.ClipY)).Role(ui.RoleStatus)
	index := ui.NewSignal(0)
	if len(messages) > 1 {
		var cancel func()
		var tick func()
		tick = func() {
			next := (index.Get() + 1) % len(messages)
			index.Set(next)
			kit.Log("AnnouncementBar", "rotated", "index", next)
			cancel = c.After(o.Every, tick)
		}
		cancel = c.After(o.Every, tick)
		ui.OnCleanup(func() {
			if cancel != nil {
				cancel()
			}
		})
	}
	return root.Label(func() string { return messages[index.Get()%len(messages)] }).Children(func() {
		ui.DynamicOn(index.Get, func(n int) {
			ui.Text(messages[n%len(messages)]).Style(
				s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Left(0), s.Right(0),
				s.TextAlign(s.Center), s.Padding(t.Space(2.5), t.Space(4)), s.FontWeight(s.Bold), s.FontSize(t.Rem(0.9)),
				slideMotion(h),
			).Key(n)
		})
	})
}
