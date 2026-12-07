package media

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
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
	t := c.Theme()
	ink := s.Palette.Background
	if t.Dark {
		ink = s.Palette.Text
	}
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Label(label)
	shown := *picked
	return root.Children(func() {
		for r := 0; r < len(items); r += o.Columns {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(r)
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
				for i := r; i < r+o.Columns; i++ {
					c.Key(i)
					if i >= len(items) {
						ui.Box().Style(s.Grow(1), s.Basis(0))
						continue
					}
					it := items[i]
					kind, glyph, note := o.Photo, "image", o.Photo
					if it.Length > 0 {
						kind, glyph, note = o.Clip, "video", clock(it.Length)
					}
					ring := s.Palette.Accent.Alpha(unit(i == shown))
					tile := kit.Press(ui.ButtonBase().Label(it.Name+", "+kind).Tooltip(it.Name).Style(s.Grow(1), s.Basis(0), s.AspectRatio(1), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.
						Surface)))
					// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					tile.Checked(i == shown).Border(t.Space(0.5), tile.AnimateColor("ring", ring, ui.Snappy))
					// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
					kit.Arrive(tile, s.Transform{Y: t.Space(2)}, time.Duration(i)*40*time.Millisecond)
					tile.Children(func() {
						ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Rows(s.Tracks(s.Fr(1))), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
							pose := s.Transform{}
							// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
							if tile.Hovered() {
								pose.Scale = 1.06
							}
							// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
							ui.Image(it.Image).Fit(ui.Cover).Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.Height(s.Fill)).AnimatePose(pose, ui.Snappy)
							// TODO(mygo 1.0): .Margin(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Row().Style(s.ColumnStart(1), s.RowStart(1), s.AlignSelf(s.Start), s.JustifySelf(s.Start), s.Margin(t.Space(2)), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999), s.Background(kit.Shade(0.6)), s.TextColor(ink)).Children(func() {
								ui.Icon(icon.Must(glyph)).Size(theme.IconSizePx, theme.IconSizePx)
								// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Numeric(note).Style(s.FontSize(t.Rem(0.75)))
							})
						})
					})
					// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
					if tile.Clicked() && i != *picked {
						*picked = i
						root.SetChanged()
						sound.Play(sound.Tap)
						kit.Log("MediaGrid", "picked", "index", i)
					}
				}
			})
		}
	})
}
