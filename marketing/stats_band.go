package marketing

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Stat is one big number; Decimals sets its places.
type Stat struct {
	Value                 float64
	Decimals              int
	Prefix, Suffix, Label string
}

// StatsBandOptions word the band.
type StatsBandOptions struct{ Title string }

// StatsBand shows big numbers that count up on arrival.
func StatsBand(stats []Stat, o StatsBandOptions) ui.Element {
	c := ui.Current()
	if len(stats) == 0 || len(stats) > 6 {
		panic(fmt.Sprintf("marketing: StatsBand %q needs 1 to 6 stats", o.Title))
	}
	labels := make([]string, len(stats))
	for i, s := range stats {
		if !(math.Abs(s.Value) <= 1e15) || s.Decimals < 0 || s.Decimals > 3 {
			panic(fmt.Sprintf("marketing: StatsBand stat %q needs a value within 1e15 and 0 to 3 places", s.Label))
		}
		labels[i] = s.Label
	}
	unique("StatsBand", labels)
	t := c.Theme()
	locale := c.Region().Peek().FormatLocale(c.Locale())
	root := card().Style(style.Gap(t.Space(4)), style.Padding(t.Space(6), t.Space(4)), style.Background(t.Background.Mix(t.Accent, 0.05))).Role(ui.RoleGroup)
	root.Children(func() {
		if o.Title != "" {
			ui.Text(o.Title).Style(style.FontSize(t.Rem(1.1)), style.FontWeight(style.Bold), style.Width(style.Fill), style.TextAlign(style.Center))
		}
		band := ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(t.Space(4)), style.Justify(style.Center))
		band.Children(func() {
			for i, s := range stats {
				cell := ui.Column().Style(style.Grow(1), style.Basis(t.Space(28)), style.MinWidth(0), style.Gap(t.Space(1)), style.Align(style.Center)).Key(strconv.Quote(s.Label))
				delay := time.Duration(i) * 120 * time.Millisecond
				frames := []ui.Keyframe{{Value: 0}, {At: delay + 1200*time.Millisecond, Value: 1, Ease: ui.EaseOut}}
				if delay > 0 {
					frames = []ui.Keyframe{{Value: 0}, {At: delay, Value: 0}, {At: delay + 1200*time.Millisecond, Value: 1, Ease: ui.EaseOut}}
				}
				// One count-up per stat, made once: the number reads it at
				// paint time, so the digits follow the frames.
				count := ui.Keyframes(frames)
				shown := func() float64 {
					if k := count.Get(); k < 1 {
						return s.Value * float64(k)
					}
					return s.Value
				}
				kit.Stagger(band, cell, i).Children(func() {
					kit.Numeric(func() string { return s.Prefix + decimalIn(locale, shown(), s.Decimals) + s.Suffix }).Style(style.FontSize(t.Rem(1.9)), style.FontWeight(style.Bold), style.TextColor(style.Palette.Accent), style.Width(style.Fill), style.MinWidth(0), style.TextAlign(style.Center), style.SingleLine(true))
					kit.Muted(s.Label).Style(style.FontSize(t.Rem(0.8)), style.Width(style.Fill), style.TextAlign(style.Center), style.Wrap(true))
				})
			}
		})
	})
	return root
}
