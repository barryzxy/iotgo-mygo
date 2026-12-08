package account

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SignOutOptions word the card; Farewell takes the name.
type SignOutOptions struct{ Title, Farewell, SignIn string }

// SignOut shows the signed-out state with sign in; cue Tap.
func SignOut(name string, o SignOutOptions) (root, signIn ui.Element) {
	c := ui.Current()
	if name == "" {
		panic("account: SignOut needs a name")
	}
	def(&o.Title, "You're signed out")
	def(&o.Farewell, "See you soon, %s.")
	def(&o.SignIn, "Sign in again")
	t := ui.Untrack(c.Theme)
	root = card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(6), t.Space(5)), s.Align(s.Center)).Role(ui.RoleGroup)
	root.Children(func() {
		halo := ui.Box().Style(s.Width(t.Space(16)), s.Height(t.Space(16))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Accent.Alpha(0.1)), s.TextColor(s.Palette.Accent))
		kit.Arrive(halo, s.Transform{X: -t.Space(4)}, 0).Children(func() {
			kit.Arrive(glyph("log-out", 28), s.Transform{X: -t.Space(3)}, 120*time.Millisecond)
		})
		ui.Text(o.Title).Style(s.FontSize(t.Rem(1.1)), s.FontWeight(s.Bold), s.TextAlign(s.Center))
		kit.Muted(fmt.Sprintf(o.Farewell, name)).Style(s.FontSize(t.Rem(0.85)), s.Wrap(true), s.TextAlign(s.Center))
		signIn = primary(o.SignIn, "log-in")
		signIn.OnClick(func() {
			signIn.SetChanged()
			root.SetChanged()
			sound.Play(sound.Tap)
			kit.Log("SignOut", "signIn")
		})
	})
	return root, signIn
}
