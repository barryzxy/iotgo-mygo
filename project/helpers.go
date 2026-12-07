// Package project holds task management components.
package project

import (
	"fmt"
	"hash/fnv"
	"math"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Task is one project task; Assignee and Due are optional.
type Task struct {
	ID, Title, Assignee, Due string
	Labels                   []string
	Done                     bool
}

// PriorityLevel is a task priority.
type PriorityLevel uint8

const (
	Urgent PriorityLevel = iota
	High
	Medium
	Low
)

// TaskStatus is a task state.
type TaskStatus uint8

const (
	Todo TaskStatus = iota
	Doing
	Done
)

func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

func unit(v bool) float32 {
	if v {
		return 1
	}
	return 0
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// percent rounds a share; 100 only when full.
func percent(v float64) int {
	if v < 1 {
		return min(99, int(math.Round(v*100)))
	}
	return int(math.Round(v * 100))
}

func validTask(component string, task Task) {
	if task.ID == "" || task.Title == "" {
		panic(fmt.Sprintf("project: %s has a task %q without ID or title", component, task.ID))
	}
}

func priorityText(level PriorityLevel, urgent, high, medium, low string) string {
	switch level {
	case Urgent:
		return urgent
	case High:
		return high
	case Medium:
		return medium
	default:
		return low
	}
}

func statusText(status TaskStatus, todo, doing, done string) string {
	switch status {
	case Todo:
		return todo
	case Doing:
		return doing
	default:
		return done
	}
}

// priorityLook is a level's icon and ink.
func priorityLook(t *ui.Theme, level PriorityLevel) (string, style.Color) {
	switch level {
	case Urgent:
		return "flame", t.Danger
	case High:
		return "chevrons-up", t.Warning
	case Medium:
		return "equal", t.Accent
	}
	return "chevrons-down", t.TextMuted
}

// statusLook is a status's icon and ink.
func statusLook(t *ui.Theme, status TaskStatus) (string, style.Color) {
	switch status {
	case Doing:
		return "circle-dot", t.Accent
	case Done:
		return "circle-check", t.Success
	}
	return "circle-dashed", t.TextMuted
}

// labelInk colors a label by its name, the same everywhere.
func labelInk(t *ui.Theme, name string) style.Color {
	h := fnv.New32a()
	h.Write([]byte(name))
	return []style.Color{t.Accent, t.Success, t.Warning, t.Danger}[h.Sum32()%4]
}

func progress(value float64, color style.Color) ui.Element {
	c := ui.Current()
	if value < 0 || value > 1 || !finite(value) {
		panic("project: progress must be in [0,1]")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Height(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	bar := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(1.5)), style.Radius(999), style.Overflow(style.Clip), style.Background(style.Palette.SurfaceHover))
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	w := bar.AnimateTo("progress", float32(value), ui.Smooth)
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	tint := bar.AnimateColor("ink", color, ui.Snappy)
	bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * w, H: r.H}, tint, 999)
	}))
	return bar
}

// card is the shared arriving card surface.
func card() ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	return kit.Arrive(kit.Card().Style(style.Width(style.Fill)).Role(ui.RoleGroup), style.Transform{Y: t.Space(2)}, 0)
}

// glyph is a small icon in the current text color.
func glyph(name string, size float32) ui.Element {
	return ui.Icon(icon.Must(name)).Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true))
}

// pill is a choice chip tinted by ink while on.
func pill(label string, on bool, ink style.Color, content func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.Padding(t.Space(1), t.Space(2.5)), style.Radius(999), style.NoShrink(true)).Checked(on))
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
		return t.Background.Mix(t.SurfaceHover, unit(b.Hovered())).Mix(ink.Alpha(0.14), unit(on))
	}, ui.Snappy).Get))
	// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
	b.Style(style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color { return t.Border.Mix(ink, unit(on)) }, ui.Snappy).Get))
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	b.Style(style.TextColor(ui.AnimateColorTo(func() style.Color { return t.Text.Mix(ink, unit(on)) }, ui.Snappy).Get))
	return b.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Gap(t.Space(1)), style.Align(style.Center)).Children(content)
	})
}

// tile is a tinted rounded icon square.
func tile(name string, ink style.Color) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Background(ink.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Box().Style(style.Width(t.Space(8)), style.Height(t.Space(8))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(ink.Alpha(0.12)), style.TextColor(ink)).Children(func() { glyph(name, 16) })
}

// tag is a small rounded label in ink.
func tag(text string, ink style.Color) ui.Element {
	return fitTag(text, ink, math.MaxFloat32)
}

// fitTag is a tag at most room wide.
func fitTag(text string, ink style.Color, room float32) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(ink.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Row().Style(style.NoShrink(true), style.Gap(t.Space(1)), style.Align(style.Center), style.Padding(t.Space(0.25), t.Space(1.5)), style.Radius(999), style.Background(ink.Alpha(0.12)), style.TextColor(ink)).Children(func() {
		ui.Box().Style(style.Width(t.Space(1.5)), style.Height(t.Space(1.5))).Style(style.NoShrink(true), style.Radius(999), style.Background(ink))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.65)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .MaxWidth(min(t.Space(40), max(0, room-t.Space(5.5)))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(text).Style(style.FontSize(t.Rem(0.65)), style.FontWeight(style.Bold), style.NoShrink(true), style.MaxWidth(min(t.Space(40), max(0, room-t.Space(5.5)))), style.SingleLine(true))
	})
}

// unique panics when names repeat or are empty.
func unique(component string, names []string) {
	seen := map[string]bool{}
	for _, name := range names {
		if name == "" || seen[name] {
			panic(fmt.Sprintf("project: %s has an empty or repeated %q", component, name))
		}
		seen[name] = true
	}
}
