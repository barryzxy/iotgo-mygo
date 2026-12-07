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
	t := c.Theme()
	root := card()
	root.Children(func() {
		kit.CardHead("monitor-smartphone", o.Title, nil)
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Padding(theme.InsetCard.Pad())).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)))
			row.Children(func() {
				for i, share := range shares {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(share.Kind)
					glyph := share.Icon
					if glyph == "" {
						glyph = map[string]string{"desktop": "monitor", "mobile": "smartphone", "tablet": "tablet"}[strings.ToLower(share.Kind)]
					}
					if glyph == "" {
						glyph = "monitor-smartphone"
					}
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					box := ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(t.Space(1)), style.Align(style.Center), style.Padding(t.Space(3), t.Space(1)), style.Radius(t.Radius))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					box.Style(style.Background(ui.AnimateColorTo(func() style.Color {
						// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
						return t.Surface.Mix(palette(t, i).Alpha(0.1), unit(box.Hovered()))
					}, ui.Snappy).Get))
					kit.Stagger(row, box, i).Children(func() {
						tile(glyph, palette(t, i))
						// TODO(mygo 1.0): .FontSize(t.Rem(1.2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Numeric(fmt.Sprintf("%.0f%%", 100*share.Share)).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(1.2)), style.NoShrink(true)).
							ContentTransition(ui.ContentTransition{Numeric: true})
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .MaxWidth(t.Space(30)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(share.Kind).Style(style.FontSize(t.Rem(0.75)), style.MaxWidth(t.Space(30)), style.SingleLine(true))
					})
				}
			})
			// TODO(mygo 1.0): .Height(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			bar := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(2.5)))
			ws := make([]float32, len(shares))
			for i, share := range shares {
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				ws[i] = bar.AnimateTo(fmt.Sprint("s", i), float32(share.Share), ui.Smooth)
			}
			bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
				p.Fill(r, style.Palette.SurfaceHover, 999)
				x := r.X
				for i, s := range ws {
					if w := r.W * s; w > 0 {
						p.Fill(ui.Rect{X: x, Y: r.Y, W: max(0, w-t.Space(0.5)), H: r.H}, palette(t, i), 999)
						x += w
					}
				}
			}))
		})
	})
	return root
}
