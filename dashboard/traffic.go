package dashboard

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Share is one named fraction; Icon is a Lucide name.
type Share struct {
	Name, Icon string
	Share      float64
}

// TrafficOptions word the card.
type TrafficOptions struct{ Title string }

// Traffic shows sources as one split bar and ranked rows.
func Traffic(sources []Share, o TrafficOptions) ui.Element {
	c := ui.Current()
	if len(sources) == 0 {
		panic("dashboard: Traffic needs sources")
	}
	names, total := make([]string, len(sources)), 0.0
	for i, source := range sources {
		if source.Share < 0 || source.Share > 1 || !finite(source.Share) {
			panic(fmt.Sprintf("dashboard: Traffic source %q needs a share in [0,1]", source.Name))
		}
		names[i] = source.Name
		total += source.Share
	}
	unique("Traffic", names)
	if total > 1.0001 {
		panic("dashboard: Traffic shares exceed one")
	}
	def(&o.Title, "Traffic sources")
	t := c.Theme()
	root := card()
	root.Children(func() {
		kit.CardHead("globe", o.Title, nil)
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Padding(theme.InsetCard.Pad())).Children(func() {
			// TODO(mygo 1.0): .Height(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			bar := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(2.5)))
			shares := make([]float32, len(sources))
			for i, source := range sources {
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				shares[i] = bar.AnimateTo(fmt.Sprint("s", i), float32(source.Share), ui.Smooth)
			}
			bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
				p.Fill(r, style.Palette.SurfaceHover, 999)
				x := r.X
				for i, s := range shares {
					if w := r.W * s; w > 0 {
						p.Fill(ui.Rect{X: x, Y: r.Y, W: max(0, w-t.Space(0.5)), H: r.H}, palette(t, i), 999)
						x += w
					}
				}
			}))
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			list := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1)))
			list.Children(func() {
				for i, source := range sources {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(source.Name)
					// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(theme.InsetBar.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Align(style.Center), style.Padding(theme.InsetBar.Pad()), style.Radius(t.Radius))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					row.Background(row.AnimateColor("bg", style.Palette.SurfaceHover.Alpha(unit(row.Hovered())), ui.Snappy))
					kit.Stagger(list, row, i).Children(func() {
						if source.Icon != "" {
							// TODO(mygo 1.0): .TextColor(palette(t, i)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Icon(icon.Must(source.Icon)).Size(theme.IconSizePx, theme.IconSizePx).Style(style.NoShrink(true), style.TextColor(palette(t, i)))
						} else {
							// TODO(mygo 1.0): .Background(palette(t, i)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Box().Size(t.Space(2.5), t.Space(2.5)).Style(style.NoShrink(true), style.Radius(999), style.Background(palette(t, i)))
						}
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(source.Name).Style(style.FontSize(t.Rem(0.85)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Numeric(fmt.Sprintf("%.0f%%", 100*source.Share)).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(0.85)), style.NoShrink(true))
					})
				}
			})
		})
	})
	return root
}
