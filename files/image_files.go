package files

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ImageFile pairs a file with its thumbnail.
type ImageFile struct {
	Item  FileItem
	Image *ui.Bitmap
}

// ImageFiles shows selectable thumbnails with names; cue Select.
func ImageFiles(label string, images []ImageFile, selected *int) ui.Element {
	c := ui.Current()
	if label == "" || len(images) == 0 || selected == nil || *selected < -1 || *selected >= len(images) {
		panic(fmt.Sprintf("files: ImageFiles %q needs images and a selection or -1", label))
	}
	list := make([]FileItem, len(images))
	for i, img := range images {
		validFile("ImageFiles", img.Item)
		if img.Image == nil {
			panic(fmt.Sprintf("files: ImageFiles %q needs bitmap data for %q", label, img.Item.Name))
		}
		list[i] = img.Item
	}
	unique("ImageFiles", label, list)
	// 选中项是宿主的整数指针，镜像成信号后每一格自己判断「我是不是那一个」。
	sel := ptrInt(selected)
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.Columns(s.Repeat(3, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(2))).FocusGroup(ui.Horizontal).Role(ui.RoleList).Label(label)
	root.Children(func() {
		for i, img := range images {
			i, img := i, img
			on := func() bool { return sel.Get() == i }
			tile := kit.Press(ui.ButtonBase().Label(img.Item.Name).Style(s.Direction(s.Vertical), s.Gap(t.Space(1.5)), s.Padding(t.Space(1)), s.Radius(t.Radius)).Checked(on)).Key(fileKey(img.Item))
			tileHot := kit.Hover(tile)

			kit.Lift(tile)
			kit.Stagger(root, tile, i)
			tile.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Background.Mix(t.SurfaceHover, unit(tileHot.Get())).Mix(s.Palette.Accent.Alpha(0.1), unit(on()))
			}, ui.Snappy).Get))
			tile.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
			tile.Children(func() {
				ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Width(s.Fill)).Children(func() {
					ui.Image(img.Image).Fit(ui.Cover).Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.AspectRatio(4.0/3), s.Radius(t.Radius))
					badge := ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.AlignSelf(s.Start), s.JustifySelf(s.End), s.Margin(t.Space(1.5)), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.
						Accent), s.TextColor(s.Palette.
						AccentText)).Style(s.Width(t.Space(5)), s.Height(t.Space(5)))
					k := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Bouncy)
					badge.Style(s.ScaleX(func() float32 { return k.Get() }), s.ScaleY(func() float32 { return k.Get() })).Style(ui.LiveOpacity(k)).Children(func() { ui.Icon(icon.Must("check")).Style(s.Width(12), s.Height(12)) })
				})
				ui.Column().Style(s.Width(s.Fill), s.Padding(0, t.Space(1), t.Space(1), t.Space(1))).Children(func() {
					ui.Text(img.Item.Name).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Width(s.Fill), s.SingleLine(true))
					sizeText(img.Item.Size).Style(s.FontSize(t.Rem(0.7)))
				})
			})
			tile.OnClick(func() {
				if !on() {
					sel.Set(i)
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("ImageFiles", "selected", "index", i)
				}
			})
		}
	})
	return root
}
