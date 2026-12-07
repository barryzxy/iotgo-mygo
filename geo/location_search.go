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

// LocationSearch filters places by name or address; cue Select.
func LocationSearch(query *string, places []Place, picked *string, o LocationSearchOptions) ui.Element {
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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(3))).Role(ui.RoleGroup)
	return root.Children(func() {
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("field")
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		frame := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Radius(999), s.Background(s.Palette.Background))
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		frame.Border(1, frame.AnimateColor("ring", t.Border.Mix(t.Accent, unit(frame.FocusWithin())), ui.Snappy))
		frame.Children(func() {
			glyph("search", 16).Style(s.TextColor(s.Palette.TextMuted))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.86)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			in := ui.TextInputBase(query).Placeholder(o.Placeholder).Label(o.Placeholder).Style(s.FontSize(t.Rem(0.86)), s.Grow(1), s.MinWidth(0))
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			if in.Changed() {
				root.SetChanged()
				kit.Log("LocationSearch", "query", "runes", utf8.RuneCountInString(*query))
			}
		})
		q := strings.TrimSpace(*query)
		var hits []Place
		for _, p := range places {
			if lo, _ := kit.IndexFold(p.Name, q); lo >= 0 {
				hits = append(hits, p)
			} else if lo, _ := kit.IndexFold(p.Address, q); lo >= 0 {
				hits = append(hits, p)
			}
		}
		c.Key("list")
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Role(ui.RoleList)
		list.Children(func() {
			if len(hits) == 0 {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(5), 0)).Children(func() {
					// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
					kit.Arrive(glyph("search-x", 24).Style(s.TextColor(s.Palette.TextMuted)), s.Transform{Scale: 0.7}, 0)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.84)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.84)), s.Width(s.Fill), s.TextAlign(s.Center), s.Wrap(true))
				})
				return
			}
			for i, p := range hits {
				def(&p.Icon, "map-pin")
				c.Key(strconv.Quote(p.Name))
				on := p.Name == *picked
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(p.Name).Style(s.Width(s.Fill), s.Padding(t.Space(2)), s.Radius(t.Radius)).Checked(on))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(b.Hovered())).Mix(s.Palette.Accent.Alpha(0.1), unit(on)), ui.Snappy))
				kit.Stagger(list, b, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
						tile(p.Icon, s.Palette.Accent, t.Space(8))
						// TODO(mygo 1.0): .Gap(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
							lo, hi := kit.IndexFold(p.Name, q)
							// TODO(mygo 1.0): .FontSize(t.Rem(0.84)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Spans(kit.Marked(t, p.Name, lo, hi)).Style(s.FontSize(t.Rem(0.84)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
							if p.Address != "" {
								lo, hi := kit.IndexFold(p.Address, q)
								// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Spans(kit.Marked(t, p.Address, lo, hi)).Style(s.FontSize(t.Rem(0.74)), s.TextColor(s.Palette.TextMuted), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
							}
						})
						if o.From != nil {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .MaxWidth(t.Space(20)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(span(haversine(*o.From, p.At), o.Imperial, o.Units)).Style(s.FontSize(t.Rem(0.74)), s.NoShrink(true), s.MaxWidth(t.Space(20)), s.SingleLine(true))
						}
					})
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if b.Clicked() && !on {
					*picked = p.Name
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("LocationSearch", "picked")
				}
			}
		})
	})
}
