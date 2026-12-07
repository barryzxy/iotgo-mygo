// Package agent holds prompt, run and answer components.
package agent

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// def fills an empty string with its default.
func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

func unit(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

// StepState is the state of a step or tool call.
type StepState uint8

// Step states.
const (
	StepPending StepState = iota
	StepRunning
	StepDone
	StepFailed
)

// Source is a web page an answer cites.
type Source struct {
	Title, Host, URL, Snippet string
}

func validSource(component string, s Source) {
	if s.Title == "" || s.Host == "" || s.URL == "" {
		panic(fmt.Sprintf("agent: %s source needs a title, a host and a URL", component))
	}
}

// mark draws a state: dashed, spinning, checked or crossed.
func mark(s StepState) ui.Element {
	c := ui.Current()
	t := c.Theme()
	box := ui.Box().Style(style.Width(t.Space(5)), style.Height(t.Space(5))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center))
	return box.Children(func() {
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(s)
		switch s {
		case StepRunning:
			ic := ui.Icon(icon.Must("loader-circle")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.TextColor(style.Palette.Accent))
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
			ic.Style(style.Rotate(360 * float32(ic.Loop("spin", time.Second, ui.Linear))))
		case StepDone:
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(ui.Icon(icon.Must("circle-check")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.TextColor(style.Palette.Success)), style.Transform{Scale: 0.4}, 0)
		case StepFailed:
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(ui.Icon(icon.Must("circle-x")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.TextColor(style.Palette.Danger)), style.Transform{Scale: 0.4}, 0)
		default:
			ui.Icon(icon.Must("circle-dashed")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.TextColor(style.Palette.TextMuted))
		}
	})
}

// stateBadge is a colored pill naming s.
func stateBadge(s StepState, pending, running, done, failed string) ui.Element {
	c := ui.Current()
	text, v := pending, display.BadgeNeutral
	switch s {
	case StepRunning:
		text, v = running, display.BadgeAccent
	case StepDone:
		text, v = done, display.BadgeSuccess
	case StepFailed:
		text, v = failed, display.BadgeDanger
	}
	// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
	c.Key(s)
	return display.Badge(text, display.BadgeOptions{Variant: v})
}

// tile is a tinted rounded square holding an icon.
func tile(glyph string, ink style.Color, side float32) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Background(ink.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Box().Style(style.Width(side), style.Height(side)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(ink.Alpha(0.12)), style.TextColor(ink)).
		Children(func() { ui.Icon(icon.Must(glyph)).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)) })
}

// hostTile is a site's first letter in a tinted square.
func hostTile(host string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	r, _ := utf8.DecodeRuneInString(host)
	// TODO(mygo 1.0): .Radius(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(style.Palette.Accent.Alpha(0.14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Box().Style(style.Width(t.Space(5)), style.Height(t.Space(5))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Space(1)), style.Background(style.Palette.Accent.Alpha(0.14))).
		Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(string(unicode.ToUpper(r))).Style(style.FontSize(t.Rem(0.7)), style.FontWeight(style.Bold), style.TextColor(style.Palette.Accent))
		})
}

// meterInk turns accent, warning, then danger as share fills.
func meterInk(share float64) style.Color {
	switch {
	case share >= 0.95:
		return style.Palette.Danger
	case share >= 0.8:
		return style.Palette.Warning
	}
	return style.Palette.Accent
}

// bar is a thin track filled to share in ink.
func bar(key string, share float64, ink style.Color) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Height(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	track := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(1.5)), style.Radius(999), style.Background(style.Palette.SurfaceHover))
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	w := track.AnimateTo(key, float32(min(max(share, 0), 1)), ui.Smooth)
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	ink = track.AnimateColor(key+".ink", ink, ui.Snappy)
	return track.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		if w > 0 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(r.H, r.W*w), H: r.H}, ink, 999)
		}
	}))
}

// round is an icon button; the caller plays its cue.
func round(name, glyph string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(style.Width(t.Space(8)), style.Height(t.Space(8))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(999)))
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return style.Palette.SurfaceHover.Alpha(unit(b.Hovered())) }, ui.Snappy).Get))
	return b.Children(func() {
		ui.Icon(icon.Must(glyph)).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
	})
}

// tag is a small muted pill of text.
func tag(text string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return kit.Muted(text).Style(style.FontSize(t.Rem(0.75)), style.Padding(t.Space(0.5), t.Space(1.5)), style.Radius(999), style.Background(style.Palette.Surface))
}

// clock writes d as m:ss, or h:mm:ss past an hour.
func clock(d time.Duration) string {
	s := int64(d / time.Second)
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// ends gives back and forth glyphs and keys.
func ends() (back, forth string) {
	c := ui.Current()
	back, forth = "chevron-left", "chevron-right"
	if c.Direction() == ui.RightToLeft {
		back, forth = forth, back
	}
	return back, forth
}

// released plays Tick after a drag or key move.
func released(s ui.Element, component string, value float64) {
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	moved := ui.Local(s, "moved", func() bool { return false })
	*moved = *moved || s.Changed()
	if _, _, held := s.Dragged(); *moved && !held {
		*moved = false
		sound.Play(sound.Tick)
		kit.Log(component, "changed", "value", value)
	}
}

// prefixLines returns s through the end of its nth line.
func prefixLines(s string, n int) string {
	if n <= 0 {
		return ""
	}
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			n--
			if n == 0 {
				return s[:i+1]
			}
		}
	}
	return s
}
