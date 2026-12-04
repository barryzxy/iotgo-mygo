package theme

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 浮起材质给卡片外投影，平面材质只留内缘，靠描边分层。
func TestMaterialFlatDropsShadow(t *testing.T) {
	defer Use(Default())
	if err := Use(Default()); err != nil {
		t.Fatal(err)
	}
	dropCount := func(c *ui.Context) (drop, inset int) {
		for _, s := range ShadowsOf(c, LayerCard) {
			if s.Inset {
				inset++
			} else {
				drop++
			}
		}
		return
	}
	// 默认浮起：浅色卡片有一条外投影。
	ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(ui.LightTheme())
		if drop, _ := dropCount(c); drop == 0 {
			t.Error("浮起材质应有外投影")
		}
		ui.Box(c)
	}, 40, 40, ui.TesterOptions{Now: time.Unix(0, 0)}).Frame()

	lang := Current()
	lang.Effects.Material = MaterialFlat
	if err := Use(lang); err != nil {
		t.Fatal(err)
	}
	ui.NewTesterWith(func(c *ui.Context) {
		c.SetTheme(ui.LightTheme())
		if !IsFlat() {
			t.Error("IsFlat 应为真")
		}
		drop, inset := dropCount(c)
		if drop != 0 {
			t.Errorf("平面材质不应有外投影，得到 %d 条", drop)
		}
		if inset == 0 {
			t.Error("平面材质仍应保留内缘")
		}
		ui.Box(c)
	}, 40, 40, ui.TesterOptions{Now: time.Unix(0, 0)}).Frame()
}
