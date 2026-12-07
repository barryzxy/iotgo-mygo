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
	openSig := hostOpen(root, open)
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
		openSig.Set(false)
		root.SetChanged()
	}
	arrow := func(name, glyph string, off bool, fn func()) ui.Element {
		b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(s.Width(t.Space(11)), s.Height(t.Space(11)), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999))).Disabled(off)
		bHot := wireHover(b)
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return ink.Alpha(0.12 + 0.12*unit(bHot.Get())) }, ui.Snappy).Get), s.TextColor(ink)).
			Children(func() { ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
		if !off && fn != nil {
			b.OnClick(fn)
		}
		return b
	}
	ui.Show(openSig, func() {
		ui.Overlay(func() {
			scrim := ui.Column().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Justify(s.Center), s.Align(s.Center), s.Gap(t.Space(3)), s.Padding(theme.InsetCard.Pad())).Modal().Role(ui.RoleDialog).Label(label)
			scrim.OnShortcut(0, ui.KeyEscape, shut)
			scrim.OnShortcut(0, prev, func() {
				if shown > 0 {
					turn(shown - 1)
				}
			})
			scrim.OnShortcut(0, next, func() {
				if shown < last {
					turn(shown + 1)
				}
			})
			kit.Arrive(scrim.Style(s.Background(kit.Shade(0.88))), s.Transform{}, 0).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
					arrow(o.Close, "x", false, shut)
				})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					arrow(o.Back, back, shown == 0, func() { turn(shown - 1) })
					ui.Box().Style(s.Grow(1), s.MaxWidth(t.Space(140))).Children(func() {
						kit.Slide(shown, func() {
							ui.Image(images[shown]).Style(s.Width(s.Fill), s.AspectRatio(1.4))
						})
					})
					arrow(o.Forth, forth, shown == last, func() { turn(shown + 1) })
				})
				if captions != nil {
					ui.Text(captions[shown]).Style(s.TextColor(ink))
				}
			})
		})
	})
	moved(openSig, "Lightbox", nil, nil)
	return root
}
