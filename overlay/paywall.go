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
}

// Paywall blurs content under an upgrade card.
func Paywall(title, text string, o PaywallOptions, content func()) (root, upgrade ui.Element) {
	c := ui.Current()
	if title == "" || content == nil {
		panic(fmt.Sprintf("overlay: Paywall %q needs content", title))
	}
	def(&o.Upgrade, "Upgrade")
	t := c.Theme()
	root = ui.Box()
	// A paywall stays shut: only the upgrade path leaves it, so the flag holds.
	cover(root, ui.NewSignal(true), t.Space(1), content, func() {
		card(title, text, "sparkles", func() {
			upgrade = primary(o.Upgrade, s.Palette.Accent, s.Palette.AccentText)
			upgrade.OnClick(func() {
				sound.Play(sound.Open)
				kit.Log("Paywall", "upgrade")
			})
		})
	})
	return root, upgrade
}
