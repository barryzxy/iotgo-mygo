package geo

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LocationSearchOptions word the search; From adds distances.
type LocationSearchOptions struct {
	Placeholder, Empty string
	From               *Point
	Imperial           bool
	Units              Units
}

// LocationSearch filters places by name or address; cue Select. query and picked
// are signals: the field edits the first, the rows mark the second.
func LocationSearch(query *ui.Signal[string], places []Place, picked *ui.Signal[string], o LocationSearchOptions) ui.Element {
	c := ui.Current()
	def(&o.Placeholder, "Search places")
	def(&o.Empty, "No places found")
	o.Units.fill()
	names := make([]string, len(places))
	for i, p := range places {
		checkPlace("LocationSearch", p)
		names[i] = p.Name
	}
	unique("LocationSearch", names)
	if query == nil || picked == nil {
		panic("geo: LocationSearch needs a query and a picked place")
	}
	if o.From != nil {
		valid("LocationSearch", o.Placeholder, *o.From)
	}
	t := ui.Untrack(c.Theme)
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(3))).Role(ui.RoleGroup)
	return root.Children(func() {
		frame := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Radius(999), s.Background(s.Palette.Background)).Key("field")
		frame.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(frame.FocusWithin())) }, ui.Snappy).Get))
		frame.Children(func() {
			glyph("search", 16).Style(s.TextColor(s.Palette.TextMuted))
			in := ui.TextInputBase(query).Placeholder(o.Placeholder).Label(o.Placeholder)
			in.OnChange(func() {
				root.SetChanged()
				kit.Log("LocationSearch", "query", "runes", utf8.RuneCountInString(query.Get()))
			})
			in.Style(s.FontSize(t.Rem(0.86)), s.Grow(1), s.MinWidth(0))
		})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Role(ui.RoleList).Key("list")
		list.Children(func() {
			// The rows are a function of the query and the pick, which the body would
			// otherwise read once at mount; DynamicOn remakes them when either moves.
			ui.DynamicOn(func() listState { return listState{q: query.Get(), ch: picked.Get()} }, func(k listState) {
				q := strings.TrimSpace(k.q)
				var hits []Place
				for _, p := range places {
					if lo, _ := kit.IndexFold(p.Name, q); lo >= 0 {
						hits = append(hits, p)
					} else if lo, _ := kit.IndexFold(p.Address, q); lo >= 0 {
						hits = append(hits, p)
					}
				}
				if len(hits) == 0 {
					ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(5), 0)).Children(func() {
						kit.Arrive(glyph("search-x", 24).Style(s.TextColor(s.Palette.TextMuted)), s.Transform{Scale: 0.7}, 0)
						kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.84)), s.Width(s.Fill), s.TextAlign(s.Center), s.Wrap(true))
					})
					return
				}
				for i, p := range hits {
					def(&p.Icon, "map-pin")
					on := p.Name == k.ch
					b := kit.Press(ui.ButtonBase().Label(p.Name).Style(s.Width(s.Fill), s.Padding(t.Space(2)), s.Radius(t.Radius)).Checked(on)).Key(strconv.Quote(p.Name))
					bHot := hover(b)
					// Palette tokens blend against black until the theme resolves them,
					// so the hover wash and the pick tint are resolved before they mix.
					b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return t.Resolve(s.Palette.SurfaceHover).Alpha(unit(bHot.Get())).
							Mix(t.Resolve(s.Palette.Accent).Alpha(0.1), unit(on))
					}, ui.Snappy).Get))
					kit.Stagger(list, b, i).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
							tile(p.Icon, s.Palette.Accent, t.Space(8))
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
								lo, hi := kit.IndexFold(p.Name, q)
								ui.Spans(kit.Marked(t, p.Name, lo, hi)).Style(s.FontSize(t.Rem(0.84)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
								if p.Address != "" {
									lo, hi := kit.IndexFold(p.Address, q)
									ui.Spans(kit.Marked(t, p.Address, lo, hi)).Style(s.FontSize(t.Rem(0.74)), s.TextColor(s.Palette.TextMuted), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
								}
							})
							if o.From != nil {
								kit.Muted(span(haversine(*o.From, p.At), o.Imperial, o.Units)).Style(s.FontSize(t.Rem(0.74)), s.NoShrink(true), s.MaxWidth(t.Space(20)), s.SingleLine(true))
							}
						})
					})
					b.OnClick(func() {
						if !on {
							picked.Set(p.Name)
							root.SetChanged()
							sound.Play(sound.Select)
							kit.Log("LocationSearch", "picked")
						}
					})
				}
			})
		})
	})
}
