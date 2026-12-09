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
	t := ui.Untrack(c.Theme)
	root := ui.Box()
	openSig := hostOpen(root, open)
	// 当前这张跟宿主的 *at 走：视图只装配一次，装配时读一遍就会把第一张焊死，
	// 所以照 hostOpen 的办法把它镜像成信号，图、说明与两侧箭头都读这个信号。
	shown := hostInt(root, at)
	last := len(images) - 1
	back, forth := "chevron-left", "chevron-right"
	prev, next := ui.KeyLeft, ui.KeyRight
	if ui.Untrack(c.Direction) == ui.RightToLeft {
		back, forth, prev, next = forth, back, next, prev
	}
	ink := lighter(s.Palette.Text, s.Palette.Background)
	turn := func(to int) {
		if !valid(to, len(images)) {
			return
		}
		shown.Set(to)
		root.SetChanged()
		sound.Play(sound.Swipe)
		kit.Log("Lightbox", "shown", "index", to)
	}
	shut := func() {
		openSig.Set(false)
		root.SetChanged()
	}
	// off 读在绑定里：走到第一张/最后一张就把那颗箭头灰掉，翻过去再亮回来。
	arrow := func(name, glyph string, off func() bool, fn func()) ui.Element {
		b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(s.Width(t.Space(11)), s.Height(t.Space(11)), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999))).Disabled(off)
		bHot := wireHover(b)
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return ink.Alpha(0.12 + 0.12*unit(bHot.Get())) }, ui.Snappy).Get), s.TextColor(ink)).
			Children(func() { ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
		if fn != nil {
			b.OnClick(fn)
		}
		return b
	}
	ui.Show(openSig, func() {
		ui.Overlay(func() {
			scrim := ui.Column().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Justify(s.Center), s.Align(s.Center), s.Gap(t.Space(3)), s.Padding(theme.InsetCard.Pad())).Modal().Role(ui.RoleDialog).Label(label)
			// 按键归浮层：OnShortcut 只从焦点往上冒，光板上没有可聚焦的落脚点时
			// Escape 与左右就落空；OverlayShortcut 收的是焦点漏掉的键。
			scrim.OverlayShortcut(0, ui.KeyEscape, shut)
			scrim.OverlayShortcut(0, prev, func() {
				turn(shown.Get() - 1)
			})
			scrim.OverlayShortcut(0, next, func() {
				turn(shown.Get() + 1)
			})
			kit.Arrive(scrim.Style(s.Background(kit.Shade(0.88))), s.Transform{}, 0).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
					arrow(o.Close, "x", func() bool { return false }, shut)
				})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					arrow(o.Back, back, func() bool { return shown.Get() == 0 }, func() { turn(shown.Get() - 1) })
					ui.Box().Style(s.Grow(1), s.MaxWidth(t.Space(140))).Children(func() {
						kit.Slide(shown, func() {
							// 内容由 Slide 按 shown 重建，取当下值用 Peek。
							ui.Image(images[shown.Peek()]).Style(s.Width(s.Fill), s.AspectRatio(1.4))
						})
					})
					arrow(o.Forth, forth, func() bool { return shown.Get() == last }, func() { turn(shown.Get() + 1) })
				})
				if captions != nil {
					ui.Text(func() string { return captions[shown.Get()] }).Style(s.TextColor(ink))
				}
			})
		})
	})
	moved(openSig, "Lightbox", nil, nil)
	return root
}
