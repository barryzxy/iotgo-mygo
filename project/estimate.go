package project

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EstimateOptions 给估点控件配文案；Unit 取点数。
type EstimateOptions struct {
	Points      []int
	Label, Unit string
}

// Estimate selects story point chips; cue Select.
func Estimate(points *int, o EstimateOptions) ui.Element {
	c := ui.Current()
	if points == nil || *points < 0 {
		panic("project: Estimate needs nonnegative points")
	}
	if len(o.Points) == 0 {
		o.Points = []int{1, 2, 3, 5, 8, 13}
	}
	for i, value := range o.Points {
		if value <= 0 || slices.Contains(o.Points[:i], value) {
			panic(fmt.Sprintf("project: Estimate option %d is not positive or repeats", value))
		}
	}
	def(&o.Label, "Story points")
	def(&o.Unit, "%d pts")
	t := ui.Untrack(c.Theme)
	// 点数是全组共用的一条信号：chip 的文案、每颗的脸色、边框、文字与无障碍的
	// Checked 都读它，点一颗当场换，而不是把 on 定在装配那一轮（同 Assignee）。
	sel := ptrInt(points)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleGroup)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			glyph("gauge", 14).Style(s.TextColor(s.Palette.TextMuted))
			ui.Text(o.Label).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
			// 有点数才挂那颗 chip：Show 读信号，宿主清成 0 时它自己收回去。
			ui.Show(func() bool { return sel.Get() > 0 }, func() {
				kit.Arrive(kit.Chip(func() string { return fmt.Sprintf(o.Unit, sel.Get()) }, s.Palette.Accent), s.Transform{Scale: 0.8}, 0).Key("value")
			})
		})
		row := ui.Row().Style(s.Wrap(true), s.Gap(t.Space(1.5)))
		row.Children(func() {
			for i, value := range o.Points {
				on := func() bool { return sel.Get() == value }
				text := fmt.Sprint(value)
				b := kit.Press(ui.ButtonBase().Label(text).Style(s.Width(t.Space(9)), s.Height(t.Space(9))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius)).Checked(on)).Key(value)
				bHot := kit.
					Hover(b)

				// 三条色都在读信号（悬停的 bHot 与选中的 on），补间因此真的会动：
				// 点一颗就把上一颗的亮色收回去，不是每帧重造同一个终值。
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())).Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
				b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
				b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.AccentText, unit(on())) }, ui.Snappy).Get))
				kit.Stagger(row, b, i).Children(func() {
					kit.Numeric(text).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold))
				})
				b.OnClick(func() {
					if sel.Peek() != value {
						sel.Set(value)
						sound.Play(sound.Select)
						kit.Log("Estimate", "selected", "points", value)
					}
				})
			}
		})
	})
	return root
}
