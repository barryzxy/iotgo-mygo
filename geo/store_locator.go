package geo

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Store is a shop shown on the locator.
type Store struct {
	Name, Address string
	At            Point
	Open          bool
}

// StoreLocatorOptions word the list; From adds distances.
type StoreLocatorOptions struct {
	Label, Open, Closed string
	From                *Point
	Imperial            bool
	Units               Units
}

// StoreLocator lists stores over a centering map; cue Select.
func StoreLocator(stores []Store, picked *string, o StoreLocatorOptions) ui.Element {
	c := ui.Current()
	def(&o.Label, "Stores")
	def(&o.Open, "Open")
	def(&o.Closed, "Closed")
	o.Units.fill()
	if len(stores) == 0 || picked == nil {
		panic(fmt.Sprintf("geo: StoreLocator %q needs stores and a picked store", o.Label))
	}
	names := make([]string, len(stores))
	pts := make([]Point, len(stores))
	for i, s := range stores {
		valid("StoreLocator", s.Name, s.At)
		names[i], pts[i] = s.Name, s.At
	}
	unique("StoreLocator", names)
	if *picked != "" && !slices.Contains(names, *picked) {
		panic(fmt.Sprintf("geo: StoreLocator %q has no store %q", o.Label, *picked))
	}
	if o.From != nil {
		valid("StoreLocator", o.Label, *o.From)
		pts = append(pts, *o.From)
	}
	t := c.Theme()
	root := card().Style(style.Overflow(style.Clip)).Role(ui.RoleGroup).Label(o.Label)
	return root.Children(func() {
		aim := middle(pts)
		if i := slices.Index(names, *picked); i >= 0 {
			aim = stores[i].At
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("map")
		// TODO(mygo 1.0): .Height(t.Space(44)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		m := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(44)))
		// shown is unwrapped, so the map pans the short way.
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		shown := ui.Local(m, "lng", func() float64 { return aim.Lng })
		*shown += wrap(aim.Lng - *shown)
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		lat, lng := m.AnimateTo("lat", float32(aim.Lat), ui.Smooth), m.AnimateTo("lng", float32(*shown), ui.Smooth)
		m.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			// One step out keeps every store in view.
			_, zoom := fit(pts, r)
			zoom--
			center := Point{float64(lat), wrap(float64(lng))}
			terrain(p, r, t, center, zoom)
			if o.From != nil {
				x, y := project(center, *o.From, zoom, r)
				var halo, dot ui.Path
				p.FillPath(halo.Circle(x, y, t.Space(3)), style.Palette.Accent.Alpha(0.2))
				p.FillPath(dot.Circle(x, y, t.Space(1.5)), style.Palette.Accent)
			}
			for _, s := range stores {
				x, y := project(center, s.At, zoom, r)
				if s.Name == *picked {
					continue
				}
				pin(p, x, y, t.Space(3), style.Palette.TextMuted, style.Palette.Background)
			}
			if i := slices.Index(names, *picked); i >= 0 {
				x, y := project(center, stores[i].At, zoom, r)
				pin(p, x, y, t.Space(4.5), style.Palette.Danger, style.Palette.Background)
			}
		}))
		c.Key("list")
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(0.5)), style.Padding(t.Space(2))).Role(ui.RoleList)
		list.Children(func() {
			for i, s := range stores {
				c.Key(strconv.Quote(s.Name))
				on := s.Name == *picked
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(s.Name).Style(style.Width(style.Fill), style.Padding(t.Space(2)), style.Radius(t.Radius)).Checked(on))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", style.Palette.SurfaceHover.Alpha(unit(b.Hovered())).Mix(style.Palette.Accent.Alpha(0.1), unit(on)), ui.Snappy))
				kit.Stagger(list, b, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Align(style.Center)).Children(func() {
						tile("store", t.Accent.Mix(t.Danger, unit(on)), t.Space(8))
						// TODO(mygo 1.0): .Gap(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.25))).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.84)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(s.Name).Style(style.FontSize(t.Rem(0.84)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
							if s.Address != "" {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Muted(s.Address).Style(style.FontSize(t.Rem(0.74)), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
							}
						})
						// TODO(mygo 1.0): .Gap(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Column().Style(style.NoShrink(true), style.Gap(t.Space(0.25)), style.Align(style.End)).Children(func() {
							if o.From != nil {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								// TODO(mygo 1.0): .MaxWidth(t.Space(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(span(haversine(*o.From, s.At), o.Imperial, o.Units)).Style(style.FontSize(t.Rem(0.74)), style.FontWeight(style.Bold), style.NoShrink(true), style.MaxWidth(t.Space(24)), style.SingleLine(true))
							}
							state, ink := o.Closed, style.Palette.Danger
							if s.Open {
								state, ink = o.Open, style.Palette.Success
							}
							// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .MaxWidth(t.Space(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(state).Style(style.FontSize(t.Rem(0.7)), style.FontWeight(style.Bold), style.TextColor(ink), style.NoShrink(true), style.MaxWidth(t.Space(24)), style.SingleLine(true))
						})
					})
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if b.Clicked() && !on {
					*picked = s.Name
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("StoreLocator", "picked", "index", i)
				}
			}
		})
	})
}
