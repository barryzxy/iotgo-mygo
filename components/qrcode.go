package components

import (
	"image"
	"image/color"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"rsc.io/qr"
)

// QRCodeOptions 配置二维码。
type QRCodeOptions struct {
	// Size 是渲染边长（DIP）；0 使用默认 200。
	Size float32
	// Level 是纠错等级；留空默认 "M"。可选 "L" "M" "Q" "H"。
	Level string
	// Margin 是四周留白模块数（放大比例内的白边）；0 使用默认 2。
	Margin int
	// Dark/Light 是前景/背景色；零值时分别回退到黑/白。
	Dark, Light s.Color
	// Alt 是无障碍名；空时使用 "QR code"。
	Alt string
}

// QRCode 把 text 渲染为二维码位图。text 为空时绘制占位框。
//
// 编码就地做一次：1.0 的视图不再每帧重跑，也就没有「每帧重编码」要躲，
// 原来那份 ui.Local 缓存成了第二个真相，反而不如没有。要让二维码跟着文本变，
// 把 QRCode 放进 ui.Dynamic——文本一变，它整个重建，顺带重新编码。
//
// 调用前应给元素 .Key——身份落在返回的 box 上。
func QRCode(text string, p QRCodeOptions) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	size := orDefault(p.Size, 200)
	alt := orDefaultStr(p.Alt, "QR code")
	dark := p.Dark
	if dark == (s.Color{}) {
		dark = s.RGB(0, 0, 0)
	}
	light := p.Light
	if light == (s.Color{}) {
		light = s.RGB(255, 255, 255)
	}
	box := ui.Box().Style(s.Width(size), s.Height(size), s.Radius(t.Radius), s.Background(light), s.Overflow(s.Clip)).Label(alt)
	if text == "" {
		return box
	}
	// 编码失败（文本过长、等级非法）时留一个空的浅色方块：位图是 nil 就什么都不画。
	if bmp := renderQR(text, p, dark, light); bmp != nil {
		box.Children(func() {
			ui.Image(bmp).Style(s.Width(s.Fill), s.Height(s.Fill))
		})
	}
	return box
}

// renderQR 编码并放大成带留白的位图；编码失败或等级非法返回 nil。
func renderQR(text string, p QRCodeOptions, dark, light s.Color) *ui.Bitmap {
	level := qr.M
	switch p.Level {
	case "L":
		level = qr.L
	case "Q":
		level = qr.Q
	case "H":
		level = qr.H
	}
	code, err := qr.Encode(text, level)
	if err != nil {
		return nil
	}
	modules := code.Size
	margin := p.Margin
	if margin < 0 {
		margin = 0
	}
	// 每模块 4px，足够清晰又不至于过大；含四周留白。
	const scale = 4
	side := (modules + 2*margin) * scale
	img := image.NewNRGBA(image.Rect(0, 0, side, side))
	for y := 0; y < side; y++ {
		for x := 0; x < side; x++ {
			mx := x/scale - margin
			my := y/scale - margin
			on := mx >= 0 && my >= 0 && mx < modules && my < modules && code.Black(mx, my)
			img.Set(x, y, colorChoice(on, dark, light))
		}
	}
	return ui.NewBitmap(img)
}

// colorChoice 把前景/背景的 ui.Color 转成标准 color.Color 填给 image。
func colorChoice(dark bool, fg, bg s.Color) color.Color {
	c := bg
	if dark {
		c = fg
	}
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}
