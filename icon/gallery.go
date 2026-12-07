package icon

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// Gallery 画一组内置 Lucide 图标，每个带图标名做无障碍名与 tooltip。
	//
	// icon.Names 有近两千个，全画会把卡片撑爆；按固定步长抽样几十个才像示例。
)

func Gallery() ui.Element {
	names := Names()
	step := 1
	if len(names) > 40 {
		step = len(names) / 40
	}
	row := ui.Row().Style(s.Wrap(true), s.Gap(10), s.Align(s.Center))
	row.Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i := 0; i < len(names); i += step {
			// names 来自 Names()，Must 取得到；名做无障碍名，省掉方块歧义。
			ui.Icon(Must(names[i])).Style(s.Width(20), s.Height(20)).Label(names[i]).Tooltip(names[i])
		}
	})
	return row
}
