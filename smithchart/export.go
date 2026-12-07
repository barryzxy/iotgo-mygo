package smithchart

import (
	"image"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PictureOptions controls off-screen renders for PNG export and thumbnails.
type PictureOptions struct {
	// Scheme picks a fixed printed palette. Zero keeps the theme/default palette
	// unless Props.Palette is already set.
	Scheme Scheme
	// LightPaper uses a white chart face and dark ink suited to print/PDF.
	LightPaper bool
	// Scale is device pixels per DIP; zero means 1.
	Scale float32
}

// PresetReport is academic ink on white paper at 2× for documents.
var PresetReport = PictureOptions{Scheme: SchemeAcademic, LightPaper: true, Scale: 2}

// PresetSlide is balanced hues on white at 2× for projection.
var PresetSlide = PictureOptions{Scheme: SchemeBalanced, LightPaper: true, Scale: 2}

// PresetInstrument is the instrument-screen scheme on white at 2×.
var PresetInstrument = PictureOptions{Scheme: SchemeInstrument, LightPaper: true, Scale: 2}

// exportLightTheme is the face and ink export renders use when LightPaper is on.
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

// PaletteForExport builds the palette a PictureWithOptions frame will paint with.
func PaletteForExport(opt PictureOptions) Palette {
	t := exportLightTheme()
	if !opt.LightPaper {
		t = exportLightTheme() // still need a theme; caller may override via Props.Palette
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

// PreparePictureProps copies props for export: no picker, palette from options.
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

// PictureWithOptions renders one frame with export theme and optional scale.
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
