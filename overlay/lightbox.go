package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LightboxOptions tune a Lightbox.
type LightboxOptions struct {
	Back, Forth, Close string
}

// Lightbox shows images over a dark backdrop with arrows.
func Lightbox(label string, images []*ui.Bitmap, captions []string, at *int, open *bool, o LightboxOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(images) == 0 || at == nil || open == nil || !valid(*at, len(images)) || (captions != nil && len(captions) != len(images)) {
		panic(fmt.Sprintf("overlay: Lightbox %q needs images, a caption each or none, a shown one and open", label))
	}
	for _, img := range images {
		if img == nil {
			panic(fmt.Sprintf("overlay: Lightbox %q images must not be nil", label))
		}
	}
	def(&o.Back, "Previous")
	def(&o.Forth, "Next")
	def(&o.Close, "Close")
	t := c.Theme()
	root := ui.Box()
	shown, last := *at, len(images)-1
	back, forth := "chevron-left", "chevron-right"
	prev, next := ui.KeyLeft, ui.KeyRight
	if c.Direction() == ui.RightToLeft {
		back, forth, prev, next = forth, back, next, prev
	}
	ink := lighter(s.Palette.Text, s.Palette.Background)
	turn := func(to int) {
		*at = to
		root.SetChanged()
		sound.Play(sound.Swipe)
		kit.Log("Lightbox", "shown", "index", to)
	}
	shut := func() {
		*open = false
		root.SetChanged()
	}
	arrow := func(name, glyph string, off bool) bool {
		b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(s.Width(t.Space(11)), s.Height(t.Space(11))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999))).Disabled(off)
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return ink.Alpha(0.12 + 0.12*unit(b.Hovered())) }, ui.Snappy).Get)).Style(s.TextColor(ink)).
			Children(func() { ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		return b.Clicked()
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if *open {
		ui.Overlay(func() {
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			scrim := ui.Column().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Justify(s.Center), s.Align(s.Center), s.Gap(t.Space(3)), s.Padding(theme.InsetCard.Pad())).Modal().Role(ui.RoleDialog).Label(label)
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			kit.Arrive(scrim.Style(s.Background(kit.Shade(0.88))), s.Transform{}, 0).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
					if arrow(o.Close, "x", false) {
						shut()
					}
				})
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					if arrow(o.Back, back, shown == 0) {
						turn(shown - 1)
					}
					// TODO(mygo 1.0): .MaxWidth(t.Space(140)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Style(s.Grow(1), s.MaxWidth(t.Space(140))).Children(func() {
						kit.Slide(shown, func() {
							ui.Image(images[shown]).Style(s.Width(s.Fill), s.AspectRatio(1.4))
						})
					})
					if arrow(o.Forth, forth, shown == last) {
						turn(shown + 1)
					}
				})
				if captions != nil {
					ui.Text(captions[shown]).Style(s.TextColor(ink)).ContentTransition(ui.ContentTransition{})
				}
			})
			switch {
			case scrim.OverlayShortcut(0, ui.KeyEscape):
				shut()
			case scrim.OverlayShortcut(0, prev) && shown > 0:
				turn(shown - 1)
			case scrim.OverlayShortcut(0, next) && shown < last:
				turn(shown + 1)
			}
		})
	}
	moved(root, *open, "Lightbox")
	return root
}
