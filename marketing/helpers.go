// Package marketing holds landing page components.
package marketing

import (
	"fmt"
	"math"
	"net/mail"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/display"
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

// theme is the window's theme, read once on purpose: a 1.0 view is made
// once, so this is the theme it was made with until the host draws it
// again. It is what the pages want for radii, spaces and type sizes, and
// Untrack keeps the read out of frames it does not belong to.
func theme() *ui.Theme {
	c := ui.Current()
	return ui.Untrack(c.Theme)
}

// watchBack follows read each frame and stores what it finds in sig, so a
// host that writes its own field still reaches every binding: a 1.0 view is
// assembled once, and only a signal moves what it drew.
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
// component owns the click, the host owns the field. It also follows the
// host's own writes, so a field the app sets from outside reaches what binds
// to it.
func ptrValue[T comparable](ptr *T, what string) *ui.Signal[T] {
	if ptr == nil {
		panic("marketing: nil " + what + " state")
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

// ptrInt mirrors host *int in a signal.
func ptrInt(ptr *int) *ui.Signal[int] { return ptrValue(ptr, "int") }

// glyph is a Lucide icon size DIP square.
func glyph(name string, size float32) ui.Element {
	return ui.Icon(icon.Must(name)).Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true))
}

// card is the shared arriving card surface.
func card() ui.Element {
	return kit.Arrive(surface(), style.Transform{Y: theme().Space(2)}, 0)
}

// surface is a card that leaves arrival to its caller.
func surface() ui.Element {
	t := theme()
	return ui.Column().Style(style.Width(style.Fill), style.Radius(t.Radius*1.5), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Background(style.Palette.Background), style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: style.Palette.Text.Alpha(0.06)}))
}

// tile is a tinted icon square.
func tile(mark string, ink style.Color, size float32) ui.Element {
	t := theme()
	box := ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(ink.Alpha(0.12)), style.TextColor(ink))
	return box.Children(func() { glyph(mark, size*0.5) })
}

// unique panics when items repeat or are blank.
func unique(component string, items []string) {
	seen := map[string]bool{}
	for _, s := range items {
		if strings.TrimSpace(s) == "" || seen[s] {
			panic(fmt.Sprintf("marketing: %s item %q is blank or repeated", component, s))
		}
		seen[s] = true
	}
}

// number groups an integer for the current locale.
func number(n any) string {
	c := ui.Current()
	return i18n.FormatNumber(c.Region().Peek().FormatLocale(c.Locale()), n, i18n.NumberOptions{Integer: true})
}

// avatar is a photo or initials circle units wide.
func avatar(name string, photo *ui.Bitmap, units float32) ui.Element {
	t := theme()
	return display.Avatar(name, photo).Style(style.Width(t.Space(units)), style.Height(t.Space(units))).Style(style.FontSize(t.Rem(units*0.08)), style.NoShrink(true), style.AlignSelf(style.Center))
}

// action is a pill button; room caps its label.
func action[V style.LengthValue](label, mark string, solid bool, room V) ui.Element {
	t := theme()
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.NoShrink(true), style.Padding(t.Space(2.25), t.Space(4)), style.Radius(999)))
	bHot := kit.Hover(b)
	// The hover is read inside each binding: a value taken once here would
	// paint the frame the view was made on and never move again.
	hot := func() float32 { return unit(bHot.Get()) }
	if solid {
		b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Accent.Mix(t.Text, 0.12*hot()) }, ui.Snappy).Get)).Style(style.TextColor(style.Palette.AccentText))
	} else {
		b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Background.Mix(t.SurfaceHover, hot()) }, ui.Snappy).Get)).Style(style.BorderWidth(1), style.BorderColor(style.Palette.Border))
	}
	shift := ui.AnimateTo(hot, ui.Snappy)
	return b.Children(func() {
		ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
			ui.Text(label).Style(style.FontSize(t.Rem(0.84)), style.FontWeight(style.Bold), style.NoShrink(true), style.MaxWidth(room), style.SingleLine(true))
			if mark != "" {
				// LivePose reads the animated value at paint time, so the
				// nudge follows the spring without rebuilding the style.
				glyph(mark, 16).Style(ui.LivePose(func() style.Transform { return style.Transform{X: t.Space(0.75) * shift.Get()} }))
			}
		})
	})
}

