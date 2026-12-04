package components

import (
	"image"
	"image/color"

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
	Dark, Light ui.Color
	// Alt 是无障碍名；空时使用 "QR code"。
	Alt string
}

// qrCache 缓存已生成的位图，避免每帧重复编码（编码是 CPU 活且结果只取决于文本）。
type qrCache struct {
	text string
	bmp  *ui.Bitmap
}

// QRCode 把 text 渲染为二维码位图。text 为空时绘制占位框。
//
// 位图按文本缓存在 ui.Local 中，仅当文本变化时重新编码。调用前应 c.Key 给予稳定身份。
func QRCode(c *ui.Context, text string, p QRCodeOptions) ui.Element {
	t := c.Theme()
	size := orDefault(p.Size, 200)
	alt := orDefaultStr(p.Alt, "QR code")
	dark := p.Dark
	if dark == (ui.Color{}) {
		dark = ui.RGB(0, 0, 0)
	}
	light := p.Light
	if light == (ui.Color{}) {
		light = ui.RGB(255, 255, 255)
	}
	box := ui.Box(c).Size(size, size).Radius(t.Radius).Background(light).Label(alt).Clip()
	if text == "" {
		return box
	}
	cache := ui.Local(box, "qr", func() qrCache { return qrCache{} })
	if cache.text != text || cache.bmp == nil {
		cache.bmp = renderQR(text, p, dark, light)
		cache.text = text
	}
	box.Children(func() {
		if cache.bmp != nil {
			ui.Image(c, cache.bmp).Fill()
		}
	})
	return box
}

// renderQR 编码并放大成带留白的位图；编码失败或等级非法返回 nil。
func renderQR(text string, p QRCodeOptions, dark, light ui.Color) *ui.Bitmap {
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
func colorChoice(dark bool, fg, bg ui.Color) color.Color {
	c := bg
	if dark {
		c = fg
	}
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}
