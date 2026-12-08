package shell

import (
	"runtime"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// captionSquare 是每颗 Windows 标题栏按钮的边长：不小于 32，也要容得下主题字号。
func captionSquare(t *ui.Theme) float32 { return max(32, t.Rem(2)) }

// captionWidth 是三颗按钮合计要占的宽度，含两颗之间 4 DIP 的间隙。
func captionWidth(t *ui.Theme) float32 { return 3*captionSquare(t) + 2*4 }

// CaptionRoom is the band at the header's end the shell keeps for its own
// minimize, maximize and close, the window's right inset included. Content that
// puts controls in that corner stops short of it; off Windows the native title
// bar holds them and the room is nothing.
//
// 和 Header 一样是一次性读数：宿主拿它算布局，订阅了也没人跟。
func CaptionRoom() float32 {
	if runtime.GOOS != "windows" {
		return 0
	}
	bar := ui.Current().TitleBar()
	return max(8, bar.Peek().Right) + captionWidth(bodyTheme())
}

// captionButtons draws minimize, maximize and close over the header's end.
// Close, not Destroy, so the application still gets to cancel a quit.
func (f *Frame) captionButtons(g chrome, height *ui.Memo[float32]) {
	ui.Row().Key("caption").Style(
		s.Position(s.Absolute), s.Top(0), s.Right(0), s.Height(height), s.Align(s.Center), s.Gap(4),
		s.Padding(6), s.PaddingRight(func() float32 { return max(8, g.bar.Get().Right) }), s.PaddingLeft(0),
	).Children(func() {
		down := f.captionButton(g, constText("Minimize"), constIcon(icon.Must("minus")),
			s.PaddingTop(func() float32 { return g.c.Theme().Rem(0.25) }))
		kit.Click(down, sound.Tap, func() {
			if f.host != nil {
				f.host.Minimize()
			}
		})
		// 一颗按钮担两个状态，所以图标与名字都跟着最大化信号换脸，声音也是 flip 而不是 tap。
		// 图标在体内取好（icon.Must 不便宜），闭包里只做选择。
		square, restore := icon.Must("square"), icon.Must("copy")
		toggle := f.captionButton(g,
			func() string {
				if f.maximized.Get() {
					return "Restore"
				}
				return "Maximize"
			},
			func() *ui.SVG {
				if f.maximized.Get() {
					return restore
				}
				return square
			},
		).MaximizeButton()
		kit.Click(toggle, sound.Toggle, func() {
			if f.host == nil {
				return
			}
			f.host.ToggleMaximize()
			// 原生那侧也可能自己改最大化状态，所以回来后再问一次，而不是直接取反。
			f.maximized.Set(f.host.IsMaximized())
		})
		// 关闭是高危动作：颜色对色盲不友好，所以既留红底也留名字，
		// 悬停与按下的底色走 s.Hover/s.Pressed，不再自己画一层。
		quit := f.captionButton(g, constText("Close"), constIcon(icon.Must("x")),
			s.Hover(s.Background(s.RGB(232, 17, 35)), s.TextColor(s.RGB(255, 255, 255))),
			s.Pressed(s.Background(s.RGB(196, 43, 28)), s.TextColor(s.RGB(255, 255, 255))),
		)
		kit.Click(quit, sound.Close, func() {
			if f.host != nil {
				f.host.Close()
			}
		})
	})
}

// captionButton is one quiet square holding a small glyph. 标签与图标都收成功能，
// 好让「最大化/还原」那一颗跟着信号换脸。边长、字形与圆角走 memo：它们要跟着主题
// 字号变，而这里是体内装配，直接读主题会被 Untracked 守卫报红。extra 与默认外观写
// 在同一次 Style 里，同名的 s.Hover 后者盖前者，两颗状态属性也各自合并。
func (f *Frame) captionButton(g chrome, label func() string, face func() *ui.SVG, extra ...s.Attr) ui.Element {
	square := ui.NewMemo(func() float32 { return captionSquare(g.c.Theme()) })
	glyph := ui.NewMemo(func() float32 { return g.c.Theme().Rem(0.875) })
	corner := ui.NewMemo(func() float32 { return g.c.Theme().Radius })
	b := kit.Press(ui.ButtonBase().Label(label).Tooltip(label).Style(
		s.Width(square), s.Height(square), s.Align(s.Center), s.Justify(s.Center), s.Radius(corner),
		s.Background(s.Palette.SurfaceHover.Alpha(0)),
		s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy})))
	b.Style(extra...)
	b.Children(func() { ui.Icon(face).Style(s.Width(glyph), s.Height(glyph)) })
	return b
}

// constText 与 constIcon 把不会变的标签、图标包成函数，让它们和会换脸的那颗共用一个签名。
func constText(v string) func() string   { return func() string { return v } }
func constIcon(v *ui.SVG) func() *ui.SVG { return func() *ui.SVG { return v } }
