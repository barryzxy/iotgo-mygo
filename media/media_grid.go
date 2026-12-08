package media

import (
	"fmt"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MediaItem is a photo, or a clip with Length.
type MediaItem struct {
	Name   string
	Image  *ui.Bitmap
	Length time.Duration
}

// MediaGridOptions tune a MediaGrid.
type MediaGridOptions struct {
	// Columns per row; zero gives 3.
	Columns int
	// Photo and Clip name the badges.
	Photo, Clip string
}

// MediaGrid shows photos and clips with type badges.
func MediaGrid(label string, items []MediaItem, picked *int, o MediaGridOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(items) == 0 || o.Columns < 0 {
		panic(fmt.Sprintf("media: MediaGrid %q needs a label, items and columns not negative", label))
	}
	for i, it := range items {
		if it.Name == "" || it.Image == nil || it.Length < 0 || slices.IndexFunc(items, func(m MediaItem) bool { return m.Name == it.Name }) != i {
			panic(fmt.Sprintf("media: MediaGrid %q items need distinct names, images and lengths not negative", label))
		}
	}
	chosen("MediaGrid", label, picked, -1, len(items))
	if o.Columns == 0 {
		o.Columns = 3
	}
	def(&o.Photo, "Photo")
	def(&o.Clip, "Video")
	t := ui.Untrack(c.Theme)
	ink := s.Palette.Background
	if t.Dark {
		ink = s.Palette.Text
	}
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Label(label)
	// 选中圈跟着 picked 走：只换颜色，不重建格子。
	at := host(picked)
	return root.Children(func() {
		for r := 0; r < len(items); r += o.Columns {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
				for i := r; i < r+o.Columns; i++ {
					if i >= len(items) {
						ui.Box().Style(s.Grow(1), s.Basis(0)).Key(i)
						continue
					}
					it := items[i]
					kind, glyph, note := o.Photo, "image", o.Photo
					if it.Length > 0 {
						kind, glyph, note = o.Clip, "video", clock(it.Length)
					}
					on := func() bool { return i == at.Get() }
					tile := kit.Press(ui.ButtonBase().Label(it.Name+", "+kind).Tooltip(it.Name).Style(s.Grow(1), s.Basis(0), s.AspectRatio(1), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.
						Surface)))
					tileHot := kit.Hover(
						tile)

					tile.Checked(on).Style(s.BorderWidth(t.Space(0.5)), s.BorderColor(ui.AnimateColorTo(func() s.Color { return s.Palette.Accent.Alpha(unit(on())) }, ui.Snappy).Get))
					kit.Arrive(tile, s.Transform{Y: t.Space(2)}, time.Duration(i)*40*time.Millisecond)
					tile.Key(i).Children(func() {
						ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Rows(s.Tracks(s.Fr(1))), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
							ui.Image(it.Image).Fit(ui.Cover).Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.Height(s.Fill),
								s.Scale(func() float32 {
									if tileHot.Get() {
										return 1.06
									}
									return 1
								}),
								ui.Animate(&ui.Transition{Pose: true, Animation: ui.Snappy}))
							ui.Row().Style(s.ColumnStart(1), s.RowStart(1), s.AlignSelf(s.Start), s.JustifySelf(s.Start), s.Margin(t.Space(2)), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999), s.Background(kit.Shade(0.6)), s.TextColor(ink)).Children(func() {
								ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
								kit.Numeric(note).Style(s.FontSize(t.Rem(0.75)))
							})
						})
					})
					tile.OnClick(func() {
						if i != at.Peek() {
							at.Set(i)
							root.SetChanged()
							sound.Play(sound.Tap)
							kit.Log("MediaGrid", "picked", "index", i)
						}
					})
				}
			}).Key(r)
		}
	})
}
