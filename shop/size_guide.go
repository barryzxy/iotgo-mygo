package shop

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SizeRow is one size guide row.
type SizeRow struct {
	Size, Chest, Waist string
}

// SizeGuideOptions word the button and column heads.
type SizeGuideOptions struct{ Guide, Size, Chest, Waist string }

// SizeGuide opens a striped size table popover; cue Open.
func SizeGuide(rows []SizeRow, open *bool, o SizeGuideOptions) ui.Element {
	c := ui.Current()
	if len(rows) == 0 || open == nil {
		panic("shop: SizeGuide needs rows and open state")
	}
	for _, r := range rows {
		if r.Size == "" || r.Chest == "" || r.Waist == "" {
			panic(fmt.Sprintf("shop: SizeGuide row %q needs every cell", r.Size))
		}
	}
	def(&o.Guide, "Size guide")
	def(&o.Size, "Size")
	def(&o.Chest, "Chest")
	def(&o.Waist, "Waist")
	t := c.Theme()
	root := ui.Box().Style(s.AlignSelf(s.Start))
	root.Children(func() {
		b := kit.Press(ui.ButtonBase().Label(o.Guide).Style(s.Radius(999)).Expanded(*open))
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(b.Hovered() || *open)) }, ui.Snappy).Get))
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(*open)) }, ui.Snappy).Get))
		b.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(3))).Children(func() {
				ui.Icon(icon.Must("ruler")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.TextColor(s.Palette.TextMuted))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Guide).Style(s.FontSize(t.Rem(0.85)), s.NoShrink(true))
			})
		})
		// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		b.OnClick(func() {
			*open = !*open
			root.SetChanged()
			if *open {
				sound.Play(sound.Open)
			} else {
				sound.Play(sound.Close)
			}
			kit.Log("SizeGuide", "toggled", "open", *open)
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if ui.PopoverBase(b, open, func(panel ui.Element) {
			panel.Style(s.Margin(t.Space(1), 0, 0, 0)).Style(s.Width(t.Space(72))).Style(s.Padding(t.Space(2))).Style(s.Radius(t.Radius)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Style(s.Origin(0.5, 0))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(panel, s.Transform{Scale: 0.95, Y: -t.Space(1)}, 0)
			cells := func(bg s.Color, bold bool, values ...string) ui.Element {
				// TODO(mygo 1.0): .Radius(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				return ui.Row().Style(s.Width(s.Fill), s.Radius(t.Space(1)), s.Background(bg)).Children(func() {
					for i, v := range values {
						cell := ui.Text(v).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.Basis(0), s.MinWidth(0), s.Padding(t.Space(1.5), t.Space(2))).Key(i)
						if bold {
							// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
							// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
							cell.Style(s.FontWeight(s.Bold)).Style(s.TextColor(s.Palette.TextMuted))
						}
					}
				})
			}
			c.Key("head")
			cells(s.Palette.Surface, true, o.Size, o.Chest, o.Waist)
			// TODO(mygo 1.0): .MaxHeight(t.Space(64)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			list := ui.ScrollView().Key("rows").Style(s.Width(s.Fill), s.MaxHeight(t.Space(64)))
			list.Children(func() {
				for i, r := range rows {
					kit.Stagger(list, cells(s.Palette.Surface.Alpha(0.5*unit(i%2 == 1)), false, r.Size, r.Chest, r.Waist), i).Key(i)
				}
			})
		}).Dismissed() {
			root.SetChanged()
			sound.Play(sound.Close)
			kit.Log("SizeGuide", "dismissed")
		}
	})
	return root
}
