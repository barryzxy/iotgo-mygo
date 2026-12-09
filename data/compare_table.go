package data

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Feature 是名称及各方案是否具备 Has。
type Feature struct {
	Name string
	Has  []bool
}

// CompareTableOptions 用于配置 CompareTable。
type CompareTableOptions struct {
	// Yes 与 No 命名勾选标记文案。
	Yes, No string
}

// CompareTable 跨方案对比特性；勾选勾画入场。
func CompareTable(label string, plans []string, features []Feature, o CompareTableOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(plans) == 0 || len(features) == 0 {
		panic(fmt.Sprintf("data: CompareTable %q needs plans and features", label))
	}
	unique("CompareTable", label, plans)
	for _, f := range features {
		if f.Name == "" || len(f.Has) != len(plans) {
			panic(fmt.Sprintf("data: CompareTable %q features need names and a value per plan", label))
		}
	}
	def(&o.Yes, "Included")
	def(&o.No, "Not included")
	t := ui.Untrack(c.Theme)
	cols := []Column{{Title: label}}
	for _, p := range plans {
		cols = append(cols, Column{Title: p, Width: t.Space(24)})
	}
	root := frame(label)
	root.Children(func() {
		head(root, "CompareTable", cols, nil, nil, nil)
		for r, f := range features {
			line(hovered(nil), cols, nil, func(col int) {
				if col == 0 {
					ui.Text(f.Name)
					return
				}
				if !f.Has[col-1] {
					ui.Icon(icon.Must("minus")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted)).Label(o.No)
					return
				}
				mark := ui.Box().Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Role(ui.RoleImage).Label(o.Yes)
				// 关键帧在值上而非元素：勾号随值推进自绘，
				// 按单元格错峰。
				k := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 400 * time.Millisecond, Value: 1, Ease: ui.EaseOut}},
					ui.KeyframeOptions{Delay: time.Duration(r*len(plans)+col) * 40 * time.Millisecond})
				mark.Draw(func(p *ui.Painter, b ui.Rect) {
					var tick ui.Path
					tick.MoveTo(b.X+b.W*0.2, b.Y+b.H*0.55).LineTo(b.X+b.W*0.42, b.Y+b.H*0.75).LineTo(b.X+b.W*0.8, b.Y+b.H*0.3)
					p.StrokePath(tick.Trim(0, k.Peek()), t.Space(0.5), s.Palette.Success)
				})
				// 绘制仅在被要求时重画：勾号经 effect 跟关键帧，
				// 随值移动重绘标记。
				ui.Effect(func() { k.Get(); mark.Repaint() })
			}).Key(r)
		}
	})
	return root
}
