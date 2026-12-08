package shop

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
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
	t := ui.Untrack(c.Theme)
	// 选择态住信号：点中某块时其余块的选中样式（描边、底色、徽标）随之反应，
	// ptrInt 把信号写回宿主的 *int。
	sel := ptrInt(selected)
	root := ui.Box().Style(style.Columns(style.Repeat(3, style.Fr(1))), style.Width(style.Fill), style.Gap(t.Space(2.5))).Role(ui.RoleGroup)
	root.Children(func() {
		for i, cat := range categories {
			if cat.Name == "" || cat.Image == nil || cat.Count < 0 || slices.IndexFunc(categories, func(o Category) bool { return o.Name == cat.Name }) != i {
				panic(fmt.Sprintf("shop: Categories tile %q needs a unique name, an image and a count", cat.Name))
			}
			on := func() bool { return sel.Get() == i }
			tile := kit.Press(ui.ButtonBase().Label(cat.Name).Style(style.Direction(style.Vertical), style.Align(style.Stretch), style.Radius(t.Radius), style.Overflow(style.Clip)).Checked(on)).Key(cat.Name)
			hover := wireHover(tile)
			tile.Style(style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color { return t.Border.Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
			tile.Style(style.Background(ui.AnimateColorTo(func() style.Color {
				return t.Background.Mix(t.SurfaceHover, unit(hover.Get())).Mix(style.Palette.Accent.Alpha(0.1), unit(on()))
			}, ui.Snappy).Get))
			kit.Stagger(root, tile, i)
			tile.Children(func() {
				ui.Box().Style(style.Width(style.Fill), style.AspectRatio(1.4), style.Overflow(style.Clip)).Children(func() {
					img := ui.Image(cat.Image).Fit(ui.Cover).Style(style.Width(style.Fill), style.Height(style.Fill))
					// 悬停缩放走动画值：hover 亮时 zoom 逼近 1，图随之放大。
					zoom := ui.AnimateTo(func() float32 { return unit(hover.Get()) }, ui.Smooth)
					img.Style(style.ScaleX(func() float32 { return 1 + 0.06*zoom.Get() }), style.ScaleY(func() float32 { return 1 + 0.06*zoom.Get() }))
					badge := ui.Box().Style(style.Position(style.Absolute), style.Top(t.Space(1.5)), style.Right(t.Space(1.5)), style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.Background(style.Palette.
						Accent), style.TextColor(style.Palette.
						AccentText)).Style(style.Width(t.Space(6)), style.Height(t.Space(6)))
					pop := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Bouncy)
					badge.Style(style.ScaleX(func() float32 { return max(0, pop.Get()) }), style.ScaleY(func() float32 { return max(0, pop.Get()) })).Children(func() {
						ui.Icon(icon.Must("check")).Style(style.Width(theme.IconSizeSmallPx), style.Height(theme.IconSizeSmallPx))
					})
				})
				ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(0.25)), style.Padding(t.Space(2), t.Space(2.5))).Children(func() {
					ui.Text(cat.Name).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(0.9)), style.Width(style.Fill), style.SingleLine(true))
					items := o.Items
					if cat.Count == 1 {
						items = o.Item
					}
					kit.Muted(fmt.Sprintf(items, cat.Count)).Style(style.FontSize(t.Rem(0.75)), style.Width(style.Fill), style.SingleLine(true))
				})
			})
			tile.OnClick(func() {
				if sel.Get() != i {
					sel.Set(i)
					sound.Play(sound.Tap)
					kit.Log("Categories", "selected", "index", i)
				}
			})
		}
	})
	return root
}
