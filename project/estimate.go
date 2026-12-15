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
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleGroup)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			glyph("gauge", 14).Style(s.TextColor(s.Palette.TextMuted))
			ui.Text(o.Label).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
			if *points > 0 {
				kit.Arrive(kit.Chip(fmt.Sprintf(o.Unit, *points), s.Palette.Accent), s.Transform{Scale: 0.8}, 0).Key("value")
			}
		})
		row := ui.Row().Style(s.Wrap(true), s.Gap(t.Space(1.5)))
		row.Children(func() {
			for i, value := range o.Points {
				on := *points == value
				text := fmt.Sprint(value)
				b := kit.Press(ui.ButtonBase().Label(text).Style(s.Width(t.Space(9)), s.Height(t.Space(9))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius)).Checked(on)).Key(value)
				bHot := kit.
					Hover(b)

				// 下面的底色读 bHot，那条补间是真的会动；边框与文字只念着装配期解引用的 on，
				// 读数里一个信号也没有，AnimateColorTo 每帧只是重造同一个终值，所以直接给色。
				// （点选后 *points 翻了而亮色不跟着换，是另一回事：本件没把宿主指针映成信号。）
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())).Mix(t.Accent, unit(on)) }, ui.Snappy).Get))
				b.Style(s.BorderWidth(1), s.BorderColor(t.Border.Mix(t.Accent, unit(on))))
				b.Style(s.TextColor(t.Text.Mix(t.AccentText, unit(on))))
				kit.Stagger(row, b, i).Children(func() {
					kit.Numeric(text).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold))
				})
				b.OnClick(func() {
					if !on {
						*points = value

						sound.Play(sound.Select)
						kit.Log("Estimate", "selected", "points", value)
					}
				})
			}
		})
	})
	return root
}
