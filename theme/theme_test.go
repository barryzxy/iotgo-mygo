package theme

import (
	"reflect"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 自定义亮/暗强调色必须可读，且修改副本不能污染原主题或丢失高对比焦点。
func TestWithAccentIsolationAndContrast(t *testing.T) {
	for _, dark := range []bool{false, true} {
		base := ui.LightTheme()
		if dark {
			base = ui.DarkTheme()
		}
		base.Focus.A = 255
		before := *base
		for _, color := range []style.Color{style.RGB(255, 255, 255), style.RGB(0, 0, 0), style.RGB(255, 230, 0), style.RGB(22, 119, 255), style.RGB(128, 0, 128)} {
			got := WithAccent(base, color)
			if !reflect.DeepEqual(*base, before) || got == base || got.Dark != dark || got.Accent != color || got.Focus.A != 255 {
				t.Fatal("主题被污染或用户设置丢失")
			}
			l1, l2 := relativeLuminance(got.Accent), relativeLuminance(got.AccentText)
			contrast := (max(l1, l2) + .05) / (min(l1, l2) + .05)
			if contrast < 4.5 {
				t.Fatalf("强调文字对比不足：%v / %g", color, contrast)
			}
		}
	}
}

// 悬停与按下不得把标签对比吃掉：方向必须朝文字色的对立面走。
// 回归现场：旧写法按主题明暗定向，浅色主题里给 amber、cyan 这类亮强调色时
// 标签是深字，一 hover 底色反而更暗，按钮上的字当场糊掉。
func TestAccentHoverKeepsLabelContrast(t *testing.T) {
	for _, dark := range []bool{false, true} {
		base := ui.LightTheme()
		if dark {
			base = ui.DarkTheme()
		}
		for _, color := range []style.Color{
			style.RGB(243, 173, 32), // 琥珀：浅底下拿到深字
			style.RGB(83, 220, 166), // 青绿
			style.RGB(5, 98, 239),   // 蓝：白字
			style.RGB(255, 255, 255),
			style.RGB(0, 0, 0),
		} {
			got := WithAccent(base, color)
			rest := contrast(got.AccentText, got.Accent)
			hover := contrast(got.AccentText, got.AccentHover)
			if hover < rest-1e-6 {
				t.Fatalf("dark=%v %v 上悬停后对比从 %g 掉到 %g", dark, color, rest, hover)
			}
			if press := contrast(got.AccentText, got.AccentPressed); press < hover-1e-6 {
				t.Fatalf("dark=%v %v 上按下后对比从 %g 掉到 %g", dark, color, hover, press)
			}
		}
	}
}

// 软底状态色必须在明暗两种主题下都读得懂（Success/Warning/Danger/Info）。
// 软底是半透明的，要合成到页底后再量对比度。
func TestPaletteStatusReadable(t *testing.T) {
	for _, dark := range []bool{false, true} {
		var col Colors
		tt := ui.NewTesterWith(func() {
			col = Palette()
			ui.Box()
		}, 40, 40, ui.TesterOptions{Now: time.Unix(0, 0)})
		tt.SetDark(dark)
		tt.Frame()
		for _, s := range []Status{StatusNeutral, StatusSuccess, StatusWarning, StatusDanger, StatusInfo} {
			bg, fg := col.StatusColors(s)
			if c := contrast(fg, bg.Over(col.Background)); c < 4.5 {
				t.Fatalf("dark=%v 状态 %d 前景对比不足：%g", dark, s, c)
			}
		}
	}
}

// 分类色必须按索引循环取用，负索引不得越界 panic。
func TestSeriesColorWraps(t *testing.T) {
	var first, atLen, last, neg style.Color
	tt := ui.NewTesterWith(func() {
		first = SeriesColor(0)
		atLen = SeriesColor(len(seriesPalette))
		last = SeriesColor(len(seriesPalette) - 1)
		neg = SeriesColor(-1)
		ui.Box()
	}, 40, 40, ui.TesterOptions{Now: time.Unix(0, 0)})
	tt.Frame()
	if first != atLen {
		t.Fatal("索引到末尾未回绕到首色")
	}
	if neg != last {
		t.Fatal("负索引未回绕到末色")
	}
}

// shell 主题钩子必须跟随系统明暗和字号，启用强调色不能覆盖高对比度偏好。
func TestForFollowsPreferences(t *testing.T) {
	accent := style.RGB(22, 119, 255)
	var got *ui.Theme
	tt := ui.NewTesterWith(func() {
		ui.Box().DrawOver(func(*ui.Painter, ui.Rect) {
			got = For(Options{Accent: &accent, ThinScrollbars: true})
		})
	}, 240, 120, ui.TesterOptions{Now: time.Unix(0, 0)})
	tt.Frame()
	font := got.FontSize
	tt.SetDark(true)
	tt.SetPreferences(ui.Preferences{TextScale: 1.5, HighContrast: true})
	tt.Frame()
	if !got.Dark || got.FontSize != font*1.5 || got.Accent != accent || got.Focus.A != 255 {
		t.Fatal("用户明暗、字号或高对比度偏好丢失")
	}
	if got.ScrollbarStyle.TrackWidth < got.ScrollbarStyle.ThumbWidth {
		t.Fatal("缩细滑块同时缩坏了命中区")
	}
	tt.SetDark(false)
	tt.Frame()
	if got.Dark || got.Accent != accent {
		t.Fatal("切回亮色后未正确更新主题")
	}
}
