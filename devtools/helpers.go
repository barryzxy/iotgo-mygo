// Package devtools holds developer and operations components.
package devtools

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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

// glyph is a Lucide icon size DIP square.
func glyph(name string, size float32) ui.Element {
	return ui.Icon(icon.Must(name)).Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true))
}

// card is the shared arriving card surface.
func card() ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Shadow(style.Palette.Text.Alpha(0.06)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Shadow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Radius(t.Radius*1.5), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Background(style.Palette.Background), style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: style.Palette.
		Text.Alpha(0.06)}))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	return kit.Arrive(root, style.Transform{Y: t.Space(2)}, 0)
}

// tile is a tinted icon square.
func tile(mark string, ink style.Color, size float32) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Background(ink.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	box := ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(ink.Alpha(0.12)), style.TextColor(ink))
	return box.Children(func() { glyph(mark, size*0.5) })
}

// empty is a centered empty-list state.
func empty(mark, text string) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(t.Space(6), t.Space(3)))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(col, style.Transform{Scale: 0.9}, 0).Children(func() {
		tile(mark, style.Palette.TextMuted, t.Space(10))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(text).Style(style.FontSize(t.Rem(0.85)))
	})
}

// meter is a bar filled to share in ink.
func meter(share float32, ink style.Color) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Height(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	bar := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(1.5)), style.Radius(999), style.Background(style.Palette.SurfaceHover))
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
	grow := bar.Keyframes("grow", []ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	w := grow * bar.AnimateTo("share", max(0, min(1, share)), ui.Smooth)
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	col := bar.AnimateColor("ink", ink, ui.Snappy)
	return bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * w, H: r.H}, col, 999)
	}))
}

// track is a switch drawing with a sliding knob.
func track(on, hover bool) {
	c := ui.Current()
	t := c.Theme()
	b := ui.Box().Style(style.Width(t.Space(9)), style.Height(t.Space(5))).Style(style.NoShrink(true), style.Radius(999))
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.SurfaceHover.Mix(t.Border, 0.6*unit(hover)).Mix(t.Accent, unit(on)) }, ui.Snappy).Get))
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	x := b.AnimateTo("knob", unit(on), ui.Snappy)
	pad := t.Space(0.5)
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		d := r.H - 2*pad
		p.Fill(ui.Rect{X: r.X + pad + x*(r.W-r.H), Y: r.Y + pad, W: d, H: d}, style.Palette.Background, d/2)
	})
}

// outline is a bordered action with an icon.
func outline(label, text, mark string, ink style.Color) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.Padding(t.Space(1.5), t.Space(2.5)), style.Radius(t.Radius), style.NoShrink(true)))
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Background.Mix(ink.Alpha(0.1), unit(b.Hovered())) }, ui.Snappy).Get))
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	b.Style(style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color { return t.Border.Mix(ink, unit(b.Hovered())*0.6) }, ui.Snappy).Get)).Style(style.TextColor(ink))
	return b.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
			glyph(mark, 14)
			// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(text).Style(style.FontSize(t.Rem(0.78)), style.FontWeight(style.Bold), style.NoShrink(true))
		})
	})
}

// Stage is a deploy environment.
type Stage int

const (
	StageDevelopment Stage = iota
	StagePreview
	StageStaging
	StageProduction
)

func stageInk(t *ui.Theme, s Stage) style.Color {
	return [...]style.Color{t.Success, t.Accent, t.Warning, t.Danger}[s]
}

func validStage(component string, s Stage) {
	if s < StageDevelopment || s > StageProduction {
		panic(fmt.Sprintf("devtools: %s stage %d is not Development to Production", component, s))
	}
}

// StepState is where a pipeline step stands.
type StepState int

const (
	StepPending StepState = iota
	StepRunning
	StepDone
	StepFailed
)

// stepMark is a step's icon; running spins.
func stepMark(s StepState) {
	c := ui.Current()
	// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
	c.Key(s)
	switch s {
	case StepRunning:
		g := glyph("loader-circle", 16).Style(style.TextColor(style.Palette.Accent))
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
		g.Rotate(360 * float32(g.Loop("spin", time.Second, ui.Linear)))
	case StepDone:
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(glyph("circle-check", 16).Style(style.TextColor(style.Palette.Success)), style.Transform{Scale: 0.4}, 0)
	case StepFailed:
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(glyph("circle-x", 16).Style(style.TextColor(style.Palette.Danger)), style.Transform{Scale: 0.4}, 0)
	default:
		glyph("circle-dashed", 16).Style(style.TextColor(style.Palette.TextMuted))
	}
}

