package color

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PaletteOptions tune a Palette.
type PaletteOptions struct {
	// Steps counts shades from light to dark; 9 when zero.
	Steps int
}

// Palette shows shades of base's hue; the series grows in as it appears.
func Palette(base s.Color, o PaletteOptions) ui.Element {
	c := ui.Current()
	if o.Steps == 0 {
		o.Steps = 9
	}
	if o.Steps < 2 || o.Steps > 20 {
		panic(fmt.Sprintf("color: Palette needs 2 to 20 steps, not %d", o.Steps))
	}
	t := ui.Untrack(c.Theme)
	_, ch, h := oklch(base)
	// 入场挂在整排上：s.Enter 要父级上一帧已经布局过，而重建时父级才是老节点，
	// 逐格的 kit.Arrive 会永远落在静止位——错峰出场只在这种重建里存在，也就等于没有。
	// 所以整排出现时一起长大，错峰留给以后真有稳定父级的列表。
	row := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1)))
	return kit.Arrive(row, s.Transform{Scale: 0.6}, 0).Role(ui.RoleList).Label(hexOf(base)).Children(func() {
		for i := range o.Steps {
			l := 0.95 - 0.7*float64(i)/float64(o.Steps-1)
			shade := s.Oklch(float32(l), float32(ch), float32(h)).SRGB()
			swatch(shade, t.Space(9), t.Space(12)).Key(i)
		}
	})
}
