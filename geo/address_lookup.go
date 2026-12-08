package geo

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Address is a street line and its city.
type Address struct{ Line, City string }

// AddressLookupOptions word the lookup; Join formats line and city.
type AddressLookupOptions struct{ Placeholder, Empty, Join string }

// AddressLookup suggests addresses as you type; picking cues Select. query and
// chosen are signals, because the field edits the first and the list below
// follows both.
func AddressLookup(query *ui.Signal[string], addresses []Address, chosen *ui.Signal[string], o AddressLookupOptions) ui.Element {
	c := ui.Current()
	def(&o.Placeholder, "Start typing an address")
	def(&o.Empty, "No matching addresses")
	def(&o.Join, "%s, %s")
	full := make([]string, len(addresses))
	for i, a := range addresses {
		if strings.TrimSpace(a.Line) == "" || strings.TrimSpace(a.City) == "" {
			panic(fmt.Sprintf("geo: AddressLookup address %q needs a line and a city", a.Line))
		}
		full[i] = fmt.Sprintf(o.Join, a.Line, a.City)
	}
	unique("AddressLookup", full)
	if query == nil || chosen == nil || (chosen.Peek() != "" && !slices.Contains(full, chosen.Peek())) {
		panic(fmt.Sprintf("geo: AddressLookup %q needs a query and a listed chosen address", o.Placeholder))
	}
	t := ui.Untrack(c.Theme)
	root := card().Style(s.Gap(t.Space(2)), s.Padding(t.Space(3))).Role(ui.RoleGroup)
	return root.Children(func() {
		frame := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background)).Key("field")
		frame.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(frame.FocusWithin())) }, ui.Snappy).Get))
		frame.Children(func() {
			glyph("house", 16).Style(s.TextColor(s.Palette.TextMuted))
			// Typed methods before Style: Style hands back a plain Element.
			in := ui.TextInputBase(query).Placeholder(o.Placeholder).Label(o.Placeholder)
			in.OnChange(func() {
				// Editing away from the pick clears it.
				if ch := chosen.Get(); ch != "" && ch != query.Get() {
					chosen.Set("")
				}
				root.SetChanged()
				kit.Log("AddressLookup", "query", "runes", utf8.RuneCountInString(query.Get()))
			})
			in.Style(s.FontSize(t.Rem(0.86)), s.Grow(1), s.MinWidth(0))
		})
		below := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Key("below")
		below.Children(func() {
			ui.DynamicOn(func() listState { return listState{q: query.Get(), ch: chosen.Get()} }, func(k listState) {
				if k.ch != "" {
					kit.Arrive(ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.Success.Alpha(0.1))),
						s.Transform{Y: -t.Space(1)}, 0).Children(func() {
						glyph("circle-check", 16).Style(s.TextColor(s.Palette.Success))
						ui.Text(k.ch).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
					})
					return
				}
				q := strings.TrimSpace(k.q)
				if q == "" {
					return
				}
				n := 0
				for i, a := range addresses {
					lo, hi := kit.IndexFold(a.Line, q)
					if lo < 0 {
						if l, _ := kit.IndexFold(a.City, q); l < 0 {
							continue
						}
					}
					if n == 5 {
						break
					}
					b := kit.Press(ui.ButtonBase().Label(full[i]).Style(s.Width(s.Fill), s.Padding(t.Space(2)), s.Radius(t.Radius))).Key(strconv.Quote(full[i]))
					bHot := hover(b)
					b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(bHot.Get())) }, ui.Snappy).Get))
					kit.Stagger(below, b, n).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
							glyph("map-pin", 16).Style(s.TextColor(s.Palette.Accent))
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
								ui.Spans(kit.Marked(t, a.Line, lo, hi)).Style(s.FontSize(t.Rem(0.84)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
								kit.Muted(a.City).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
							})
						})
					})
					n++
					b.OnClick(func() {
						chosen.Set(full[i])
						query.Set(full[i])
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("AddressLookup", "chose", "index", i)
					})
				}
				if n == 0 {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(3), t.Space(2))).Children(func() {
						glyph("search-x", 16).Style(s.TextColor(s.Palette.TextMuted))
						kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0), s.Wrap(true))
					})
				}
			})
		})
	})
}
