package account

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PasskeyOptions word the prompt.
type PasskeyOptions struct{ Title, Description, Add, Added string }

// Passkey adds a passkey; cue Success.
func Passkey(added *bool, o PasskeyOptions) ui.Element {
	c := ui.Current()
	if added == nil {
		panic("account: Passkey needs state")
	}
	def(&o.Title, "Add a passkey")
	def(&o.Description, "Sign in with your fingerprint, face or screen lock. No password to remember.")
	def(&o.Add, "Add passkey")
	def(&o.Added, "Added")
	t := ui.Untrack(c.Theme)
	// 添加后图标、按钮文案与禁用态都要换；镜像还负责宿主外写，通知只报用户操作。
	state := kit.MirrorPtr(added)
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(6), t.Space(5)), s.Align(s.Center))
	root.Children(func() {
		ui.DynamicOn(state.Get, func(on bool) {
			ink := s.Palette.Accent
			if on {
				ink = s.Palette.Success
			}
			halo := ui.Box().Style(s.Width(t.Space(18)), s.Height(t.Space(18))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(ink.Alpha(0.08))).Key(on)
			kit.Arrive(halo, s.Transform{Scale: 0.7}, 0).Children(func() {
				disc := ui.Box().Style(s.Width(t.Space(12)), s.Height(t.Space(12))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(ink.Alpha(0.16)), s.TextColor(ink))
				kit.Arrive(disc, s.Transform{Scale: 0.5}, 120*time.Millisecond).Children(func() {
					mark := "fingerprint"
					if on {
						mark = "circle-check"
					}
					glyph(mark, 28)
				})
			})
			ui.Text(o.Title).Style(s.FontSize(t.Rem(1.1)), s.FontWeight(s.Bold), s.NoShrink(true))
			kit.Muted(o.Description).Style(s.FontSize(t.Rem(0.85)), s.Wrap(true), s.TextAlign(s.Center), s.MaxWidth(t.Space(80)))
			label, mark := o.Add, "key-round"
			if on {
				label, mark = o.Added, "check"
			}
			b := primary(label, mark).Disabled(on)
			b.OnClick(func() {
				if !*added {
					*added = true
					state.Set(true)
					root.SetChanged()
					sound.Play(sound.Success)
					kit.Log("Passkey", "added")
				}
			})
		})
	})
	return root
}
