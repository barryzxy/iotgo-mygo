package shop

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"strconv"
	"time"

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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleGroup)
	pick := func(i int, event string) {
		*selected = i
		root.SetChanged()
		sound.Play(sound.Select)
		kit.Log("ProductGallery", event, "index", i)
	}
	var prev, next ui.Element
	root.Children(func() {
		ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Width(s.Fill), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Surface)).Children(func() {
			// Keyed by image: the new one fades over the old.
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(*selected)
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
			ui.Image(images[*selected]).Fit(ui.Cover).Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.AspectRatio(4.0/3)).
				Transition(ui.ElementTransition{Duration: 220 * time.Millisecond, Enter: &ui.Motion{}, Exit: &ui.Motion{}})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.AlignSelf(s.Center), s.Justify(s.SpaceBetween), s.Padding(0, t.Space(2))).Children(func() {
				arrow := func(name, glyph string, off bool) ui.Element {
					b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Size(t.Space(9), t.Space(9)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999))).Disabled(off)
					// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					b.Background(b.AnimateColor("bg", s.Palette.Background.Alpha(0.75+0.25*unit(b.Hovered())), ui.Snappy)).
						Shadow(0, 1, 3, 0, kit.Shade(0.08))
					return b.Children(func() { ui.Icon(icon.Must(glyph)).Size(theme.IconSizePx, theme.IconSizePx) })
				}
				prev = arrow(o.Previous, "chevron-left", *selected == 0)
				next = arrow(o.Next, "chevron-right", *selected == len(images)-1)
			})
			// TODO(mygo 1.0): .Margin(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.AlignSelf(s.End), s.JustifySelf(s.End), s.Margin(t.Space(2))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(s.Palette.Background.Alpha(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(strconv.Itoa(*selected+1)+" / "+strconv.Itoa(len(images))).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999), s.Background(s.Palette.Background.Alpha(0.85))).ContentTransition(ui.ContentTransition{Numeric: true})
			})
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		strip := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(0, 0, t.Space(1), 0)).FocusGroup(ui.Horizontal)
		strip.Children(func() {
			seen := map[*ui.Bitmap]int{}
			for i, image := range images {
				// Keyed by image and repeat, so reorders keep identity.
				c.Key(thumbKey{image, seen[image]})
				seen[image]++
				on := i == *selected
				name := fmt.Sprintf(o.Item, i+1)
				thumb := kit.Press(ui.ButtonBase().Label(name).Size(t.Space(14), t.Space(14)).Style(s.NoShrink(true), s.Radius(t.Radius), s.Overflow(s.Clip)).Checked(on))
				kit.Stagger(strip, thumb, i)
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				thumb.Border(t.Space(0.5), thumb.AnimateColor("border", s.Palette.Border.Alpha(0).Mix(t.Accent, unit(on)), ui.Snappy))
				// Dims the image, so the thumb keeps its arrival fade.
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				dim := thumb.AnimateTo("dim", 0.6+0.4*unit(on || thumb.Hovered()), ui.Snappy)
				thumb.Children(func() {
					// TODO(mygo 1.0): .Opacity(dim) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Opacity(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Image(image).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill), s.Opacity(dim))
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if thumb.Clicked() && !on {
					pick(i, "selected")
				}
			}
		})
	})
	switch {
	case *selected > 0 && prev.Clicked():
		pick(*selected-1, "previous")
	case *selected < len(images)-1 && next.Clicked():
		pick(*selected+1, "next")
	}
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
