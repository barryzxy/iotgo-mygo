package data

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ColumnMapperOptions 用于配置 ColumnMapper。
type ColumnMapperOptions struct {
	// Skip 命名未映射列的文案。
	Skip string
	// Map 命名列菜单；参数为列名。
	Map string
}

// ColumnMapper 把源列映射到字段；"" 跳过该列。
func ColumnMapper(label string, sources, fields []string, mapping *[]string, o ColumnMapperOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(sources) == 0 || len(fields) == 0 || mapping == nil || len(*mapping) != len(sources) {
		panic(fmt.Sprintf("data: ColumnMapper %q needs sources, fields and a mapping per source", label))
	}
	unique("ColumnMapper", label, sources)
	unique("ColumnMapper", label, fields)
	def(&o.Skip, "Skip")
	def(&o.Map, "Map %s")
	if slices.Contains(fields, o.Skip) {
		panic(fmt.Sprintf("data: ColumnMapper %q fields cannot include %q", label, o.Skip))
	}
	for _, m := range *mapping {
		if m != "" && !slices.Contains(fields, m) {
			panic(fmt.Sprintf("data: ColumnMapper %q maps to %q, not a field", label, m))
		}
	}
	t := ui.Untrack(c.Theme)
	options := append([]string{o.Skip}, fields...)
	// 映射住在宿主的切片里，而行只装配一轮：track 把它与信号双向镜像，
	// 下面的箭头才有可跟的读数（件外的写入靠每帧轮询进信号）。
	maps := track(mapping)
	root := frame(label).Dividers(s.Rule{Width: 1, Color: s.Palette.Border})
	return root.Children(func() {
		for i, src := range sources {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad())).Children(func() {
				ui.Text(src).Style(s.Grow(1), s.SingleLine(true))
				arrow := ui.Icon(icon.Must("arrow-right")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
				// 箭头在绘制期现问映射，视图建好后改的映射仍会把它刷成 accent：
				// 直接读宿主那个切片只能算到装配那一刻，补间便永远停在初值。
				arrow.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Accent, unit(maps.Get()[i] != "")) }, ui.Snappy).Get))
				pick := (*mapping)[i]
				if pick == "" {
					pick = o.Skip
				}
				// 下拉的脸读的是 pick 这个局部变量：宿主从别处换 mapping 时 track 会把切片
				// 灌进 maps，但 pick 停在装配那一刻，箭头已经变色、trigger 却仍显旧字。
				// 让 pick 跟着 maps 走，ptrString 的 EveryTick 才推得动 choice 内部信号。
				ui.Watch(func() string {
					if m := maps.Get()[i]; m != "" {
						return m
					}
					return o.Skip
				}, func(v, _ string) { pick = v })
				// 箭头跟写入的映射；选中报告选择，
				// 同步写的指针在 handler 后一 tick 落地。
				choice.Select(fmt.Sprintf(o.Map, src), choice.SelectOptions[string]{Items: options, Selected: &pick, Changed: func(v string) {
					if v == o.Skip {
						v = ""
					}
					(*mapping)[i] = v
					root.SetChanged()
					n := 0
					for _, m := range *mapping {
						if m != "" {
							n++
						}
					}
					kit.Log("ColumnMapper", "mapped", "index", i, "mapped", n)
				}}).Style(s.Width(t.Space(44)))
			}).Key(src)

		}
	})
}
