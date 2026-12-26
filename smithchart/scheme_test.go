package smithchart

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// schemePalette 方案经主题填满后 Chart 实际绘制的 Palette；
// 五角色方案保留窗体面、rim 与数字色。主题属帧，不随 Palette 传出。
func schemePalette(t *testing.T, s Scheme, dark bool) Palette {
	t.Helper()
	th := ui.LightTheme()
	if dark {
		th = ui.DarkTheme()
	}
	got := s.Palette(th).Drawn(th)
	if got.Disk.A == 0 {
		t.Fatal("the theme has no face to read a scheme against")
	}
	return got
}

// TestASchemeNamesItsFiveRolesAndLeavesTheFaceAlone 方案仅五色角色：
// 扫迹、导纳网、参考环与标记；面、rim、数字仍用主题，深浅窗通用。
func TestASchemeNamesItsFiveRolesAndLeavesTheFaceAlone(t *testing.T) {
	plain := schemePalette(t, Scheme(0), false)
	for _, sch := range Schemes() {
		got := schemePalette(t, sch, false)
		for _, w := range []struct {
			what string
			got  s.Color
			want s.Color
		}{
			{"the disk's face", got.Disk, plain.Disk},
			{"the edge", got.Edge, plain.Edge},
			{"the rim's scale", got.Tick, plain.Tick},
			{"the ring figures", got.Text, plain.Text},
			{"the rim's figures", got.Small, plain.Small},
			{"the standing wave", got.Wave, plain.Wave},
		} {
			if w.got != w.want {
				t.Errorf("%v colours %s as %v, want the theme's %v", sch, w.what, w.got, w.want)
			}
		}
		if got.Trace.A == 0 || got.Admittance.A == 0 || got.VSWR.A == 0 ||
			got.Quality.A == 0 || got.Mark.A == 0 {
			t.Errorf("%v left a role without ink: %+v", sch, got)
		}
		// 第二网应更细，四方案皆如此承诺。
		if got.AdmittanceWidth >= got.RingWidth {
			t.Errorf("%v strokes the second net %v against the first at %v, want it finer",
				sch, got.AdmittanceWidth, got.RingWidth)
		}
		// 网格为测量色相弱混入面，非第六主色。
		if got.Ring == got.Trace {
			t.Errorf("%v draws its grid as strongly as the measurement over it", sch)
		}
		if got.VSWRStyle != StyleDashed {
			t.Errorf("%v strokes the standing-wave ring %v, want the reference line's own", sch, got.VSWRStyle)
		}
	}
	// 各方案两种线型：单色只靠线型分层。
	for _, tc := range []struct {
		s              Scheme
		admit, quality Style
	}{
		{SchemeInstrument, StyleSolid, StyleDashDot},
		{SchemeBalanced, StyleSolid, StyleDashDot},
		{SchemeAcademic, StyleSolid, StyleDashDot},
		{SchemeMono, StyleLongDash, StyleDotted},
	} {
		got := schemePalette(t, tc.s, false)
		if got.AdmittanceStyle != tc.admit || got.QualityStyle != tc.quality {
			t.Errorf("%v lays its second net %v and its Q arcs %v, want %v and %v",
				tc.s, got.AdmittanceStyle, got.QualityStyle, tc.admit, tc.quality)
		}
	}
	// 未知方案等同未选，旧索引不致 panic。
	if got := schemePalette(t, Scheme(99), false); got != plain {
		t.Errorf("an unknown scheme reached the chart as %+v, want the theme's own %+v", got, plain)
	}
}

// TestASchemeReadsOnADarkFace 四方案最深色须在近黑面上可辨；色相保留，仅强度随窗变。
func TestASchemeReadsOnADarkFace(t *testing.T) {
	for _, sch := range Schemes() {
		light, dark := schemePalette(t, sch, false), schemePalette(t, sch, true)
		if relativeLuminance(dark.Trace) <= relativeLuminance(light.Trace) {
			t.Errorf("%v's line on a dark face is %v, no lighter than the %v a printed chart is drawn with",
				sch, dark.Trace, light.Trace)
		}
		if dark.Trace == dark.Disk || dark.Admittance == dark.Disk {
			t.Errorf("%v on a dark face paints a line the colour of the disk: %+v", sch, dark)
		}
		// 深浅窗仍为同一方案：第二网更细，参考环仍虚线。
		if dark.AdmittanceWidth >= dark.RingWidth || dark.VSWRStyle != StyleDashed {
			t.Errorf("%v changes its lines rather than its lightness under a dark face: %+v", sch, dark)
		}
	}
}

// TestStylesReachThePaintedLines 线型须体现在像素：虚线即少墨，不能只改结构体。
func TestStylesReachThePaintedLines(t *testing.T) {
	count := func(style Style) int {
		pal := flatPalette()
		pal.QualityStyle = style
		tt, _, _ := chartTester(t, 320, 320, Props{
			Palette: &pal,
			Grid:    Grid{Density: DensityOff},
			Labels:  Labels{Quality: true},
		})
		return painted(tt.Image(), 0, 0, 320, 320, pal.Quality)
	}
	whole, dashed, dotted := count(StyleSolid), count(StyleDashDot), count(StyleDotted)
	if whole == 0 {
		t.Fatal("nothing drew the Q arcs at all, so no style has anything to break")
	}
	if dashed >= whole || dotted >= dashed {
		t.Errorf("solid, dash-dot and dotted arcs painted %d, %d and %d pixels, want each fainter than the last",
			whole, dashed, dotted)
	}
	// 第二网可同时靠细线与虚线减墨。
	nets := func(width float32, style Style) int {
		pal := flatPalette()
		pal.AdmittanceWidth = width
		pal.AdmittanceStyle = style
		tt, _, _ := chartTester(t, 320, 320, Props{
			Palette: &pal,
			Grid:    Grid{Density: DensityOff, Admittance: true, AdmittanceDensity: DensityCoarse},
		})
		return painted(tt.Image(), 0, 0, 320, 320, pal.Admittance)
	}
	full := nets(0, StyleSolid)
	if fine := nets(1, StyleSolid); fine >= full {
		t.Errorf("a second net stroked at 1 DIP painted %d pixels against %d at the first's width", fine, full)
	}
	if broken := nets(0, StyleDashed); broken >= full {
		t.Errorf("a second net broken along itself painted %d pixels against %d whole", broken, full)
	}
}
