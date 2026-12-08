package shop

import (
	"fmt"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ProductGalleryOptions word the gallery; Item takes the number.
type ProductGalleryOptions struct {
	Item, Previous, Next string
}

// ProductGallery shows a main image over thumbnails; cue Select.
func ProductGallery(images []*ui.Bitmap, selected *int, o ProductGalleryOptions) ui.Element {
	c := ui.Current()
	if len(images) == 0 || selected == nil || *selected < 0 || *selected >= len(images) {
		panic(fmt.Sprintf("shop: ProductGallery needs images and a selection, got %d of %d", deref(selected), len(images)))
	}
	for _, image := range images {
		if image == nil {
			panic("shop: ProductGallery images must not be nil")
		}
	}
	def(&o.Item, "Image %d")
	def(&o.Previous, "Previous image")
	def(&o.Next, "Next image")
	t := ui.Untrack(c.Theme)
	// 选中的下标住信号：主图、计数、箭头禁用态、缩略图勾选都随它变。
	sel := ptrInt(selected)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleGroup)
	pick := func(i int, event string) {
		sel.Set(i)
		sound.Play(sound.Select)
		kit.Log("ProductGallery", event, "index", i)
	}
	root.Children(func() {
		ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Width(s.Fill), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Surface)).Children(func() {
			// 主图随选中换：ui.Dynamic 按下标重建，配 Enter/Exit 透明度做交叉淡入。
			ui.Dynamic(func() {
				ui.Image(images[sel.Get()]).Fit(ui.Cover).
					Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.AspectRatio(4.0/3)).
					Style(s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)), ui.Animate(&ui.Transition{Opacity: true, Animation: ui.Animation{Duration: 220 * time.Millisecond, Ease: ui.EaseOut}})).
					Key(sel.Get())
			})
			ui.Row().Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.AlignSelf(s.Center), s.Justify(s.SpaceBetween), s.Padding(0, t.Space(2))).Children(func() {
				arrow := func(name, glyph string, off func() bool) ui.Element {
					b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(s.Width(t.Space(9)), s.Height(t.Space(9))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999))).Disabled(off)
					hov := wireHover(b)
					b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Background.Alpha(0.75 + 0.25*unit(hov.Get())) }, ui.Snappy).Get)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.08)}))
					return b.Children(func() { ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
				}
				prev := arrow(o.Previous, "chevron-left", func() bool { return sel.Peek() == 0 })
				next := arrow(o.Next, "chevron-right", func() bool { return sel.Peek() == len(images)-1 })
				prev.OnClick(func() {
					if v := sel.Peek(); v > 0 {
						pick(v-1, "previous")
					}
				})
				next.OnClick(func() {
					if v := sel.Peek(); v < len(images)-1 {
						pick(v+1, "next")
					}
				})
			})
			ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.AlignSelf(s.End), s.JustifySelf(s.End), s.Margin(t.Space(2))).Children(func() {
				count := ui.NewMemoFunc(func() string { return strconv.Itoa(sel.Get()+1) + " / " + strconv.Itoa(len(images)) }, func(a, b string) bool { return a == b })
				kit.Numeric(count.Get).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999), s.Background(s.Palette.Background.Alpha(0.85))).ContentTransition(ui.ContentTransition{Numeric: true})
			})
		})
		strip := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(0, 0, t.Space(1), 0)).FocusGroup(ui.Horizontal)
		strip.Children(func() {
			seen := map[*ui.Bitmap]int{}
			for i, image := range images {
				// Keyed by image and repeat, so reorders keep identity.
				key := thumbKey{image, seen[image]}
				seen[image]++
				on := func() bool { return i == sel.Get() }
				name := fmt.Sprintf(o.Item, i+1)
				thumb := kit.Press(ui.ButtonBase().Label(name).Style(s.Width(t.Space(14)), s.Height(t.Space(14))).Style(s.NoShrink(true), s.Radius(t.Radius), s.Overflow(s.Clip)).Checked(on)).Key(key)
				kit.Stagger(strip, thumb, i)
				thumb.Style(s.BorderWidth(t.Space(0.5)), s.BorderColor(ui.AnimateColorTo(func() s.Color { return s.Palette.Border.Alpha(0).Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
				// Dims the image, so the thumb keeps its arrival fade.
				hov := wireHover(thumb)
				dim := ui.AnimateTo(func() float32 { return 0.6 + 0.4*unit(on() || hov.Get()) }, ui.Snappy)
				thumb.Children(func() {
					ui.Image(image).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill), s.Opacity(func() float32 { return dim.Get() }))
				})
				thumb.OnClick(func() {
					if !on() {
						pick(i, "selected")
					}
				})
			}
		})
	})
	return root
}

type thumbKey struct {
	image *ui.Bitmap
	n     int
}

func deref(p *int) int {
	if p == nil {
		return -1
	}
	return *p
}
