package geo

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CoordinatesOptions word the fields; Sides are N, S, E, W.
type CoordinatesOptions struct {
	Lat, Lng, Invalid, Copy, Copied string
	Sides                           [4]string
}

// dms words v as degrees, minutes and seconds.
func dms(v float64, pos, neg string) string {
	side := pos
	if v < 0 {
		side = neg
	}
	secs := int(math.Round(math.Abs(v) * 3600))
	return fmt.Sprintf("%d°%02d′%02d″%s", secs/3600, secs/60%60, secs%60, side)
}

// Coordinates edits a point as numbers; Copy cues Pop. at is a signal, since both
// directions matter: typing writes it, and a point set elsewhere has to be noticed
// without the view asking for a frame to look.
func Coordinates(at *ui.Signal[Point], o CoordinatesOptions) (root, copy ui.Element) {
	c := ui.Current()
	def(&o.Lat, "Latitude")
	def(&o.Lng, "Longitude")
	def(&o.Invalid, "Enter a number from %s to %s")
	def(&o.Copy, "Copy")
	def(&o.Copied, "Copied")
	for i, d := range [4]string{"N", "S", "E", "W"} {
		def(&o.Sides[i], d)
	}
	if at == nil {
		panic("geo: Coordinates needs a point")
	}
	start := at.Peek()
	valid("Coordinates", o.Lat, start)
	t := ui.Untrack(c.Theme)
	text := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	root = card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	texts := [2]*ui.Signal[string]{ui.NewSignal(text(start.Lat)), ui.NewSignal(text(start.Lng))}
	bad := [2]*ui.Signal[bool]{ui.NewSignal(false), ui.NewSignal(false)}
	// last is the point our own typing produced: a Watch that also rewrote the field
	// after every keystroke would fight the caret, so the edit that came from the
	// text is skipped and only a point set elsewhere rewrites both fields.
	last := start
	ui.Watch(at.Get, func(p, _ Point) {
		if p == last {
			return
		}
		last = p
		texts[0].Set(text(p.Lat))
		texts[1].Set(text(p.Lng))
		bad[0].Set(false)
		bad[1].Set(false)
	})
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(3))).Children(func() {
			for i, label := range [2]string{o.Lat, o.Lng} {
				limit := [2]float64{85, 180}[i]
				ui.Column().Style(s.Grow(1), s.Basis(t.Space(40)), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
					kit.Muted(label).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
					frame := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background))
					frame.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color {
						return t.Border.Mix(t.Accent, unit(frame.FocusWithin())).Mix(t.Danger, unit(bad[i].Get()))
					}, ui.Snappy).Get))
					frame.Children(func() {
						in := ui.TextInputBase(texts[i]).Label(label)
						in.OnChange(func() {
							v, err := strconv.ParseFloat(strings.TrimSpace(texts[i].Get()), 64)
							ok := err == nil && v >= -limit && v <= limit
							bad[i].Set(!ok)
							if ok {
								p := at.Get()
								if i == 0 {
									p.Lat = v
								} else {
									p.Lng = v
								}
								last = p
								at.Set(p)
							}
							root.SetChanged()
							kit.Log("Coordinates", "edited", "field", i, "runes", utf8.RuneCountInString(texts[i].Get()), "valid", ok)
						})
						in.Style(s.Font("monospace"), s.FontSize(t.Rem(0.84)), s.Grow(1), s.MinWidth(0))
					})
					ui.Show(bad[i], func() {
						ui.Textf(o.Invalid, text(-limit), text(limit)).Style(s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.Danger), s.Width(s.Fill)).Key("bad")
					})
				}).Key(i)
			}
		}).Key("fields")
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			glyph("map-pin", 14).Style(s.TextColor(s.Palette.Accent))
			ui.Text(func() string { return dms(at.Get().Lat, o.Sides[0], o.Sides[1]) }).Style(s.Font("monospace"), s.FontSize(t.Rem(0.76)), s.NoShrink(true), s.SingleLine(true))
			ui.Text(func() string { return dms(at.Get().Lng, o.Sides[2], o.Sides[3]) }).Style(s.Font("monospace"), s.FontSize(t.Rem(0.76)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			held := ui.NewSignal("")
			copied := ui.NewSignal(false)
			copy = kit.Press(ui.ButtonBase().Label(o.Copy).Style(s.Direction(s.Horizontal), s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(2.5)), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.
				Border)))
			copyHot := hover(copy)
			copy.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(copyHot.Get())) }, ui.Snappy).Get))
			copy.OnClick(func() {
				p := at.Get()
				value := text(p.Lat) + "," + text(p.Lng)
				c.WriteClipboard(value)
				held.Set(value)
				copied.Set(true)
				sound.Play(sound.Pop)
				kit.Log("Coordinates", "copied")
				// OnChange is the slot a host listens on; OnClick holds the copy
				// itself, and a second OnClick would replace it rather than add to it.
				copy.SetChanged()
				// The word goes back on a timer rather than on a frame the view polls,
				// and it is cancelled if the point moves first.
				c.After(2*time.Second, func() {
					if copied.Get() && held.Get() == value {
						copied.Set(false)
					}
				})
			})
			// A point set elsewhere is no longer the one that was copied.
			ui.Watch(at.Get, func(p, _ Point) {
				if p != last {
					return
				}
				copied.Set(false)
			})
			copy.Children(func() {
				ui.Show(func() bool { return copied.Get() }, func() {
					glyph("check", 12).ContentTransition(ui.ContentTransition{})
					ui.Text(o.Copied).Style(s.FontSize(t.Rem(0.74)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(24)), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
				}, func() {
					glyph("copy", 12).ContentTransition(ui.ContentTransition{})
					ui.Text(o.Copy).Style(s.FontSize(t.Rem(0.74)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(24)), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
				})
			})
		}).Key("foot")
	})
	return root, copy
}
