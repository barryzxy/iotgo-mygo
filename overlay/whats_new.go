package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Feature is one page of a WhatsNew.
type Feature struct{ Icon, Title, Text string }

// WhatsNewOptions tune a WhatsNew.
type WhatsNewOptions struct {
	Back, Next, Done string
}

// WhatsNew pages through new features in a modal.
func WhatsNew(title string, features []Feature, page *int, open *bool, o WhatsNewOptions) ui.Element {
	c := ui.Current()
	if title == "" || len(features) == 0 || page == nil || open == nil || !valid(*page, len(features)) {
		panic(fmt.Sprintf("overlay: WhatsNew %q needs features, a page and open", title))
	}
	for _, f := range features {
		if f.Title == "" {
			panic(fmt.Sprintf("overlay: WhatsNew %q features need titles", title))
		}
		icon.Must(f.Icon)
	}
	def(&o.Back, "Back")
	def(&o.Next, "Next")
	def(&o.Done, "Done")
	t := ui.Untrack(c.Theme)
	root := ui.Box()
	// 当前页跟宿主的 *page 走：视图只装配一次，装配时读一遍就会把第一页焊死，
	// 所以照 hostOpen 的办法把它镜像成信号，页签、页名与按钮都读这个信号。
	at := hostInt(root, page)
	last := len(features) - 1
	turn := func(to int) {
		if !valid(to, len(features)) {
			return
		}
		at.Set(to)
		root.SetChanged()
		sound.Play(sound.Swipe)
		kit.Log("WhatsNew", "page", "index", to)
	}
	var openSig *leaving
	openSig = dialog(root, hostOpen(root, open), t.Space(110), dialogOpts{Label: title}, func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.8)))
		kit.Slide(at, func() {
			f := features[at.Get()]
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(2), 0)).Children(func() {
				// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(s.Width(t.Space(12)), s.Height(t.Space(12))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(s.Palette.Accent.Alpha(0.12))).Children(func() {
					ui.Icon(icon.Must(f.Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Accent))
				})
				// TODO(mygo 1.0): .FontSize(t.Rem(1.2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(f.Title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.2)))
				kit.Muted(f.Text)
			})
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Grow(1), s.Gap(t.Space(1.5))).Children(func() {
				for i := range features {
					dot := ui.Box().Key(i)
					// 这一颗亮没亮，读在绑定里：折进装配时算好的那份颜色就不会再变。
					k := ui.AnimateTo(func() float32 { return unit(i == at.Get()) }, ui.Snappy)
					dot.Style(s.Width(func() float32 { return t.Space(2) + k.Get()*t.Space(4) }), s.Height(t.Space(2)), s.Radius(999), s.Background(func() s.Color { return t.Border.Mix(t.Accent, k.Get()) }))
				}
			})
			// 退一页：第一页上不许退，Disabled 读在绑定里，走到第一页就灰掉。
			back := quiet(o.Back)
			back.Disabled(func() bool { return at.Get() == 0 })
			back.OnClick(func() { turn(at.Get() - 1) })
			// 下一步与完成是两颗不同的钮，得随当前页重挂，所以交给 DynamicOn。
			ui.DynamicOn(at.Get, func(shown int) {
				if shown < last {
					primary(o.Next, s.Palette.Accent, s.Palette.AccentText).OnClick(func() { turn(shown + 1) })
					return
				}
				// kit.Click 而不是 .OnClick：库按钮的轻响装在这个槽位上，直接 .OnClick 会顶掉它。
				kit.Click(primary(o.Done, s.Palette.Accent, s.Palette.AccentText), sound.Tap, func() {
					openSig.Choose()
					root.SetChanged()
				})
			})
		})
	})
	// Done 与 dim/Escape 各报一次：前者在上面，后者由底座报。
	moved(openSig.Signal, "WhatsNew", nil, nil)
	return root
}
