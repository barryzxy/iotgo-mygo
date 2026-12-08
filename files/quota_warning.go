package files

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QuotaWarningOptions word the banner.
type QuotaWarningOptions struct {
	// Format words fullness, "%.0f" taking the percent.
	Format, Title, Of, Upgrade, Upgraded string
}

// QuotaWarning is a near-full storage banner with Upgrade; cue Warning.
func QuotaWarning(used, total int64, upgraded *bool, o QuotaWarningOptions) (root, upgrade ui.Element) {
	c := ui.Current()
	if used < 0 || total <= 0 || used > total || upgraded == nil {
		panic("files: QuotaWarning needs usage within a positive total and bound state")
	}
	def(&o.Format, "%.0f%% full")
	def(&o.Title, "Storage almost full")
	def(&o.Of, "of")
	def(&o.Upgrade, "Upgrade")
	def(&o.Upgraded, "Plan upgraded")
	// 是否已升级是宿主的布尔指针，镜像成信号：配色、图标、标题和那颗按钮都随它变。
	done := ptrBool(upgraded)
	ink := func() s.Color {
		if done.Get() {
			return s.Palette.Success
		}
		return s.Palette.Warning
	}
	t := ui.Untrack(c.Theme)
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Padding(t.Space(3)), s.Radius(t.Radius)).Role(ui.RoleStatus).Label(o.Title)
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color { return ink().Alpha(0.08) }, ui.Smooth).Get)).Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return ink().Alpha(0.4) }, ui.Smooth).Get))
	kit.Arrive(root, s.Transform{Y: -t.Space(2)}, 0)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
			// 图标与标题成对换：都放在绑定里，升级过的瞬间整块重画。
			ui.Dynamic(func() {
				glyph := "triangle-alert"
				if done.Get() {
					glyph = "circle-check"
				}
				ui.Box().Style(s.Width(t.Space(9)), s.Height(t.Space(9))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(func() s.Color { return ink().Alpha(0.16) }), s.TextColor(ink)).
					Children(func() {
						ui.Icon(icon.Must(glyph)).Style(s.Width(18), s.Height(18)).ContentTransition(ui.ContentTransition{})
					})
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				ui.Dynamic(func() {
					title := o.Title
					if done.Get() {
						title = o.Upgraded
					}
					ui.Text(title).Style(s.FontWeight(s.Bold)).ContentTransition(ui.ContentTransition{})
				})
				ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
					sizeText(used).Style(s.FontSize(t.Rem(0.8)))
					kit.Muted(o.Of).Style(s.FontSize(t.Rem(0.8)))
					sizeText(total).Style(s.FontSize(t.Rem(0.8)))
					kit.Muted("·").Style(s.FontSize(t.Rem(0.8)))
					kit.Muted(fmt.Sprintf(o.Format, 100*float64(used)/float64(total))).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true))
				})
			})
			// 按钮只在不曾升级时存在；升级后它连同提示一起收掉。
			ui.Dynamic(func() {
				if done.Get() {
					return
				}
				upgrade = kit.Press(ui.ButtonBase().Label(o.Upgrade).Style(s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius))).Style(kit.Pop).Key("upgrade")
				upgradeHot := kit.Hover(upgrade)
				upgrade.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Warning.Mix(t.Text, 0.15*unit(upgradeHot.Get())) }, ui.Snappy).Get)).Style(s.TextColor(s.Palette.Background)).
					Children(func() { ui.Text(o.Upgrade).Style(s.FontWeight(s.Bold), s.NoShrink(true)) })
				upgrade.OnClick(func() {
					done.Set(true)
					root.SetChanged()
					sound.Play(sound.Warning)
					kit.Log("QuotaWarning", "upgraded")
				})
			})
		})
		progressBar(func() float64 { return float64(used) / float64(total) }, ink())
	})
	return root, upgrade
}
