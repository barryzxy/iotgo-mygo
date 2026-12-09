package smithchart

import (
	"image"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PictureOptions 控制离屏渲染（PNG 导出与缩略图）。
type PictureOptions struct {
	// Scheme 选用固定印刷调色板。为零则保留主题/默认调色板，
	// 除非 Props.Palette 已设置。
	Scheme Scheme
	// LightPaper 使用白底图表面色与适合印刷/PDF 的深色墨迹。
	LightPaper bool
	// Scale 为每 DIP 的设备像素数；为零则为 1。
	Scale float32
}

// PresetReport 为白纸上学术墨色、2×，供文档使用。
var PresetReport = PictureOptions{Scheme: SchemeAcademic, LightPaper: true, Scale: 2}

// PresetSlide 为白底均衡色相、2×，供投影使用。
var PresetSlide = PictureOptions{Scheme: SchemeBalanced, LightPaper: true, Scale: 2}

// PresetInstrument 为仪器屏配色、白底、2×。
var PresetInstrument = PictureOptions{Scheme: SchemeInstrument, LightPaper: true, Scale: 2}

// exportLightTheme 为 LightPaper 导出渲染所用的面色与墨色。
func exportLightTheme() *ui.Theme {
	return &ui.Theme{
		Surface:   s.Hex("#ffffff"),
		Text:      s.Hex("#1a1a1a"),
		TextMuted: s.Hex("#555555"),
		Border:    s.Hex("#c8c8c8"),
		Accent:    s.Hex("#204099"),
		Warning:   s.Hex("#b86e00"),
		Success:   s.Hex("#2a7a4b"),
		Radius:    4,
	}
}

// PaletteForExport 构建 PictureWithOptions 一帧将使用的调色板。
func PaletteForExport(opt PictureOptions) Palette {
	t := exportLightTheme()
	if !opt.LightPaper {
		t = exportLightTheme() // 仍需主题；调用方可经 Props.Palette 覆盖
	}
	base := DefaultPalette(t)
	var pal Palette
	if opt.Scheme != 0 {
		pal = opt.Scheme.Palette(t).filled(base)
	} else {
		pal = base
	}
	pal = pal.Drawn(t)
	if opt.LightPaper {
		pal.Disk = s.Hex("#ffffff")
		pal.Edge = s.Hex("#2a2a2a").Mix(pal.Disk, 0.15)
		pal.Text = s.Hex("#333333")
		pal.Small = s.Hex("#555555").Alpha(0.9)
	}
	return pal
}

// PreparePictureProps 为导出复制 props：无拾取器，调色板来自选项。
func PreparePictureProps(props Props, opt PictureOptions) Props {
	out := props
	out.OnPick = nil
	if opt.Scheme != 0 || opt.LightPaper || out.Palette == nil {
		pal := PaletteForExport(opt)
		if out.Palette != nil {
			pal = out.Palette.filled(pal)
		}
		out.Palette = &pal
	}
	return out
}

// PictureWithOptions 用导出主题与可选缩放渲染一帧。
func PictureWithOptions(width, height int, props Props, opt PictureOptions) image.Image {
	if width <= 0 {
		width = 320
	}
	if height <= 0 {
		height = width
	}
	scale := opt.Scale
	if scale <= 0 {
		scale = 1
	}
	props = PreparePictureProps(props, opt)
	t := exportLightTheme()
	view := func() {
		c := ui.Current()
		if opt.LightPaper {
			c.SetTheme(t)
		}
		Chart(props)
	}
	if scale == 1 {
		// 1.0 的 NewTester 收 float32 尺寸（Render 仍收 int），int 变量在此显式转换。
		tt := ui.NewTester(view, float32(width), float32(height))
		tt.Frame()
		return tt.Image()
	}
	return ui.Render(view, width, height, scale)
}
