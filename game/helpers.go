// Package game holds game interface components.
package game

import (
	"fmt"
	"math"
	"math/rand/v2"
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

// unique panics when items repeat or are blank.
func unique(component string, items []string) {
	seen := map[string]bool{}
	for _, s := range items {
		if strings.TrimSpace(s) == "" || seen[s] {
			panic(fmt.Sprintf("game: %s item %q is blank or repeated", component, s))
		}
		seen[s] = true
	}
}

// number groups an integer for the current locale.
func number(n any) string {
	c := ui.Current()
	return i18n.FormatNumber(c.Region().FormatLocale(c.Locale()), n, i18n.NumberOptions{Integer: true})
}

// pick is the default random choice in [0, n).
func pick(n int) int { return rand.IntN(n) }

// ellipse is a closed ellipse path.
func ellipse(cx, cy, rx, ry float32) *ui.Path {
	const k = 0.5522847498
	var p ui.Path
	p.MoveTo(cx, cy-ry)
	p.CubeTo(cx+rx*k, cy-ry, cx+rx, cy-ry*k, cx+rx, cy)
	p.CubeTo(cx+rx, cy+ry*k, cx+rx*k, cy+ry, cx, cy+ry)
	p.CubeTo(cx-rx*k, cy+ry, cx-rx, cy+ry*k, cx-rx, cy)
	p.CubeTo(cx-rx, cy-ry*k, cx-rx*k, cy-ry, cx, cy-ry)
	return p.Close()
}

// ring is a circle path starting at the top, clockwise.
func ring(cx, cy, r float32) *ui.Path { return ellipse(cx, cy, r, r) }

// heart is a filled heart path inside r.
func heart(r ui.Rect) *ui.Path {
	var p ui.Path
	x, y, w, h := r.X, r.Y, r.W, r.H
	p.MoveTo(x+w/2, y+h*0.92)
	p.CubeTo(x+w*0.1, y+h*0.62, x-w*0.02, y+h*0.3, x+w*0.2, y+h*0.12)
	p.CubeTo(x+w*0.36, y, x+w*0.48, y+h*0.08, x+w/2, y+h*0.22)
	p.CubeTo(x+w*0.52, y+h*0.08, x+w*0.64, y, x+w*0.8, y+h*0.12)
	p.CubeTo(x+w*1.02, y+h*0.3, x+w*0.9, y+h*0.62, x+w/2, y+h*0.92)
	return p.Close()
}

// wedge is a pie slice, radians clockwise from the top.
func wedge(cx, cy, r float32, a, b float64) *ui.Path {
	var p ui.Path
	p.MoveTo(cx, cy)
	steps := max(2, int(math.Ceil((b-a)/(math.Pi/24))))
	for i := 0; i <= steps; i++ {
		th := a + (b-a)*float64(i)/float64(steps)
		p.LineTo(cx+r*float32(math.Sin(th)), cy-r*float32(math.Cos(th)))
	}
	return p.Close()
}

// Rarity grades an item.
type Rarity int

const (
	Common Rarity = iota
	Uncommon
	Rare
	Epic
	Legendary
)

func rarityInk(t *ui.Theme, r Rarity) style.Color {
	return [...]style.Color{t.TextMuted, t.Success, t.Accent, t.Accent.Mix(t.Danger, 0.5), t.Warning}[r]
}

func validRarity(component, label string, r Rarity) {
	if r < Common || r > Legendary {
		panic(fmt.Sprintf("game: %s %q rarity %d is not Common to Legendary", component, label, r))
	}
}

// Suit is a playing card suit.
type Suit int

const (
	SuitSpades Suit = iota
	SuitHearts
	SuitDiamonds
	SuitClubs
)

// Card is one playing card; Rank is printed, as "Q".
type Card struct {
	Rank string
	Suit Suit
}

func validCard(component string, k Card) {
	if strings.TrimSpace(k.Rank) == "" || k.Suit < SuitSpades || k.Suit > SuitClubs {
		panic(fmt.Sprintf("game: %s card %q needs a rank and a suit", component, k.Rank))
	}
}

func suitMark(s Suit) string { return [...]string{"spade", "heart", "diamond", "club"}[s] }

func suitInk(t *ui.Theme, s Suit) style.Color {
	if s == SuitHearts || s == SuitDiamonds {
		return t.Danger
	}
	return t.Text
}

// face is a corner index above a large pip.
func face(k Card, w float32) {
	c := ui.Current()
	t := c.Theme()
	ink := suitInk(t, k.Suit)
	// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(w*0.06), style.Align(style.Start), style.TextColor(ink)).Children(func() {
		ui.Column().Style(style.Align(style.Center), style.Gap(0), style.NoShrink(true)).Children(func() {
			ui.Text(k.Rank).Style(style.FontSize(w*0.2), style.FontWeight(style.Bold), style.NoShrink(true))
			glyph(suitMark(k.Suit), w*0.14)
		})
		ui.Box().Style(style.Grow(1), style.Width(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() { glyph(suitMark(k.Suit), w*0.38) })
	})
}

// back is a card's patterned back.
func back() {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(t.Space(1))).Children(func() {
		b := ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Radius(t.Radius*0.6), style.Background(style.Palette.Accent), style.Align(style.Center), style.Justify(style.Center))
		b.Draw(kit.Inside(t.Radius*0.6, func(p *ui.Painter, r ui.Rect) {
			step := t.Space(2)
			for y := r.Y + step/2; y < r.Y+r.H; y += step {
				for x := r.X + step/2; x < r.X+r.W; x += step {
					p.FillPath(ring(x, y, step*0.18), style.Palette.AccentText.Alpha(0.35))
				}
			}
		}))
		b.Children(func() { glyph("sparkles", 20).Style(style.TextColor(style.Palette.AccentText)) })
	})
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

// clock formats seconds as m:ss, or h:mm:ss past an hour.
func clock(secs int64) string {
	if secs >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", secs/3600, secs/60%60, secs%60)
	}
	return fmt.Sprintf("%d:%02d", secs/60, secs%60)
}

// star is a filled five-point star inside r.
func star(r ui.Rect) *ui.Path {
	var p ui.Path
	cx, cy := r.X+r.W/2, r.Y+r.H*0.54
	outer, inner := min(r.W, r.H)/2, min(r.W, r.H)/5
	for i := range 10 {
		rad := outer
		if i%2 == 1 {
			rad = inner
		}
		th := float64(i) * math.Pi / 5
		x, y := cx+rad*float32(math.Sin(th)), cy-rad*float32(math.Cos(th))
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	return p.Close()
}

// stars draws n of three stars, filled ones in ink.
func stars(n int, size float32, ink style.Color) {
	ui.Row().Style(style.Gap(size * 0.15)).Children(func() {
		for i := range 3 {
			b := ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true))
			on := i < n
			b.Draw(func(p *ui.Painter, r ui.Rect) {
				if on {
					p.FillPath(star(r), ink)
				} else {
					p.FillPath(star(r), style.Palette.TextMuted.Alpha(0.25))
				}
			})
		}
	})
}
