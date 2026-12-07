// Package agent holds prompt, run and answer components.
package agent

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"strings"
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

// wireHover tracks pointer hover for animated styles.
func wireHover(e ui.Element) *ui.Signal[bool] {
	h := ui.NewSignal(false)
	e.OnHover(h.Set)
	return h
}

// listGen drives ui.DynamicOn so mutable slices can rebuild rows.
func listGen() *ui.Signal[int] { return ui.NewSignal(0) }

func bumpList(gen *ui.Signal[int]) { gen.Set(gen.Get() + 1) }

func planStepsKey(steps []PlanStep) string {
	var b strings.Builder
	for _, s := range steps {
		fmt.Fprintf(&b, "%s:%d:%s;", s.Title, s.State, s.Detail)
	}
	return b.String()
}

func modelsKey(models []Model) string {
	var b strings.Builder
	for _, m := range models {
		fmt.Fprint(&b, m.Name, ";")
	}
	return b.String()
}

func savedPromptsKey(prompts []SavedPrompt) string {
	var b strings.Builder
	for _, p := range prompts {
		fmt.Fprint(&b, p.Title, ";")
	}
	return b.String()
}

// extGen bumps when external state read through read() changes.
func extGen[T comparable](read func() T) *ui.Signal[int] {
	gen := listGen()
	onFrame(read, func(_, _ T) { bumpList(gen) })
	return gen
}

// onFrame calls fn when read() changes each frame (external app state).
func onFrame[T comparable](read func() T, fn func(v, was T)) {
	var last T
	ui.OnFrame(func(ui.Frame) bool {
		v := read()
		if v != last {
			was := last
			last = v
			fn(v, was)
		}
		return true
	})
}

// rowExit fades a removed row out.
var rowExit = style.Of(
	style.Exit(style.Opacity(0)),
	ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 160 * time.Millisecond}, Opacity: true}),
)

var rowMotion = style.Of(
	ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true, Size: true}),
	style.Exit(style.Collapse(true)),
)

// searchField has a search icon and clear button.
func searchField(value *ui.Signal[string], placeholder string) ui.Element {
	c := ui.Current()
	if value == nil {
		panic("agent: searchField needs a value")
	}
	if placeholder == "" {
		placeholder = "Search"
	}
	t := c.Theme()
	root := ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(t.Space(2)), style.Padding(0, t.Space(2)), style.Radius(t.Radius), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border))
	cleared := ui.NewSignal(false)
	return root.Children(func() {
		ui.Icon(icon.Must("search")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.TextColor(style.Palette.TextMuted))
		ui.TextInput(value).Placeholder(placeholder).Style(style.Grow(1), style.Padding(t.Space(2), 0))
		if cleared.Peek() {
			cleared.Set(false)
			root.SetChanged()
			sound.Play(sound.Close)
			kit.Log("SearchField", "cleared")
		}
		ui.Show(func() bool { return value.Get() != "" }, func() {
			clear := ui.ButtonBase().Key("clear").Label("Clear search").Style(style.Padding(t.Space(1)), style.TextColor(style.Palette.TextMuted))
			kit.Arrive(kit.Press(clear), style.Transform{Scale: 0.5}, 0).Children(func() {
				ui.Icon(icon.Must("x")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx))
			})
			kit.Click(clear, sound.Close, func() {
				value.Set("")
				root.SetChanged()
				kit.Log("SearchField", "cleared")
			})
		})
	})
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
		switch s {
		case StepRunning:
			spin := ui.Loop(time.Second, ui.Linear)
			ui.Icon(icon.Must("loader-circle")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.TextColor(style.Palette.Accent), style.Rotate(func() float32 { return spin.Get() * 360 }))
		case StepDone:
			kit.Arrive(ui.Icon(icon.Must("circle-check")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.TextColor(style.Palette.Success)), style.Transform{Scale: 0.4}, 0)
		case StepFailed:
			kit.Arrive(ui.Icon(icon.Must("circle-x")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.TextColor(style.Palette.Danger)), style.Transform{Scale: 0.4}, 0)
		default:
			ui.Icon(icon.Must("circle-dashed")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.TextColor(style.Palette.TextMuted))
		}
	})
}

// stateBadge is a colored pill naming s.
func stateBadge(s StepState, pending, running, done, failed string) ui.Element {
	text, v := pending, display.BadgeNeutral
	switch s {
	case StepRunning:
		text, v = running, display.BadgeAccent
	case StepDone:
		text, v = done, display.BadgeSuccess
	case StepFailed:
		text, v = failed, display.BadgeDanger
	}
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
	_ = key
	track := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(1.5)), style.Radius(999), style.Background(style.Palette.SurfaceHover))
	fill := ui.AnimateTo(func() float32 { return float32(min(max(share, 0), 1)) }, ui.Smooth)
	col := ui.AnimateColorTo(func() style.Color { return ink }, ui.Snappy)
	return track.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		if w := fill.Get(); w > 0 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: max(r.H, r.W*w), H: r.H}, col.Get(), 999)
		}
	}))
}

// round is an icon button; the caller plays its cue.
func round(name, glyph string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(style.Width(t.Space(8)), style.Height(t.Space(8))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(999)))
	bHot := wireHover(b)
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return style.Palette.SurfaceHover.Alpha(unit(bHot.Get())) }, ui.Snappy).Get))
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

// sliderCue plays Tick when a slider value changes.
func sliderCue(sl ui.Element, component string, read func() float64) {
	sl.OnChange(func() {
		sound.Play(sound.Tick)
		kit.Log(component, "changed", "value", read())
	})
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
