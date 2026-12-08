package dashboard

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DeviceShare is one device share; Icon overrides the default.
type DeviceShare struct {
	Kind, Icon string
	Share      float64
}

// DevicesOptions word the card.
type DevicesOptions struct{ Title string }

// Devices shows device shares as tiles over one split bar.
func Devices(shares []DeviceShare, o DevicesOptions) ui.Element {
	c := ui.Current()
	if len(shares) == 0 || len(shares) > 4 {
		panic("dashboard: Devices needs 1–4 shares")
	}
	names, total := make([]string, len(shares)), 0.0
	for i, share := range shares {
		if share.Share < 0 || share.Share > 1 || !finite(share.Share) {
			panic(fmt.Sprintf("dashboard: Devices %q needs a share in [0,1]", share.Kind))
		}
		names[i] = share.Kind
		total += share.Share
	}
	unique("Devices", names)
	if total > 1.0001 {
		panic("dashboard: Devices shares exceed one")
	}
	def(&o.Title, "Devices")
	t := ui.Untrack(c.Theme)
	root := card()
	root.Children(func() {
		kit.CardHead("monitor-smartphone", o.Title, nil)
		ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Padding(theme.InsetCard.Pad())).Children(func() {
			row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)))
			row.Children(func() {
				for i, share := range shares {
					glyph := share.Icon
					if glyph == "" {
						glyph = map[string]string{"desktop": "monitor", "mobile": "smartphone", "tablet": "tablet"}[strings.ToLower(share.Kind)]
					}
					if glyph == "" {
						glyph = "monitor-smartphone"
					}
					box := ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(t.Space(1)), style.Align(style.Center), style.Padding(t.Space(3), t.Space(1)), style.Radius(t.Radius)).Key(share.Kind)
					boxHot := kit.Hover(box)

					box.Style(style.Background(ui.AnimateColorTo(func() style.Color {
						return t.Surface.Mix(palette(t, i).Alpha(0.1), unit(boxHot.Get()))
					}, ui.Snappy).Get))
					kit.Stagger(row, box, i).Children(func() {
						tile(glyph, palette(t, i))
						kit.Numeric(fmt.Sprintf("%.0f%%", 100*share.Share)).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(1.2)), style.NoShrink(true)).
							ContentTransition(ui.ContentTransition{Numeric: true})
						kit.Muted(share.Kind).Style(style.FontSize(t.Rem(0.75)), style.MaxWidth(t.Space(30)), style.SingleLine(true))
					})
				}
			})
			bar := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(2.5)))
			ws := make([]*ui.Animated, len(shares))
			for i, share := range shares {
				target := float32(share.Share)
				ws[i] = ui.AnimateTo(func() float32 { return target }, ui.Smooth)
			}
			bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
				p.Fill(r, style.Palette.SurfaceHover, 999)
				x := r.X
				for i, share := range ws {
					if w := r.W * share.Get(); w > 0 {
						p.Fill(ui.Rect{X: x, Y: r.Y, W: max(0, w-t.Space(0.5)), H: r.H}, palette(t, i), 999)
						x += w
					}
				}
			}))
		})
	})
	return root
}
