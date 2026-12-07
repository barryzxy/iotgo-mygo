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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Label(label)
	shown, last := *open, len(images)-1
	set := func(to int, cue sound.Cue, event string) {
		*open = to
		root.SetChanged()
		sound.Play(cue)
		kit.Log("Gallery", event, "index", to)
	}
	root.Children(func() {
		for r := 0; r <= last; r += o.Columns {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(r)
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
				for i := r; i < r+o.Columns; i++ {
					c.Key(i)
					if i > last {
						ui.Box().Style(s.Grow(1), s.Basis(0))
						continue
					}
					name := fmt.Sprintf(o.Item, i+1)
					tile := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(s.Grow(1), s.Basis(0), s.AspectRatio(1), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.
						Surface)))
					tile.Children(func() {
						pose := s.Transform{}
						// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
						if tile.Hovered() {
							pose.Scale = 1.06
						}
						// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
						ui.Image(images[i]).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)).AnimatePose(pose, ui.Snappy)
					})
					// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
					kit.Arrive(tile, s.Transform{Y: t.Space(2)}, time.Duration(i)*40*time.Millisecond)
					tile.OnClick(func() {
						set(i, sound.Open, "opened")
					})
				}
			})
		}
	})
	if shown < 0 {
		return root
	}
	back, forth, prev, next := ends()
	ink := s.Palette.Background
	if t.Dark {
		ink = s.Palette.Text
	}
	arrow := func(name, glyph string, off bool) bool {
		b := round(name, glyph, t.Space(11)).Disabled(off)
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Background(b.AnimateColor("plate", ink.Alpha(0.12+0.12*unit(b.Hovered())), ui.Snappy)).TextColor(ink)
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		return b.Clicked()
	}
	ui.Overlay(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		scrim := ui.Column().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Justify(s.Center), s.Align(s.Center), s.Gap(t.Space(3)), s.Padding(t.Space(4))).Modal().Role(ui.RoleDialog).Label(label)
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		kit.Arrive(scrim.Background(kit.Shade(0.88)), s.Transform{}, 0).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
				if arrow(o.Close, "x", false) {
					set(-1, sound.Close, "closed")
				}
			})
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				if arrow(o.Back, back, shown == 0) {
					set(shown-1, sound.Swipe, "shown")
				}
				// TODO(mygo 1.0): .MaxWidth(t.Space(140)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(s.Grow(1), s.MaxWidth(t.Space(140))).Children(func() {
					kit.Slide(shown, func() {
						ui.Image(images[shown]).Style(s.Width(s.Fill), s.AspectRatio(1.4)).Label(fmt.Sprintf(o.Item, shown+1))
					})
				})
				if arrow(o.Forth, forth, shown == last) {
					set(shown+1, sound.Swipe, "shown")
				}
			})
		})
		switch {
		case scrim.OverlayShortcut(0, ui.KeyEscape):
			set(-1, sound.Close, "closed")
		case scrim.OverlayShortcut(0, prev) && shown > 0:
			set(shown-1, sound.Swipe, "shown")
		case scrim.OverlayShortcut(0, next) && shown < last:
			set(shown+1, sound.Swipe, "shown")
		}
	})
	return root
}
