package shop

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VariantStock is one variant, its stock and optional swatch.
type VariantStock struct {
	Name   string
	Stock  int
	Swatch style.Color
}

// VariantsOptions word the groups; Stock takes the count left.
type VariantsOptions struct{ Color, Size, Stock string }

// Variants picks a swatch and size, sold-out struck; cue Select.
func Variants(colors, sizes []VariantStock, color, size *int, o VariantsOptions) ui.Element {
	c := ui.Current()
	if len(colors) == 0 || len(sizes) == 0 || color == nil || size == nil ||
		*color < -1 || *color >= len(colors) || *size < -1 || *size >= len(sizes) {
		panic("shop: Variants needs options and selections or -1")
	}
	for _, list := range [][]VariantStock{colors, sizes} {
		seen := map[string]bool{}
		for _, v := range list {
			if v.Name == "" || seen[v.Name] || v.Stock < 0 {
				panic(fmt.Sprintf("shop: Variants needs unique named variants with stock, got %q", v.Name))
			}
			seen[v.Name] = true
		}
	}
	def(&o.Color, "Color")
	def(&o.Size, "Size")
	def(&o.Stock, "%d left")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(3))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for g, group := range []struct {
			name     string
			items    []VariantStock
			selected *int
		}{{o.Color, colors, color}, {o.Size, sizes, size}} {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(g)
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1.5))).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(group.name).Style(style.FontSize(t.Rem(0.8)), style.FontWeight(style.Bold))
					if s := *group.selected; s >= 0 {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(group.items[s].Name).Style(style.FontSize(t.Rem(0.8))).ContentTransition(ui.ContentTransition{})
						if n := group.items[s].Stock; n < 5 {
							kit.Chip(fmt.Sprintf(o.Stock, n), style.Palette.Warning)
						}
					}
				})
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(style.Wrap(true), style.Gap(t.Space(2))).FocusGroup(ui.Horizontal).Children(func() {
					for i, v := range group.items {
						c.Key(v.Name)
						on := *group.selected == i
						out := v.Stock == 0
						name := fmt.Sprintf("%s (%s)", v.Name, fmt.Sprintf(o.Stock, v.Stock))
						swatch := v.Swatch.A > 0
						b := kit.Press(ui.ButtonBase().Label(name).Tooltip(v.Name).Style(style.Radius(999)).Checked(on)).Disabled(out)
						if swatch {
							// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
							b.Size(t.Space(9), t.Space(9)).Padding(t.Space(0.75))
						} else {
							// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
							// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
							// TODO(mygo 1.0): .MinWidth is an attribute now: put s.MinWidth(…) in the element's Style, given a signal or a function of the state
							b.MinWidth(t.Space(11)).Padding(t.Space(1.5), t.Space(3)).Radius(t.Radius)
						}
						// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
						// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
						b.Border(t.Space(0.5), b.AnimateColor("line", t.Border.Mix(t.Accent, unit(on)).Mix(t.TextMuted, 0.4*unit(b.Hovered() && !on)), ui.Snappy))
						b.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
							if !out {
								return
							}
							var slash ui.Path
							slash.MoveTo(r.X+r.W*0.2, r.Y+r.H*0.8).LineTo(r.X+r.W*0.8, r.Y+r.H*0.2)
							p.StrokePath(&slash, 1, style.Palette.TextMuted)
						}))
						b.Children(func() {
							if swatch {
								// TODO(mygo 1.0): .Background(v.Swatch) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Radius(999), style.Background(v.Swatch))
								return
							}
							// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(v.Name).Style(style.FontSize(t.Rem(0.85)), style.FontWeight(style.Bold), style.NoShrink(true), style.TextAlign(style.Center))
						})
						// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
						if b.Clicked() && !out && !on {
							*group.selected = i
							root.SetChanged()
							sound.Play(sound.Select)
							kit.Log("Variants", "selected", "group", g, "index", i)
						}
					}
				})
			})
		}
	})
	return root
}
