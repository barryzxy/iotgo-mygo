// Package home holds smart home components.
package home

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ---------- signal-bridge utilities (1.0 migration) ----------

// ptr mirrors a host pointer bidirectionally as a reactive signal.
// Reads inside the component use sig.Get(); writes from handlers use sig.Set().
// A 16 ms self-rescheduling timer copies host-side pointer writes back into the signal,
// so that tests and external goroutines that mutate *p are detected within one Frame().
func ptr[T comparable](p *T) *ui.Signal[T] {
	sig := ui.NewSignal(*p)
	// signal→host: propagate component writes back to the pointer immediately.
	ui.Watch(sig.Get, func(v, _ T) { *p = v })
	// host→signal: poll the pointer every 16 ms (one frame at 60 fps).
	c := ui.Current()
	var tick func()
	tick = func() {
		if v := *p; v != sig.Peek() {
			sig.Set(v)
		}
		c.After(16*time.Millisecond, tick)
	}
	c.After(16*time.Millisecond, tick)
	return sig
}

// wireHover tracks hover state as a signal using the 1.0 OnHover callback.
func wireHover(e ui.Element) *ui.Signal[bool] {
	h := ui.NewSignal(false)
	e.OnHover(h.Set)
	return h
}

// hostKey polls a host-derived comparable fingerprint at 16 ms intervals.
// When the value changes the signal fires, waking ui.DynamicOn to rebuild the subtree.
func hostKey[T comparable](read func() T) *ui.Signal[T] {
	k := ui.NewSignal(read())
	c := ui.Current()
	var tick func()
	tick = func() {
		if v := read(); v != k.Peek() {
			k.Set(v)
		}
		c.After(16*time.Millisecond, tick)
	}
	c.After(16*time.Millisecond, tick)
	return k
}

// ---------- basic helpers ----------

// inkOf unwraps a style.ColorValue (a plain color, function, signal or memo) into
// a read function, because Mix and other color math only take concrete colors.
// The Value unions carry type constraints, so they only appear in generic position.
func inkOf[C style.ColorValue](v C) func() style.Color {
	if f, ok := any(v).(func() style.Color); ok {
		return f
	}
	if g, ok := any(v).(interface{ Get() style.Color }); ok {
		return g.Get
	}
	col, _ := any(v).(style.Color)
	return func() style.Color { return col }
}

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

// glyph is a Lucide icon size DIP square.
func glyph(name string, size float32) ui.Element {
	return ui.Icon(icon.Must(name)).Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true))
}

// card is the shared arriving card surface.
func card() ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(
		style.Width(style.Fill),
		style.Radius(t.Radius*1.5),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Background(style.Palette.Background),
		style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: style.Palette.Text.Alpha(0.06)}),
	)
	return kit.Arrive(root, style.Transform{Y: t.Space(2)}, 0)
}

// tile is a tinted icon square; lit animates the fill and text colour.
// // mark and ink accept reactive values, so a caller can swap the icon
// // or tint without a rebuild.
func tile[M ui.StringValue, C style.ColorValue](mark M, ink C, size float32, lit func() bool) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	tint := inkOf(ink)
	readMark := kit.Read(mark)
	box := ui.Box().Style(style.Width(size), style.Height(size)).Style(
		style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius),
	)
	box.Style(style.Background(ui.AnimateColorTo(func() style.Color {
		return t.SurfaceHover.Mix(tint(), 0.14*unit(lit()))
	}, ui.Snappy).Get))
	box.Style(style.TextColor(ui.AnimateColorTo(func() style.Color {
		return t.TextMuted.Mix(tint(), unit(lit()))
	}, ui.Snappy).Get))
	return box.Children(func() {
		ui.Icon(func() *ui.SVG { return icon.Must(readMark()) }).
			Style(style.Width(size*0.5), style.Height(size*0.5), style.NoShrink(true)).
			ContentTransition(ui.ContentTransition{}).Key(ui.Untrack(readMark))
	})
}

// meter is a bar filled to share in ink; grow provides an entrance animation.
// share accepts a binding, so a running countdown keeps the fill moving.
func meter[S ui.FloatValue, C style.ColorValue](share S, ink C) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	bar := ui.Box().Style(
		style.Width(style.Fill), style.Height(t.Space(1.5)),
		style.Radius(999), style.Background(style.Palette.SurfaceHover),
	)
	grow := ui.Keyframes([]ui.Keyframe{
		{At: 0, Value: 0},
		{At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut},
	})
	// kit.ReadNum unwraps a plain number or a binding into one function.
	read := kit.ReadNum(share)
	tint := inkOf(ink)
	w := ui.AnimateTo(func() float32 { return max(0, min(1, float32(read()))) }, ui.Smooth)
	col := ui.AnimateColorTo(tint, ui.Snappy)
	return bar.Draw(func(p *ui.Painter, r ui.Rect) {
		// Paint follows no signal; the entrance and the spring ask their frames.
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * grow.Peek() * w.Peek(), H: r.H}, col.Peek(), 999)
	})
}

