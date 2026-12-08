package account

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Plan is one billing plan; Period and Note are optional.
type Plan struct {
	Name, Price, Period, Note string
	Features                  []string
}

// PlanCardOptions word the card.
type PlanCardOptions struct{ Current, Change string }

// PlanCard shows the current plan with change; cue Tap.
func PlanCard(plan Plan, current *ui.Signal[bool], change *bool, o PlanCardOptions) ui.Element {
	c := ui.Current()
	if plan.Name == "" || plan.Price == "" || current == nil || change == nil {
		panic(fmt.Sprintf("account: PlanCard %q needs a name, price and state", plan.Name))
	}
	// 宿主给的 current 就是唯一真源：边框与徽标直接绑它，不必再镜像一层。
	def(&o.Current, "Current plan")
	def(&o.Change, "Change plan")
	t := ui.Untrack(c.Theme)
	root := card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5)))
	root.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(current.Get())) }, ui.Snappy).Get))
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			tile("sparkles", s.Palette.Accent, t.Space(9))
			ui.Text(plan.Name).Style(s.FontSize(t.Rem(1.05)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			ui.Show(current.Get, func() {
				kit.Chip(o.Current, s.Palette.Accent)
			})
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Children(func() {
			ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.End)).Children(func() {
				kit.Numeric(plan.Price).Style(s.FontSize(t.Rem(1.9)), s.FontWeight(s.Bold), s.NoShrink(true))
				if plan.Period != "" {
					kit.Muted(plan.Period).Style(s.FontSize(t.Rem(0.85)), s.Padding(0, 0, t.Space(1), 0), s.NoShrink(true))
				}
			})
			if plan.Note != "" {
				kit.Muted(plan.Note).Style(s.FontSize(t.Rem(0.78)), s.Wrap(true), s.Width(s.Fill))
			}
		})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
		list.Children(func() {
			for i, feature := range plan.Features {
				if feature == "" {
					panic(fmt.Sprintf("account: PlanCard %q feature must not be empty", plan.Name))
				}
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Key(i)
				kit.Stagger(list, row, i).Children(func() {
					ui.Box().Style(s.Width(t.Space(5)), s.Height(t.Space(5))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Success.Alpha(0.14)), s.TextColor(s.Palette.
						Success)).Children(func() { glyph("check", 12) })
					ui.Text(feature).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0))
				})
			}
		})
		b := outline(o.Change, o.Change, "arrow-right-left", s.Palette.Text).Style(s.Width(s.Fill))
		b.OnClick(func() {
			*change = true
			root.SetChanged()
			sound.Play(sound.Tap)
			kit.Log("PlanCard", "change")
		})
	})
	return root
}
