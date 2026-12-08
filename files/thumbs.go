package files

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ThumbsOptions name the zoom slider.
type ThumbsOptions struct{ Zoom string }

// Thumbs shows tiles sized by a zoom slider; cue Tick.
func Thumbs(label string, list []FileItem, zoom *float64, selected *int, o ThumbsOptions) ui.Element {
	c := ui.Current()
	validFiles("Thumbs", label, list)
	unique("Thumbs", label, list)
	if zoom == nil || selected == nil || !(*zoom >= 0.5 && *zoom <= 2) || math.IsInf(*zoom, 0) || *selected < -1 || *selected >= len(list) {
		panic(fmt.Sprintf("files: Thumbs %q needs zoom in [0.5,2] and a selection or -1", label))
	}
	def(&o.Zoom, "Zoom")
	t := ui.Untrack(c.Theme)
	// 缩放与选中都镜像成信号：滑块和点选只会写信号，视图那一轮早已过去。
	zoomSig := ptrFloat64(zoom)
	selSig := ptrInt(selected)
	root := kit.Card().Style(style.Width(style.Fill)).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		kit.CardHead("images", label, func() {
			ui.Row().Style(style.Width(t.Space(40)), style.NoShrink(true), style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
				ui.Icon(icon.Must("zoom-out")).Style(style.Width(theme.IconSizeSmallPx), style.Height(theme.IconSizeSmallPx)).Style(style.NoShrink(true), style.TextColor(style.Palette.TextMuted))
				s := ui.Slider(zoomSig, 0.5, 2).Label(o.Zoom).Style(style.Grow(1))
				kit.Change(s, sound.Tick, func() {
					kit.Log("Thumbs", "zoom", "value", zoomSig.Peek())
				})
				ui.Icon(icon.Must("zoom-in")).Style(style.Width(theme.IconSizeSmallPx), style.Height(theme.IconSizeSmallPx)).Style(style.NoShrink(true), style.TextColor(style.Palette.TextMuted))
			})
		})
		// 瓦片宽度是补间：滑块动一格，整排缩略图跟着平滑缩放。
		side := ui.AnimateTo(func() float32 { return t.Space(24) * float32(zoomSig.Get()) }, ui.Snappy)
		ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(t.Space(2)), style.Padding(t.Space(3))).Children(func() {
			for i, f := range list {
				i, f := i, f
				on := func() bool { return selSig.Get() == i }
				tile := kit.Press(ui.ButtonBase().Label(f.Name).Style(style.Direction(style.Vertical), style.Gap(t.Space(1.5)), style.Align(style.Center), style.Width(side.Get), style.Padding(t.Space(2)), style.Radius(t.Radius)).Checked(on)).Key(fileKey(f))
				tileHot := kit.Hover(tile)

				kit.Stagger(root, tile, i)
				tile.Style(style.Background(ui.AnimateColorTo(func() style.Color {
					return t.Background.Mix(t.SurfaceHover, unit(tileHot.Get())).Mix(style.Palette.Accent.Alpha(0.1), unit(on()))
				}, ui.Snappy).Get))
				tile.Style(style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color { return t.Border.Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
				tile.Children(func() {
					fileTileOf(f, func() float32 { return side.Get() * 0.55 })
					ui.Text(f.Name).Style(style.FontSize(t.Rem(0.75)), style.FontWeight(style.Bold), style.TextAlign(style.Center), style.Width(style.Fill), style.SingleLine(true))
				})
				tile.OnClick(func() {
					if !on() {
						selSig.Set(i)
						sound.Play(sound.Select)
						kit.Log("Thumbs", "selected", "index", i)
					}
				})
			}
		})
	})
	return root
}
