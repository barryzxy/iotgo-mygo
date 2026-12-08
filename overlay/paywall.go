package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PaywallOptions tune a Paywall.
type PaywallOptions struct {
	Upgrade string
	// OnUpgrade runs as the user takes the upgrade. 1.0 的 OnClick 是一个槽位，
	// 宿主再往返回的按钮上挂一个就把它顶掉，所以动作从选项进来。
	OnUpgrade func()
}

// Paywall blurs content under an upgrade card.
func Paywall(title, text string, o PaywallOptions, content func()) (root, upgrade ui.Element) {
	c := ui.Current()
	if title == "" || content == nil {
		panic(fmt.Sprintf("overlay: Paywall %q needs content", title))
	}
	def(&o.Upgrade, "Upgrade")
	t := ui.Untrack(c.Theme)
	root = ui.Box()
	// A paywall stays shut: only the upgrade path leaves it, so the flag holds.
	cover(root, ui.NewSignal(true), t.Space(1), content, func() {
		card(title, text, "sparkles", func() {
			upgrade = primary(o.Upgrade, s.Palette.Accent, s.Palette.AccentText)
			upgrade.OnClick(func() {
				sound.Play(sound.Open)
				kit.Log("Paywall", "upgrade")
				if o.OnUpgrade != nil {
					o.OnUpgrade()
				}
			})
		})
	})
	return root, upgrade
}
