package marketing

import (
	"fmt"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Countdown is the time left: whole seconds and their four labels.
type Countdown struct {
	Secs  int64
	Parts [4]string
}

// countdown is the time left as a signal that wakes each second. A 1.0 view
// is assembled once, so the tick moves the signal rather than the view.
func countdown(until time.Time) *ui.Signal[Countdown] {
	c := ui.Current()
	locale := c.Region().Peek().FormatLocale(c.Locale())
	// 计时器自己维护的状态：初拍就在装配期跑一次，写上走 OwnedWrite 报备。
	left := ui.NewSignal(countdownAt(until, c.Now(), locale)).OwnedWrite()
	var cancel func()
	var tick func()
	tick = func() {
		now := c.Now()
		left.Set(countdownAt(until, now, locale))
		if now.Before(until) {
			next := time.Second - time.Duration(now.Nanosecond())
			if next <= 0 {
				next = time.Second
			}
			cancel = c.After(next, tick)
		}
	}
	tick()
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	return left
}

// countdownAt is the time left at now, days to seconds, already worded.
func countdownAt(until, now time.Time, locale string) Countdown {
	// Unix seconds: Sub saturates past 292 years.
	secs := until.Unix() - now.Unix()
	if until.Nanosecond() > now.Nanosecond() {
		secs++
	}
	if secs <= 0 {
		return Countdown{Parts: [4]string{i18n.FormatNumber(locale, 0, i18n.NumberOptions{Integer: true}), "00", "00", "00"}}
	}
	return Countdown{
		Secs: secs,
		Parts: [4]string{
			i18n.FormatNumber(locale, secs/86400, i18n.NumberOptions{Integer: true}),
			fmt.Sprintf("%02d", secs/3600%24),
			fmt.Sprintf("%02d", secs/60%60),
			fmt.Sprintf("%02d", secs%60),
		},
	}
}

// track is a switch drawing with a sliding knob. Both states are read
// inside the bindings, so the knob slides as the signal moves.
func track(on, hover func() bool) {
	t := theme()
	b := ui.Box().Style(style.Width(t.Space(9)), style.Height(t.Space(5))).Style(style.NoShrink(true), style.Radius(999))
	b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.SurfaceHover.Mix(t.Border, 0.6*unit(hover())).Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
	x := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Snappy)
	// A painted knob does not follow the spring by itself: read it on every
	// frame it moves and ask the box for that frame, then draw the peeked value.
	ui.Effect(func() {
		x.Get()
		b.Repaint()
	})
	pad := t.Space(0.5)
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		d := r.H - 2*pad
		p.Fill(ui.Rect{X: r.X + pad + x.Peek()*(r.W-r.H), Y: r.Y + pad, W: d, H: d}, style.Palette.Background, d/2)
	})
}

// Post is a blog post; zero Minutes hides read time.
type Post struct {
	Title, Excerpt, Tag, Author string
	Photo, Cover                *ui.Bitmap
	Date                        time.Time
	Minutes                     int
}

// PostWords word a post; Date is a layout, Read minutes.
type PostWords struct{ Date, Read string }

func (w *PostWords) fill() {
	def(&w.Date, "Jan 2, 2006")
	def(&w.Read, "%d min read")
}

func validPost(component string, p Post) {
	if strings.TrimSpace(p.Title) == "" || strings.TrimSpace(p.Author) == "" || p.Date.IsZero() || p.Minutes < 0 || p.Minutes > 600 {
		panic(fmt.Sprintf("marketing: %s post %q needs an author, a date and 0 to 600 minutes", component, p.Title))
	}
}

// meta is read time then the date, which truncates.
func meta(p Post, w PostWords) {
	t := theme()
	row := ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(t.Space(1.5)), style.Align(style.Center))
	// The width settles after the first paint; the bound follows it.
	seen := ui.NewSignal(row.LayoutBounds().W)
	kit.Settle(row, []float32{seen.Peek()}, func() []float32 {
		seen.Set(row.LayoutBounds().W)
		return []float32{seen.Peek()}
	})
	// Read time gets at most half the line.
	room := func() float32 {
		if w := seen.Get(); w > 0 {
			return max(t.Space(6), w/2)
		}
		return t.Space(20)
	}
	row.Children(func() {
		if p.Minutes > 0 {
			kit.Muted(fmt.Sprintf(w.Read, p.Minutes)).Style(style.FontSize(t.Rem(0.72)), style.NoShrink(true), style.MaxWidth(room), style.SingleLine(true))
			dot()
		}
		kit.Muted(p.Date.Format(w.Date)).Style(style.FontSize(t.Rem(0.72)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
	})
}