func validEmail(s string) bool {
	_, err := mail.ParseAddress(s)
	return err == nil
}

// emailField is a bordered email input; it returns the input.
func emailField(label string, email *ui.Signal[string]) *ui.TextInputElement {
	return fieldIn(ui.Row().Style(style.Grow(1), style.Basis(theme().Space(40)), style.MinWidth(0)), label, "mail", email)
}

// fieldIn fills frame with a mark and an input. The value is a signal: the
// field edits it in place, and the component's bindings follow it. It
// returns the input itself, so the caller can wire its submit.
func fieldIn(frame ui.Element, label, mark string, value *ui.Signal[string]) *ui.TextInputElement {
	t := theme()
	frame.Style(style.Gap(t.Space(2))).Style(style.Align(style.Center)).Style(style.Padding(t.Space(2), t.Space(3))).Style(style.Radius(999)).Style(style.Background(style.Palette.Background))
	frame.Style(style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color { return t.Border.Mix(t.Accent, unit(frame.FocusWithin())) }, ui.Snappy).Get))
	var in *ui.TextInputElement
	frame.Children(func() {
		glyph(mark, 16).Style(style.TextColor(style.Palette.TextMuted))
		in = ui.TextInputBase(value).Placeholder(label)
		in.Label(label)
		in.Style(style.FontSize(t.Rem(0.86)), style.Grow(1), style.MinWidth(0))
	})
	return in
}

// heading is a centered section title and line.
func heading(title, text string) {
	t := theme()
	if title == "" && text == "" {
		return
	}
	ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
		if title != "" {
			kit.Arrive(ui.Text(title).Style(style.FontSize(t.Rem(1.3)), style.FontWeight(style.Bold), style.Width(style.Fill), style.TextAlign(style.Center)), style.Transform{Y: t.Space(2)}, 0)
		}
		if text != "" {
			kit.Muted(text).Style(style.FontSize(t.Rem(0.86)), style.Width(style.Fill), style.MaxWidth(t.Space(110)), style.TextAlign(style.Center), style.Wrap(true))
		}
	})
}

// decimal formats v with digits places for the current locale.
func decimal(v float64, digits int) string {
	c := ui.Current()
	return decimalIn(c.Region().Peek().FormatLocale(c.Locale()), v, digits)
}

// decimalIn words v for a locale taken at assembly, so paint-time bindings
// can format without asking ui.Current() for it.
func decimalIn(locale string, v float64, digits int) string {
	if digits == 0 {
		return i18n.FormatNumber(locale, v, i18n.NumberOptions{Integer: true})
	}
	return i18n.FormatNumber(locale, v, i18n.NumberOptions{MinFractionDigits: digits, MaxFractionDigits: digits})
}

// price shows whole amounts bare and others with cents.
func price(v float64) string {
	if v == math.Trunc(v) {
		return decimal(v, 0)
	}
	return decimal(v, 2)
}

// Plan is a pricing plan; Yearly is billed yearly.
type Plan struct {
	Name, Text      string
	Monthly, Yearly float64
	Features        []string
	Highlight       bool
	Badge           string
}

// PlanWords word a plan card; Choose takes the name.
type PlanWords struct{ Currency, Per, Free, Choose, Start, Current string }

func (w *PlanWords) fill() {
	def(&w.Currency, "$")
	def(&w.Per, "/ month")
	def(&w.Free, "Free")
	def(&w.Choose, "Choose %s")
	def(&w.Start, "Get started")
	def(&w.Current, "Current plan")
}

func validPlan(component string, p Plan) {
	if strings.TrimSpace(p.Name) == "" || !(p.Monthly >= 0 && p.Monthly <= 1e9) || !(p.Yearly >= 0 && p.Yearly <= 1e9) {
		panic(fmt.Sprintf("marketing: %s plan %q needs a name and prices of 0 to 1e9", component, p.Name))
	}
	unique(component, p.Features)
}

