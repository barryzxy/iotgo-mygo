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
	t := ui.Untrack(c.Theme)
	root := card()
	root.Children(func() {
		kit.CardHead("globe", o.Title, nil)
		ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Padding(theme.InsetCard.Pad())).Children(func() {
			bar := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(2.5)))
			shares := make([]*ui.Animated, len(sources))
			for i, source := range sources {
				target := float32(source.Share)
				shares[i] = ui.AnimateTo(func() float32 { return target }, ui.Smooth)
			}
			bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
				p.Fill(r, style.Palette.SurfaceHover, 999)
				x := r.X
				for i, s := range shares {
					if w := r.W * s.Get(); w > 0 {
						p.Fill(ui.Rect{X: x, Y: r.Y, W: max(0, w-t.Space(0.5)), H: r.H}, palette(t, i), 999)
						x += w
					}
				}
			}))
			list := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1)))
			list.Children(func() {
				for i, source := range sources {
					row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Align(style.Center), style.Padding(theme.InsetBar.Pad()), style.Radius(t.Radius)).Key(source.Name)
					rowHot := kit.Hover(row)

					row.Style(style.Background(ui.AnimateColorTo(func() style.Color {
						return style.Palette.SurfaceHover.Alpha(unit(rowHot.Get()))
					}, ui.Snappy).Get))
					kit.Stagger(list, row, i).Children(func() {
						if source.Icon != "" {
							ui.Icon(icon.Must(source.Icon)).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.NoShrink(true), style.TextColor(palette(t, i)))
						} else {
							ui.Box().Style(style.Width(t.Space(2.5)), style.Height(t.Space(2.5))).Style(style.NoShrink(true), style.Radius(999), style.Background(palette(t, i)))
						}
						ui.Text(source.Name).Style(style.FontSize(t.Rem(0.85)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
						kit.Numeric(fmt.Sprintf("%.0f%%", 100*source.Share)).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(0.85)), style.NoShrink(true))
					})
				}
			})
		})
	})
	return root
}
