package agent

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PromptHistoryOptions name the list and buttons.
type PromptHistoryOptions struct {
	Label, Older, Newer, Format string
}

// PromptHistory recalls earlier prompts with Up and Down; cue Tick.
func PromptHistory(entries []string, at *int, o PromptHistoryOptions) ui.Element {
	c := ui.Current()
	if len(entries) == 0 || at == nil || *at < 0 || *at >= len(entries) {
		panic(fmt.Sprintf("agent: PromptHistory needs entries and a position, got %d of %d", deref(at), len(entries)))
	}
	for _, e := range entries {
		if e == "" {
			panic("agent: PromptHistory entries must not be empty")
		}
	}
	def(&o.Label, "Recent prompts")
	def(&o.Older, "Older")
	def(&o.Newer, "Newer")
	def(&o.Format, "%d of %d")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.Background)).
		Focusable().Role(ui.RoleList).Label(o.Label)
	ui.Effect(func() { root.Focus() })
	root.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(root.FocusWithin())) }, ui.Snappy).Get))
	gen := listGen()
	move := func(d int) {
		*at += d
		bumpList(gen)
		root.SetChanged()
		root.Focus()
		sound.Play(sound.Tick)
		kit.Log("PromptHistory", "at", "index", *at)
	}
	root.OnShortcut(0, ui.KeyUp, func() {
		if *at < len(entries)-1 {
			move(1)
		}
	})
	root.OnShortcut(0, ui.KeyDown, func() {
		if *at > 0 {
			move(-1)
		}
	})
	root.OnKey(func(ev ui.KeyEvent) bool {
		switch ev.Key {
		case ui.KeyUp:
			if *at < len(entries)-1 {
				move(1)
				return true
			}
		case ui.KeyDown:
			if *at > 0 {
				move(-1)
				return true
			}
		}
		return false
	})
	root.Children(func() {
		ui.DynamicOn(gen.Get, func(int) {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(0, 0, 0, t.Space(1))).Children(func() {
				ui.Icon(icon.Must("history")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
				ui.Text(o.Label).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.Grow(1), s.SingleLine(true))
				kit.Numeric(fmt.Sprintf(o.Format, *at+1, len(entries))).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted))
				older := round(o.Older, "arrow-up").Disabled(*at == len(entries)-1)
				newer := round(o.Newer, "arrow-down").Disabled(*at == 0)
				step := func(d int) {
					if d > 0 && *at < len(entries)-1 {
						move(d)
						return
					}
					if d < 0 && *at > 0 {
						move(d)
					}
				}
				older.OnClick(func() { step(1) })
				newer.OnClick(func() { step(-1) })
				older.OnKey(func(ev ui.KeyEvent) bool {
					if ev.Key == ui.KeyUp {
						step(1)
						return true
					}
					return false
				})
				newer.OnKey(func(ev ui.KeyEvent) bool {
					if ev.Key == ui.KeyDown {
						step(-1)
						return true
					}
					return false
				})
			})
			for i, e := range entries {
				on := i == *at
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).
					Role(ui.RoleListItem).Label(e)
				kit.Arrive(row, s.Transform{Y: t.Space(1)}, time.Duration(i)*30*time.Millisecond)
				row.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Accent.Alpha(0.12 * unit(on)) }, ui.Snappy).Get))
				row.Children(func() {
					bar := ui.Box().Style(s.Width(t.Space(0.5)), s.Height(t.Space(4)), s.Radius(999))
					bar.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Accent.Alpha(unit(on)) }, ui.Snappy).Get))
					text := ui.Text(e).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					if !on {
						text.Style(s.TextColor(s.Palette.TextMuted))
					}
				})
			}
		})
	})
	return root
}

func deref(n *int) int {
	if n == nil {
		return -1
	}
	return *n
}