// planCard draws one plan; current disables its button.
func planCard(p Plan, yearly bool, current func() bool, w PlanWords) (root, button ui.Element) {
	t := theme()
	root = card().Style(style.Gap(t.Space(3)), style.Padding(t.Space(5)))
	if p.Highlight {
		root.Style(style.BorderWidth(t.Space(0.5)), style.BorderColor(style.Palette.Accent)).Style(style.Background(t.Background.Mix(t.Accent, 0.04)))
	}
	root.Children(func() {
		if p.Badge != "" {
			ui.Row().Children(func() {
				kit.Arrive(kit.Chip(p.Badge, style.Palette.Accent), style.Transform{Scale: 0.8}, 200*time.Millisecond)
			})
		}
		ui.Text(p.Name).Style(style.FontSize(t.Rem(1)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
		if p.Text != "" {
			kit.Muted(p.Text).Style(style.FontSize(t.Rem(0.8)), style.Width(style.Fill), style.Wrap(true))
		}
		amount := p.Monthly
		if yearly {
			amount = p.Yearly
		}
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1)), style.Align(style.End)).Children(func() {
			if amount == 0 {
				ui.Text(w.Free).Style(style.FontSize(t.Rem(1.8)), style.FontWeight(style.Bold), style.NoShrink(true))
				return
			}
			kit.Numeric(w.Currency+price(amount)).Style(style.FontSize(t.Rem(1.8)), style.FontWeight(style.Bold), style.MinWidth(0), style.SingleLine(true)).
				ContentTransition(ui.ContentTransition{Numeric: true})
			kit.Muted(w.Per).Style(style.FontSize(t.Rem(0.78)), style.NoShrink(true), style.Padding(0, 0, t.Space(1), 0))
		})
		// The label and the child text follow current, so a table that moves
		// the choice updates the card without a rebuild.
		label := func() string {
			if current() {
				return w.Current
			}
			return fmt.Sprintf(w.Choose, p.Name)
		}
		shown := func() string {
			if current() {
				return w.Current
			}
			return w.Start
		}
		button = kit.Press(ui.ButtonBase().Label(label).Style(style.Width(style.Fill), style.Padding(t.Space(2.25), t.Space(3)), style.Radius(999)).Disabled(current)).Key("choose")
		bHot := kit.Hover(button)
		if p.Highlight {
			button.Style(style.Background(ui.AnimateColorTo(func() style.Color {
				return t.Accent.Mix(t.Text, 0.12*unit(bHot.Get()))
			}, ui.Snappy).Get)).Style(style.TextColor(style.Palette.AccentText))
		} else {
			button.Style(style.Background(ui.AnimateColorTo(func() style.Color {
				return t.Background.Mix(t.SurfaceHover, unit(bHot.Get()))
			}, ui.Snappy).Get)).Style(style.BorderWidth(1), style.BorderColor(style.Palette.Border))
		}
		button.Children(func() {
			ui.Text(shown).Style(style.FontSize(t.Rem(0.84)), style.FontWeight(style.Bold), style.MinWidth(0), style.SingleLine(true))
		})
		list := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1.75)), style.Padding(t.Space(1), 0, 0, 0))
		list.Children(func() {
			for i, f := range p.Features {
				r := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center))
				kit.Stagger(list, r, i).Children(func() {
					glyph("check", 14).Style(style.TextColor(style.Palette.Success))
					ui.Text(f).Style(style.FontSize(t.Rem(0.8)), style.Grow(1), style.MinWidth(0))
				})
			}
		})
	})
	return root, button
}

// arrow is a round outlined icon button.
func arrow(label, mark string) ui.Element {
	t := theme()
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.Width(t.Space(9)), style.Height(t.Space(9))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.BorderWidth(1), style.BorderColor(style.Palette.Border)))
	bHot := kit.
		Hover(b)

	b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())) }, ui.Snappy).Get))
	return b.Children(func() { glyph(mark, 16) })
}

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

// counted picks one or many by n.
func counted(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf(one, n)
	}
	return fmt.Sprintf(many, n)
}

// dot joins two meta texts with a drawn dot.
func dot() {
	t := theme()
	ui.Box().Style(style.Width(t.Space(0.75)), style.Height(t.Space(0.75))).Style(style.NoShrink(true), style.Radius(999), style.Background(style.Palette.TextMuted.Alpha(0.6)))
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
