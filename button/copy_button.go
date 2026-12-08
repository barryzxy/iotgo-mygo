package button

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// copyText reads what v says now: a plain string, or a reader of one.
func copyText[V ui.StringValue](v V) string {
	switch x := any(v).(type) {
	case func() string:
		return x()
	case interface{ Get() string }:
		return x.Get()
	case string:
		return x
	}
	// A named string type.
	return fmt.Sprint(v)
}

// CopyButton writes text and briefly shows a check. Given a function, signal
// or memo, it writes what that says at the click: a read-only copy of a
// field that the app keeps changing does. The click is the write itself, so a
// caller must not add another OnClick: it would replace the write.
func CopyButton[V ui.StringValue](label string, text V) ui.Element {
	c := ui.Current()
	copied := ui.NewSignal(false)
	deadline := ui.NewSignal(time.Time{})

	b := textBase(label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface))

	// The check is folded away by a Watch: a write of `copied` belongs to an
	// apply rather than to an Effect, and the deadline says how long to wait.
	ui.Watch(func() time.Time {
		if !copied.Get() {
			return time.Time{}
		}
		return deadline.Get()
	}, func(until, _ time.Time) {
		if until.IsZero() {
			return
		}
		wait := until.Sub(c.Now())
		if wait <= 0 {
			copied.Set(false)
			return
		}
		cancel := c.After(wait, func() { copied.Set(false) })
		ui.OnCleanup(cancel)
	})

	b.OnClick(func() {
		c.WriteClipboard(copyText(text))
		copied.Set(true)
		deadline.Set(c.Now().Add(2 * time.Second))
		sound.Play(sound.Pop)
		kit.Log("CopyButton", "copied")
	})

	b.Children(func() {
		ui.Show(func() bool { return copied.Get() }, func() {
			ui.Icon(icon.Must("check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
		})
		ui.Show(func() bool { return !copied.Get() }, func() {
			ui.Icon(icon.Must("copy")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
		})
		ui.Text(label).Style(s.SingleLine(true))
	})
	return b
}
