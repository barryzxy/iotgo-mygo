package shop

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"slices"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Category is one storefront category tile.
type Category struct {
	Name  string
	Image *ui.Bitmap
	Count int
}

// CategoriesOptions word the count, "%d" taking it.
type CategoriesOptions struct{ Item, Items string }

// Categories shows image tiles that zoom on hover; cue Tap.
func Categories(categories []Category, selected *int, o CategoriesOptions) ui.Element {
	c := ui.Current()
	if len(categories) == 0 || selected == nil || *selected < -1 || *selected >= len(categories) {
		panic("shop: Categories needs categories and a selection or -1")
	}
	def(&o.Item, "%d item")
	def(&o.Items, "%d items")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(style.Columns(style.Repeat(3, style.Fr(1))), style.Width(style.Fill), style.Gap(t.Space(2.5))).Role(ui.RoleGroup)
	root.Children(func() {
		for i, cat := range categories {
			if cat.Name == "" || cat.Image == nil || cat.Count < 0 || slices.IndexFunc(categories, func(o Category) bool { return o.Name == cat.Name }) != i {
				panic(fmt.Sprintf("shop: Categories tile %q needs a unique name, an image and a count", cat.Name))
			}
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(cat.Name)
			on := i == *selected
			tile := kit.Press(ui.ButtonBase().Label(cat.Name).Style(style.Direction(style.Vertical), style.Align(style.Stretch), style.Radius(t.Radius), style.Overflow(style.Clip)).Checked(on))
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			tile.Style(style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color { return t.Border.Mix(t.Accent, unit(on)) }, ui.Snappy).Get))
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			tile.Style(style.Background(ui.AnimateColorTo(func() style.Color {
				return t.Background.Mix(t.SurfaceHover, unit(tile.Hovered())).Mix(style.Palette.Accent.Alpha(0.1), unit(on))
			}, ui.Snappy).Get))
			kit.Stagger(root, tile, i)
			tile.Children(func() {
				ui.Box().Style(style.Width(style.Fill), style.AspectRatio(1.4), style.Overflow(style.Clip)).Children(func() {
					img := ui.Image(cat.Image).Fit(ui.Cover).Style(style.Width(style.Fill), style.Height(style.Fill))
					// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					z := 1 + 0.06*img.AnimateTo("zoom", unit(tile.Hovered()), ui.Smooth)
					// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
					img.Style(style.ScaleX(z), style.ScaleY(z))
					// TODO(mygo 1.0): .Top(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Right(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Right(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					badge := ui.Box().Style(style.Position(style.Absolute), style.Top(t.Space(1.5)), style.Right(t.Space(1.5)), style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.Background(style.Palette.
						Accent), style.TextColor(style.Palette.
						AccentText)).Style(style.Width(t.Space(6)), style.Height(t.Space(6)))

					s := max(0, badge.AnimateTo("on", unit(on), ui.Bouncy))
					badge.Style(style.ScaleX(s), style.ScaleY(s)).Children(func() {
						ui.Icon(icon.Must("check")).Style(style.Width(theme.IconSizeSmallPx), style.Height(theme.IconSizeSmallPx))
					})
				})
				// TODO(mygo 1.0): .Gap(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(0.25)), style.Padding(t.Space(2), t.Space(2.5))).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(cat.Name).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(0.9)), style.Width(style.Fill), style.SingleLine(true))
					items := o.Items
					if cat.Count == 1 {
						items = o.Item
					}
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(fmt.Sprintf(items, cat.Count)).Style(style.FontSize(t.Rem(0.75)), style.Width(style.Fill), style.SingleLine(true))
				})
			})
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			tile.OnClick(func() {
				if *selected != i {
					*selected = i
					root.SetChanged()
					sound.Play(sound.Tap)
					kit.Log("Categories", "selected", "index", i)
				}
			})
		}
	})
	return root
}
