package theme

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 这一组是目检图，不是断言：设 MM_FRAMES 才写 PNG，没设就跳过，也不比像素——
// 一次字号调整就该让比对红而不说明任何事。画的是这几刀真正改到观感的东西：
// 梯子每层的墨色分明暗、强调淡底的三档升序、同心圆角贴不贴合。

// elevLayers 是要并排比对的几层，从最低到最高，名字与 elevation.go 的档位对齐。
var elevLayers = []struct {
	name  string
	layer Layer
}{
	{"Field", LayerField},
	{"Resting", LayerCard},
	{"Tooltip", LayerTooltip},
	{"Panel", LayerPanel},
	{"Overlay", LayerOverlay},
}

// TestElevationPicture 明暗各一张：同一排面上叠五层，越高的层离底越远；深色那一
// 张不能五层看着一个样——那正是「黑压不出来、组件只好自己写纯黑」的老毛病。
func TestElevationPicture(t *testing.T) {
	dir := os.Getenv("MM_FRAMES")
	if dir == "" {
		t.Skip("set MM_FRAMES to write an elevation picture")
	}
	for _, mode := range []struct {
		name string
		dark bool
	}{{"light", false}, {"dark", true}} {
		tt := uitest.Open(t, func() {
			Apply(Options{Base: Base(mode.dark)})
			ui.Column().Children(func() {
				ui.Box().Style(s.Padding(18)).Children(func() {
					ui.Text("Elevation ladder — " + mode.name)
				})
				row := ui.Row().Style(s.Gap(18), s.Padding(18), s.Align(s.Start))
				row.Children(func() {
					for _, l := range elevLayers {
						tile := ui.Column().Style(
							s.Width(150), s.Height(104), s.Padding(12), s.Gap(4),
							s.Radius(10), s.Background(s.Palette.Surface),
							s.BorderWidth(1), s.BorderColor(s.Palette.Border),
							Cast(l.layer),
						)
						tile.Children(func() {
							ui.Text(l.name)
							ui.Text(dropNote(l.layer, mode.dark))
						})
					}
				})
				// 同心圆角：外角 16、内衬 10，贴边那层就该是 6，两角不打架。
				outer := ui.Column().Style(
					s.Width(360), s.Height(96), s.Padding(10), s.Radius(16),
					s.Margin(18, 0, 0, 18), s.Background(s.Palette.Surface),
					s.BorderWidth(1), s.BorderColor(s.Palette.Border), Cast(LayerCard),
				)
				outer.Children(func() {
					inner := ui.Box().Style(
						s.Width(s.Fill), s.Height(s.Fill), s.Radius(Inner(16, 10)),
						s.BorderWidth(1), s.BorderColor(s.Palette.Border),
					)
					inner.Children(func() { ui.Text("Inner(16, 10) = " + itoa(int(Inner(16, 10)))) })
				})
			})
		}, 900, 280)
		tt.Frame()
		savePicture(t, dir, "theme-elevation-"+mode.name+".png", tt.Image())
	}
}

// TestAccentWashPicture 明暗各一张，画的是当前主题那一支强调色的三档淡底：走的是
// AccentSoft/Hover/Press 那三个 token，也就是库里真正端给组件的那一条路。
func TestAccentWashPicture(t *testing.T) {
	dir := os.Getenv("MM_FRAMES")
	if dir == "" {
		t.Skip("set MM_FRAMES to write an accent wash picture")
	}
	for _, mode := range []struct {
		name string
		dark bool
	}{{"light", false}, {"dark", true}} {
		tt := uitest.Open(t, func() {
			Apply(Options{Base: Base(mode.dark)})
			row := ui.Row().Style(s.Gap(12), s.Padding(20), s.Align(s.Start))
			row.Children(func() {
				washCell("Soft", AccentSoft())
				washCell("Hover", AccentSoftHover())
				washCell("Press", AccentSoftPress())
				// 描边那一格坐在面底上：要看的就只是那一圈线够不够说出「选中」，
				// 垫上淡底反而看不出线到底起了什么用。
				borderCell("Border")
				// 墨水那一格真用 AccentInk 写字，否则这张图判不了对比够不够。
				inkCell("Ink", AccentSoft())
			})
		}, 760, 120)
		tt.Frame()
		savePicture(t, dir, "theme-accents-"+mode.name+".png", tt.Image())
	}
}

// washCell 画一格淡底，文字走主题正文色。
func washCell(label string, bg s.Color) {
	box := ui.Box().Style(s.Width(132), s.Height(40), s.Radius(8), s.Background(bg))
	box.Children(func() {
		inner := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center))
		inner.Children(func() { ui.Text(label) })
	})
}

// borderCell 画「强调态的描边」那一格：面底加 AccentBorder 围一圈。
func borderCell(label string) {
	box := ui.Box().Style(s.Width(132), s.Height(40), s.Radius(8),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(AccentBorder()))
	box.Children(func() {
		inner := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center))
		inner.Children(func() { ui.Text(label) })
	})
}

// inkCell 画「拿强调色写字」那一格，字色就是 AccentInk()。
func inkCell(label string, bg s.Color) {
	box := ui.Box().Style(s.Width(132), s.Height(40), s.Radius(8), s.Background(bg),
		s.TextColor(AccentInk()))
	box.Children(func() {
		inner := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center))
		inner.Children(func() { ui.Text(label) })
	})
}

// dropNote 把一层在当前明暗下的两个数写给眼睛看：最浓外投影的墨与最大的模糊半径。
// 图上不写这两个数，「梯子是不是一级级向上」就只能靠猜。
func dropNote(layer Layer, dark bool) string {
	e := Current().Elevation
	return "blur " + strconv.FormatFloat(float64(maxDropBlur(e, layer, dark)), 'f', 0, 32) +
		" · ink " + strconv.FormatFloat(float64(maxDropInk(e, layer, dark)), 'f', 2, 32)
}

// TestAccentFamiliesPicture 每个色族一张：淡底按各自标定的那支色算出来，用显式色
// 而不用 token——一次装配里装不进八套主题，token 只会全渲染成最后装上的那一支。
func TestAccentFamiliesPicture(t *testing.T) {
	dir := os.Getenv("MM_FRAMES")
	if dir == "" {
		t.Skip("set MM_FRAMES to write accent family pictures")
	}
	families := Accents()
	for _, mode := range []struct {
		name string
		dark bool
	}{{"light", false}, {"dark", true}} {
		for _, fam := range families {
			accent := fam.Color(mode.dark)
			tt := uitest.Open(t, func() {
				Apply(Options{Base: Base(mode.dark)})
				row := ui.Row().Style(s.Gap(12), s.Padding(16), s.Align(s.Start))
				row.Children(func() {
					ui.Box().Style(s.Width(88)).Children(func() { ui.Text(fam.Name) })
					cell := func(label string, share Shares) {
						box := ui.Box().Style(s.Width(120), s.Height(38), s.Radius(8),
							s.Background(accent.Alpha(share.Pick(mode.dark))))
						box.Children(func() { ui.Text(label) })
					}
					cell("Soft", AccentWash)
					cell("Hover", AccentWashHover)
					cell("Press", AccentWashPress)
				})
			}, 520, 90)
			tt.Frame()
			savePicture(t, dir, "theme-wash-"+fam.Name+"-"+mode.name+".png", tt.Image())
		}
	}
}

// savePicture 把一帧写成 PNG，与 flow 包那份同形。
func savePicture(t *testing.T, dir, name string, img image.Image) {
	t.Helper()
	f, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

// itoa 省一次 strconv 导入：图上只有几个个位数。
func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	var buf [4]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[i:])
}
