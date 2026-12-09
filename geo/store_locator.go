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

// StoreLocator lists stores over a centering map; cue Select. picked is a signal,
// since the map recenters and the rows mark themselves from it.
func StoreLocator(stores []Store, picked *ui.Signal[string], o StoreLocatorOptions) ui.Element {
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
	if picked.Peek() != "" && !slices.Contains(names, picked.Peek()) {
		panic(fmt.Sprintf("geo: StoreLocator %q has no store %q", o.Label, picked.Peek()))
	}
	if o.From != nil {
		valid("StoreLocator", o.Label, *o.From)
		pts = append(pts, *o.From)
	}
	t := ui.Untrack(c.Theme)
	root := card().Style(style.Overflow(style.Clip)).Role(ui.RoleGroup).Label(o.Label)
	//// aim is where the map wants to sit: the picked store, or the
	//// middle of them all. It reads picked, so the animated latitude follows a
	//// pick as a binding does.
	aim := func() Point {
		if i := slices.Index(names, picked.Get()); i >= 0 {
			return stores[i].At
		}
		return middle(pts)
	}
	return root.Children(func() {
		m := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(44))).Key("map")
		// shown is unwrapped, so the map pans the short way: unlike the latitude, the
		// longitude is a fold across picks and has to keep the angle it reached.
		// 起点取快照：经纬度各自有补间与 Watch 推着走，装配这一下不该挂订阅。
		shown := ui.Untrack(aim).Lng
		lat := ui.AnimateTo(func() float32 { return float32(aim().Lat) }, ui.Smooth)
		lng := ui.NewAnimated(float32(shown), ui.Smooth)
		ui.Watch(picked.Get, func(_, _ string) {
			shown += wrap(aim().Lng - shown)
			lng.Set(float32(shown))
		})
		// A Draw does not track signals, so the panning map asks for its frames.
		ui.Watch(lat.Get, func(_, _ float32) { m.Repaint() })
		ui.Watch(lng.Get, func(_, _ float32) { m.Repaint() })
		m.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			// One step out keeps every store in view.
			_, zoom := fit(pts, r)
			zoom--
			center := Point{float64(lat.Peek()), wrap(float64(lng.Peek()))}
			terrain(p, r, t, center, zoom)
			if o.From != nil {
				x, y := project(center, *o.From, zoom, r)
				var halo, dot ui.Path
				p.FillPath(halo.Circle(x, y, t.Space(3)), style.Palette.Accent.Alpha(0.2))
				p.FillPath(dot.Circle(x, y, t.Space(1.5)), style.Palette.Accent)
			}
			chose := picked.Peek()
			for _, s := range stores {
				x, y := project(center, s.At, zoom, r)
				if s.Name == chose {
					continue
				}
				pin(p, x, y, t.Space(3), style.Palette.TextMuted, style.Palette.Background)
			}
			if i := slices.Index(names, chose); i >= 0 {
				x, y := project(center, stores[i].At, zoom, r)
				pin(p, x, y, t.Space(4.5), style.Palette.Danger, style.Palette.Background)
			}
		}))
		list := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(0.5)), style.Padding(t.Space(2))).Role(ui.RoleList).Key("list")
		list.Children(func() {
			for i, s := range stores {
				// The row keeps its place when a pick moves: only what the pick decides
				// is bound to it, so the staggered entrance plays once.
				on := func() bool { return s.Name == picked.Get() }
				b := kit.Press(ui.ButtonBase().Label(s.Name).Style(style.Width(style.Fill), style.Padding(t.Space(2)), style.Radius(t.Radius)).Checked(on)).Key(strconv.Quote(s.Name))
				bHot := hover(b)
				// Palette tokens blend against black until the theme resolves them,
				// so the hover wash and the pick tint are resolved before they mix.
				b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
					return t.Resolve(style.Palette.SurfaceHover).Alpha(unit(bHot.Get())).
						Mix(t.Resolve(style.Palette.Accent).Alpha(0.1), unit(on()))
				}, ui.Snappy).Get))
				kit.Stagger(list, b, i).Children(func() {
					ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Align(style.Center)).Children(func() {
						// tile takes a finished color, so the tint is the thing that follows
						// the pick rather than the whole row.
						ui.DynamicOn(on, func(isOn bool) {
							tile("store", t.Accent.Mix(t.Danger, unit(isOn)), t.Space(8))
						})
						ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.25))).Children(func() {
							ui.Text(s.Name).Style(style.FontSize(t.Rem(0.84)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
							if s.Address != "" {
								kit.Muted(s.Address).Style(style.FontSize(t.Rem(0.74)), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
							}
						})
						ui.Column().Style(style.NoShrink(true), style.Gap(t.Space(0.25)), style.Align(style.End)).Children(func() {
							if o.From != nil {
								ui.Text(span(haversine(*o.From, s.At), o.Imperial, o.Units)).Style(style.FontSize(t.Rem(0.74)), style.FontWeight(style.Bold), style.NoShrink(true), style.MaxWidth(t.Space(24)), style.SingleLine(true))
							}
							state, ink := o.Closed, style.Palette.Danger
							if s.Open {
								state, ink = o.Open, style.Palette.Success
							}
							ui.Text(state).Style(style.FontSize(t.Rem(0.7)), style.FontWeight(style.Bold), style.TextColor(ink), style.NoShrink(true), style.MaxWidth(t.Space(24)), style.SingleLine(true))
						})
					})
				})
				b.OnClick(func() {
					if !on() {
						picked.Set(s.Name)
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("StoreLocator", "picked", "index", i)
					}
				})
			}
		})
	})
}
