package media

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GalleryOptions tune a Gallery.
type GalleryOptions struct {
	// Columns per row; zero gives 3.
	Columns int
	// Item names a tile by number; "Photo %d" by default.
	Item               string
	Back, Forth, Close string
}

// Gallery is an image grid; open shows one large.
func Gallery(label string, images []*ui.Bitmap, open *int, o GalleryOptions) ui.Element {
	c := ui.Current()
	pictures("Gallery", label, images)
	chosen("Gallery", label, open, -1, len(images))
	if o.Columns < 0 {
		panic(fmt.Sprintf("media: Gallery %q columns must not be negative", label))
	}
	if o.Columns == 0 {
		o.Columns = 3
	}
	def(&o.Item, "Photo %d")
	def(&o.Back, "Previous")
	def(&o.Forth, "Next")
	def(&o.Close, "Close")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Label(label)
	shown := host(open)
	last := len(images) - 1
	set := func(to int, cue sound.Cue, event string) {
		if to == shown.Peek() {
			return
		}
		shown.Set(to)
		root.SetChanged()
		sound.Play(cue)
		kit.Log("Gallery", event, "index", to)
	}
	root.Children(func() {
		for r := 0; r <= last; r += o.Columns {
			r := r
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Key(r).Children(func() {
				for i := r; i < r+o.Columns; i++ {
					i := i
					if i > last {
						ui.Box().Style(s.Grow(1), s.Basis(0)).Key(i)
						continue
					}
					name := fmt.Sprintf(o.Item, i+1)
					tile := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(s.Grow(1), s.Basis(0), s.AspectRatio(1), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Surface))).Key(i)
					tileHot := kit.Hover(tile)
					// 悬停放大交给绑定：图自己读那条信号，过场由 ui.Animate 补。
					tile.Children(func() {
						ui.Image(images[i]).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill),
							s.Scale(func() float32 { return 1 + 0.06*unit(tileHot.Get()) }),
							ui.Animate(&ui.Transition{Pose: true, Animation: ui.Snappy}))
					})
					kit.Arrive(tile, s.Transform{Y: t.Space(2)}, time.Duration(i)*40*time.Millisecond)
					tile.OnClick(func() { set(i, sound.Open, "opened") })
				}
			})
		}
	})
	back, forth, prev, next := ends()
	ink := s.Palette.Background
	if t.Dark {
		ink = s.Palette.Text
	}
	arrow := func(name, glyph string, off func() bool, fn func()) {
		b := round(name, glyph, t.Space(11)).Disabled(off)
		bHot := kit.Hover(b)
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return ink.Alpha(0.12 + 0.12*unit(bHot.Get())) }, ui.Snappy).Get), s.TextColor(ink))
		b.OnClick(fn)
	}
	ui.Show(func() bool { return shown.Get() >= 0 }, func() {
		ui.Overlay(func() {
			scrim := ui.Column().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Justify(s.Center), s.Align(s.Center), s.Gap(t.Space(3)), s.Padding(t.Space(4))).Modal().Role(ui.RoleDialog).Label(label)
			scrim.OverlayShortcut(0, ui.KeyEscape, func() { set(-1, sound.Close, "closed") })
			scrim.OverlayShortcut(0, prev, func() {
				if v := shown.Peek(); v > 0 {
					set(v-1, sound.Swipe, "shown")
				}
			})
			scrim.OverlayShortcut(0, next, func() {
				if v := shown.Peek(); v < last {
					set(v+1, sound.Swipe, "shown")
				}
			})
			kit.Arrive(scrim.Style(s.Background(kit.Shade(0.88))), s.Transform{}, 0).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
					arrow(o.Close, "x", func() bool { return false }, func() { set(-1, sound.Close, "closed") })
				})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					arrow(o.Back, back, func() bool { return shown.Get() == 0 }, func() {
						if v := shown.Peek(); v > 0 {
							set(v-1, sound.Swipe, "shown")
						}
					})
					ui.Box().Style(s.Grow(1), s.MaxWidth(t.Space(140))).Children(func() {
						// Slide 的内容随 shown 重建，读数取 Peek 就够，别再挂一层订阅。
						kit.Slide(shown, func() {
							ui.Image(images[shown.Peek()]).Style(s.Width(s.Fill), s.AspectRatio(1.4)).Label(fmt.Sprintf(o.Item, shown.Peek()+1))
						})
					})
					arrow(o.Forth, forth, func() bool { return shown.Get() == last }, func() {
						if v := shown.Peek(); v < last {
							set(v+1, sound.Swipe, "shown")
						}
					})
				})
			})
		})
	})
	return root
}