// dot joins two meta texts with a drawn dot.
func dot() {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Background(style.Palette.TextMuted.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(style.Width(t.Space(0.75)), style.Height(t.Space(0.75))).Style(style.NoShrink(true), style.Radius(999), style.Background(style.Palette.TextMuted.Alpha(0.6)))
}

// unique panics when items repeat or are blank.
func unique(component string, items []string) {
	seen := map[string]bool{}
	for _, s := range items {
		if strings.TrimSpace(s) == "" || seen[s] {
			panic(fmt.Sprintf("devtools: %s item %q is blank or repeated", component, s))
		}
		seen[s] = true
	}
}

// HealthState is how a service or endpoint is doing.
type HealthState int

const (
	HealthUp HealthState = iota
	HealthDegraded
	HealthDown
)

func healthInk(t *ui.Theme, h HealthState) style.Color {
	return [...]style.Color{t.Success, t.Warning, t.Danger}[h]
}

func validHealth(component, label string, h HealthState) {
	if h < HealthUp || h > HealthDown {
		panic(fmt.Sprintf("devtools: %s %q state %d is not Up to Down", component, label, h))
	}
}

// Level is a log level.
type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

// levelInk colors a level.
func levelInk(t *ui.Theme, l Level) style.Color {
	return [...]style.Color{t.TextMuted, t.Accent, t.Warning, t.Danger}[l]
}

func validLevel(component string, l Level) {
	if l < LevelDebug || l > LevelError {
		panic(fmt.Sprintf("devtools: %s level %d is not Debug to Error", component, l))
	}
}

// statusInk colors an HTTP status.
func statusInk(t *ui.Theme, code int) style.Color {
	switch {
	case code >= 500:
		return t.Danger
	case code >= 400:
		return t.Warning
	case code >= 300:
		return t.Accent
	}
	return t.Success
}

// methodInk colors an HTTP method.
func methodInk(t *ui.Theme, method string) style.Color {
	switch method {
	case "GET":
		return t.Accent
	case "POST":
		return t.Success
	case "DELETE":
		return t.Danger
	}
	return t.Warning
}

// took formats a duration as ms or s.
func took(d time.Duration) string {
	if d < time.Second {
		return strconv.FormatFloat(math.Round(float64(d)/float64(time.Millisecond)*10)/10, 'f', -1, 64) + " ms"
	}
	return strconv.FormatFloat(math.Round(d.Seconds()*100)/100, 'f', -1, 64) + " s"
}

// spark is a line through values scaled into r.
func spark(r ui.Rect, values []float64, lo, hi float64) *ui.Path {
	var p ui.Path
	span := hi - lo
	if span <= 0 {
		span = 1
	}
	for i, v := range values {
		x := r.X
		if len(values) > 1 {
			x += r.W * float32(i) / float32(len(values)-1)
		}
		y := r.Y + r.H - r.H*float32((v-lo)/span)
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	return &p
}

// ring is a circle path starting at the top, clockwise.
func ring(cx, cy, r float32) *ui.Path {
	const k = 0.5522847498
	var p ui.Path
	p.MoveTo(cx, cy-r)
	p.CubeTo(cx+r*k, cy-r, cx+r, cy-r*k, cx+r, cy)
	p.CubeTo(cx+r, cy+r*k, cx+r*k, cy+r, cx, cy+r)
	p.CubeTo(cx-r*k, cy+r, cx-r, cy+r*k, cx-r, cy)
	p.CubeTo(cx-r, cy-r*k, cx-r*k, cy-r, cx, cy-r)
	return p.Close()
}

// number groups an integer for the current locale.
func number(n any) string {
	c := ui.Current()
	return i18n.FormatNumber(c.Region().FormatLocale(c.Locale()), n, i18n.NumberOptions{Integer: true})
}

// countdown is whole seconds left; it wakes each second.
func countdown(until time.Time) int64 {
	c := ui.Current()
	now := c.Now()
	// Unix seconds: Sub saturates past 292 years.
	secs := until.Unix() - now.Unix()
	if until.Nanosecond() > now.Nanosecond() {
		secs++
	}
	if secs <= 0 {
		return 0
	}
	frac := time.Duration((until.Nanosecond() - now.Nanosecond() + 1e9) % 1e9)
	if frac == 0 {
		frac = time.Second
	}
	// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
	c.After(frac + time.Millisecond)
	return secs
}

// span formats seconds as its two largest units.
func span(secs int64) string {
	switch {
	case secs >= 86400:
		return fmt.Sprintf("%dd %dh", secs/86400, secs/3600%24)
	case secs >= 3600:
		return fmt.Sprintf("%dh %dm", secs/3600, secs/60%60)
	case secs >= 60:
		return fmt.Sprintf("%dm %ds", secs/60, secs%60)
	}
	return fmt.Sprintf("%ds", secs)
}

// bounds is the least and greatest of values.
func bounds(component string, values []float64) (lo, hi float64) {
	if len(values) == 0 {
		panic(fmt.Sprintf("devtools: %s needs values", component))
	}
	lo, hi = values[0], values[0]
	for _, v := range values {
		if !finite(v) {
			panic(fmt.Sprintf("devtools: %s value %v is not finite", component, v))
		}
		lo, hi = min(lo, v), max(hi, v)
	}
	if !finite(hi - lo) {
		panic(fmt.Sprintf("devtools: %s range overflows", component))
	}
	return lo, hi
}
