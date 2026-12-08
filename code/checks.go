package code

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ChecksOptions word the tally and a running check.
type ChecksOptions struct {
	Passing, Running string
}

// Checks lists CI checks with spinners, results and run times.
func Checks(label string, checks []Check, o ChecksOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(checks) == 0 {
		panic(fmt.Sprintf("code: Checks %q needs a label and checks", label))
	}
	seen := map[string]bool{}
	for _, k := range checks {
		checkOne("Checks", k)
		if seen[k.Name] {
			panic(fmt.Sprintf("code: Checks %q needs unique names", label))
		}
		seen[k.Name] = true
	}
	def(&o.Passing, "%d of %d passing")
	def(&o.Running, "Running…")
	t := ui.Untrack(c.Theme)
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleList).Label(label)
	root.Children(func() {
		kit.CardHead("shield-check", label, func() { checkTally(checks, o.Passing) })
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1))).Children(func() {
			for i, k := range checks {
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).
					Role(ui.RoleListItem).Label(k.Name).Key(k.Name)
				// 失败底色按行算出来：校验表是入参，装配一次即定。
				row.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Danger.Alpha(0.06 * unit(k.State == CheckFail)) }, ui.Snappy).Get))
				kit.Stagger(root, row, i).Children(func() {
					switch k.State {
					case CheckPending:
						e := ui.Icon(iconSpin).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx), s.TextColor(s.Palette.Warning))
						// 转圈是常驻动画：Loop 建一次，旋转属性读它。
						spin := ui.Loop(1200*time.Millisecond, ui.Linear)
						e.Style(s.Rotate(func() float32 { return spin.Get() * 360 }))
					case CheckPass:
						ui.Icon(iconCheckCircle).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx), s.TextColor(s.Palette.Success)).ContentTransition(ui.ContentTransition{})
					case CheckFail:
						ui.Icon(iconXCircle).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx), s.TextColor(s.Palette.Danger)).ContentTransition(ui.ContentTransition{})
					}
					ui.Text(k.Name).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					when := o.Running
					if k.State != CheckPending {
						when = took(k.Duration)
					}
					kit.Numeric(when).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
				})
			}
		})
	})
	return root
}
