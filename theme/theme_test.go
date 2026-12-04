package theme

import (
	"reflect"
	"testing"
	"time"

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
		for _, color := range []ui.Color{ui.RGB(255, 255, 255), ui.RGB(0, 0, 0), ui.RGB(255, 230, 0), ui.RGB(22, 119, 255), ui.RGB(128, 0, 128)} {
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

// shell 主题钩子必须跟随系统明暗和字号，启用强调色不能覆盖高对比度偏好。
func TestForFollowsPreferences(t *testing.T) {
	accent := ui.RGB(22, 119, 255)
	var got *ui.Theme
	tt := ui.NewTesterWith(func(c *ui.Context) {
		got = For(c, Options{Accent: &accent, ThinScrollbars: true})
		ui.Box(c)
	}, 240, 120, ui.TesterOptions{Now: time.Unix(0, 0)})
	tt.Frame()
	font := got.FontSize
	tt.SetDark(true)
	tt.SetPreferences(ui.Preferences{TextScale: 1.5, HighContrast: true})
	if !got.Dark || got.FontSize != font*1.5 || got.Accent != accent || got.Focus.A != 255 {
		t.Fatal("用户明暗、字号或高对比度偏好丢失")
	}
	if got.ScrollbarStyle.TrackWidth < got.ScrollbarStyle.ThumbWidth {
		t.Fatal("缩细滑块同时缩坏了命中区")
	}
	tt.SetDark(false)
	if got.Dark || got.Accent != accent {
		t.Fatal("切回亮色后未正确更新主题")
	}
}