// unique panics when items repeat or are blank.
func unique(component string, items []string) {
	seen := map[string]bool{}
	for _, s := range items {
		if strings.TrimSpace(s) == "" || seen[s] {
			panic(fmt.Sprintf("home: %s item %q is blank or repeated", component, s))
		}
		seen[s] = true
	}
}

// number groups a number for the current locale.
func number(n any) string {
	c := ui.Current()
	// Formats are attributes of the window, not of the number: read once.
	return i18n.FormatNumber(c.Region().Peek().FormatLocale(c.Locale()), n, i18n.NumberOptions{Integer: true})
}

// toggle is a labeled switch with a sliding knob, following the reactive on.
func toggle(label string, on func() bool) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(label).Style(
		style.Width(t.Space(9)), style.Height(t.Space(5)),
		style.NoShrink(true), style.Radius(999),
	))
	b.Checked(on)
	hover := wireHover(b)
	b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
		return t.SurfaceHover.Mix(t.Border, 0.6*unit(hover.Get())).Mix(t.Accent, unit(on()))
	}, ui.Snappy).Get))
	knob := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Snappy)
	pad := t.Space(0.5)
	return b.Draw(func(p *ui.Painter, r ui.Rect) {
		d := r.H - 2*pad
		// Paint follows no signal; the knob's spring asks its own frames.
		x := pad + knob.Peek()*(r.W-r.H)
		p.Fill(ui.Rect{X: r.X + x, Y: r.Y + pad, W: d, H: d}, style.Palette.Background, d/2)
	})
}

// round is a round icon button in bg, brightening on hover.
// label and mark accept reactive values, so a play/pause button can re-word itself in place.
func round[L, M ui.StringValue](label L, mark M, size float32, bg, ink style.Color) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	readMark := kit.Read(mark)
	b := kit.Press(ui.ButtonBase().Label(label).Style(
		style.Width(size), style.Height(size),
		style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center),
		style.Radius(999), style.TextColor(ink),
	))
	hover := wireHover(b)
	b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
		return bg.Mix(t.Text, 0.08*unit(hover.Get()))
	}, ui.Snappy).Get))
	return b.Children(func() {
		ui.Icon(func() *ui.SVG { return icon.Must(readMark()) }).
			Style(style.Width(size*0.45), style.Height(size*0.45), style.NoShrink(true)).
			ContentTransition(ui.ContentTransition{}).Key(ui.Untrack(readMark))
	})
}

// arc runs clockwise from a0 to a1 degrees.
func arc(cx, cy, r, a0, a1 float32) *ui.Path {
	var p ui.Path
	n := max(2, int(math.Abs(float64(a1-a0))/4))
	for i := 0; i <= n; i++ {
		a := float64(a0+(a1-a0)*float32(i)/float32(n)) * math.Pi / 180
		x, y := cx+r*float32(math.Sin(a)), cy-r*float32(math.Cos(a))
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
	return arc(cx, cy, r, 0, 360).Close()
}

// ---------- countdown ----------

// countdown returns a signal holding whole seconds until `until`, waking each second.
func countdown(until time.Time) *ui.Signal[int64] {
	c := ui.Current()
	now := c.Now()
	sig := ui.NewSignal(remaining(until, now))
	if sig.Peek() > 0 {
		var tick func()
		tick = func() {
			n := c.Now()
			sig.Set(remaining(until, n))
			if sig.Peek() > 0 {
				c.After(nextSec(until, n), tick)
			}
		}
		c.After(nextSec(until, now), tick)
	}
	return sig
}

// remaining computes whole seconds from now until until, floor at zero.
func remaining(until, now time.Time) int64 {
	secs := until.Unix() - now.Unix()
	if until.Nanosecond() > now.Nanosecond() {
		secs++
	}
	if secs <= 0 {
		return 0
	}
	return secs
}

// nextSec returns the duration to the next whole-second boundary before until.
func nextSec(until, now time.Time) time.Duration {
	frac := time.Duration((until.Nanosecond()-now.Nanosecond()+1e9)%1e9) * time.Nanosecond
	if frac == 0 {
		frac = time.Second
	}
	return frac + time.Millisecond
}
