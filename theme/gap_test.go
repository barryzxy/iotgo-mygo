package theme

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// 块间距必须是 Space 的倍数，而且要写成一档常量：宿主把它写成 12 这样的死数，
// 密度一收放页面就与控件脱节，回到「每页各写各的」那个起点。
func TestBlockGapIsASpaceMultiple(t *testing.T) {
	defer Use(Default())
	controlFrame(t, func(c *ui.Context) {
		if got, want := BlockGap(c), c.Theme().Space(blockGapUnits); got != want {
			t.Errorf("BlockGap = %v，want %v", got, want)
		}
	})
}

// 块缝要比控件缝松：段与段是「一屏里的几段」，控件缝是两个按钮之间。两者一旦
// 同档，页面分段的层次就没了，BlockStack 的默认值也就没意义。
func TestBlockGapIsLooserThanControlGap(t *testing.T) {
	defer Use(Default())
	controlFrame(t, func(c *ui.Context) {
		if BlockGap(c) <= ControlGap(c) {
			t.Errorf("BlockGap %v 应大于 ControlGap %v", BlockGap(c), ControlGap(c))
		}
	})
}

// 密度加倍，块间距一起加倍：换 Spacing 时页面不该原地不动，否则收放只收到控件上。
func TestBlockGapFollowsSpacing(t *testing.T) {
	defer Use(Default())
	controlFrame(t, func(c *ui.Context) {
		wide := *c.Theme()
		wide.Spacing = 8
		c.SetTheme(&wide)
		if got, want := BlockGap(c), Space(c, blockGapUnits); got != want {
			t.Errorf("Spacing=8 时 BlockGap = %v，want %v", got, want)
		}
	})
}
