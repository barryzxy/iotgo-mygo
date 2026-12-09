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
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(style.Width(style.Fill), style.Radius(t.Radius*1.5), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Background(style.Palette.Background), style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: style.Palette.
		Text.Alpha(0.06)}))
	return kit.Arrive(root, style.Transform{Y: t.Space(2)}, 0)
}

// tile is a tinted icon square.
func tile(mark string, ink style.Color, size float32) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	box := ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(ink.Alpha(0.12)), style.TextColor(ink))
	return box.Children(func() { glyph(mark, size*0.5) })
}

// empty is a centered empty-list state.
func empty(mark, text string) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	col := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(t.Space(6), t.Space(3)))
	kit.Arrive(col, style.Transform{Scale: 0.9}, 0).Children(func() {
		tile(mark, style.Palette.TextMuted, t.Space(10))
		kit.Muted(text).Style(style.FontSize(t.Rem(0.85)))
	})
}

// meter is a bar filled to share in ink.
func meter(share float32, ink style.Color) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	bar := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(1.5)), style.Radius(999), style.Background(style.Palette.SurfaceHover))
	grow := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	frac := max(0, min(1, share))
	// 填充比例是动画读数：Draw 里用 Peek，靠 follow 每变一步重画一次。
	w := ui.AnimateTo(func() float32 { return frac }, ui.Smooth)
	bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * grow.Peek() * w.Peek(), H: r.H}, ink, 999)
	}))
	follow(bar, grow, w)
	return bar
}

// follow repaints el whenever an animation moves: a Draw reads with Peek,
// and nothing follows it unless a repaint is asked for.
func follow(el ui.Element, anims ...*ui.Animated) {
	for _, a := range anims {
		ui.Watch(a.Get, func(_, _ float32) { el.Repaint() })
	}
}

// track is a switch drawing with a sliding knob; hover arrives as a read
// so the colors follow it instead of freezing at assembly.
func track(on bool, hover func() bool) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := ui.Box().Style(style.Width(t.Space(9)), style.Height(t.Space(5))).Style(style.NoShrink(true), style.Radius(999))
	b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.SurfaceHover.Mix(t.Border, 0.6*unit(hover())).Mix(t.Accent, unit(on)) }, ui.Snappy).Get))
	// 滑块位置交给布局逐帧求值：Draw 拿不到信号的追随，属性绑定才会。
	x := ui.AnimateTo(func() float32 { return unit(on) }, ui.Snappy)
	pad := t.Space(0.5)
	b.Children(func() {
		ui.Box().Style(style.Width(t.Space(4)), style.Height(t.Space(4)), style.Radius(999),
			style.Background(style.Palette.Background), style.Position(style.Absolute), style.Top(pad)).
			Style(style.Left(func() float32 { return pad + x.Get()*t.Space(5) }))
	})
}

// outline is a bordered action with an icon.
func outline(label, text, mark string, ink style.Color) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.Padding(t.Space(1.5), t.Space(2.5)), style.Radius(t.Radius), style.NoShrink(true)))
	hot := wireHover(b)
	b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Background.Mix(ink.Alpha(0.1), unit(hot.Get())) }, ui.Snappy).Get))
	b.Style(style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color { return t.Border.Mix(ink, unit(hot.Get())*0.6) }, ui.Snappy).Get)).Style(style.TextColor(ink))
	return b.Children(func() {
		ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
			glyph(mark, 14)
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

// wireHover tracks pointer hover for animated styles.
func wireHover(e ui.Element) *ui.Signal[bool] {
	h := ui.NewSignal(false)
	e.OnHover(h.Set)
	return h
}

// watchBack reads the host's field on the frames right after assembly,
// storing what it finds in sig: a 1.0 view is made once, so a field
// the app wrote around the making still reaches every binding. The loop
// stops the first time a frame finds nothing new: holding one open just to
// look for writes nobody announced would never let the window idle.
func watchBack[T any](sig *ui.Signal[T], read func() T, same func(a, b T) bool) {
	ui.OnFrame(func(ui.Frame) bool {
		v := read()
		if same(sig.Peek(), v) {
			return false
		}
		sig.Set(v)
		return true
	})
}

// ptrValue mirrors host *T in a signal, writing back as the signal moves: the
// component owns the click, the host owns the field.
func ptrValue[T comparable](ptr *T, what string) *ui.Signal[T] {
	if ptr == nil {
		panic("devtools: nil " + what + " state")
	}
	sig := ui.NewSignal(*ptr)
	ui.Watch(sig.Get, func(v, _ T) { *ptr = v })
	watchBack(sig, func() T { return *ptr }, func(a, b T) bool { return a == b })
	return sig
}

// ptrString mirrors host *string in a signal.
func ptrString(ptr *string) *ui.Signal[string] { return ptrValue(ptr, "string") }

// ptrBool mirrors host *bool in a signal.
func ptrBool(ptr *bool) *ui.Signal[bool] { return ptrValue(ptr, "bool") }

// StepState is where a pipeline step stands.
type StepState int

const (
	StepPending StepState = iota
	StepRunning
	StepDone
	StepFailed
)

// stepMark is a step's icon; running spins.
func stepMark(st StepState) {
	switch st {
	case StepRunning:
		// 转圈是常驻相位：只在真有步骤在跑时建一颗，走完就没有人读它。
		spin := ui.Loop(time.Second, ui.Linear)
		glyph("loader-circle", 16).Key(st).Style(style.TextColor(style.Palette.Accent)).
			Style(style.Rotate(func() float32 { return 360 * spin.Get() }))
	case StepDone:
		kit.Arrive(glyph("circle-check", 16).Key(st).Style(style.TextColor(style.Palette.Success)), style.Transform{Scale: 0.4}, 0)
	case StepFailed:
		kit.Arrive(glyph("circle-x", 16).Key(st).Style(style.TextColor(style.Palette.Danger)), style.Transform{Scale: 0.4}, 0)
	default:
		glyph("circle-dashed", 16).Key(st).Style(style.TextColor(style.Palette.TextMuted))
	}
}

// dot joins two meta texts with a drawn dot.
func dot() {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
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
	return i18n.FormatNumber(c.Region().Peek().FormatLocale(c.Locale()), n, i18n.NumberOptions{Integer: true})
}

// countdown is whole seconds left, ticking once a second as it runs out.
func countdown(until time.Time) *ui.Signal[int64] {
	c := ui.Current()
	// 计时器自己维护的状态：Effect 的首轮在装配期就跑，写上走 OwnedWrite 报备。
	sig := ui.NewSignal(left(c.Now(), until)).OwnedWrite()
	if sig.Peek() > 0 {
		// 倒数每秒推进一格：Effect 里续一次 c.After，走到零就停，不留常驻帧循环。
		ui.Effect(func() {
			var cancel func()
			var tick func()
			tick = func() {
				now := c.Now()
				n := left(now, until)
				sig.Set(n)
				if n <= 0 {
					return
				}
				frac := time.Duration((until.Nanosecond() - now.Nanosecond() + 1e9) % 1e9)
				if frac == 0 {
					frac = time.Second
				}
				cancel = c.After(frac+time.Millisecond, tick)
			}
			tick()
			ui.OnCleanup(func() {
				if cancel != nil {
					cancel()
				}
			})
		})
	}
	return sig
}

// left is whole seconds from now to until, never negative.
func left(now, until time.Time) int64 {
	// Unix 秒：Sub 在 292 年之后会饱和。
	secs := until.Unix() - now.Unix()
	if until.Nanosecond() > now.Nanosecond() {
		secs++
	}
	return max(0, secs)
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
