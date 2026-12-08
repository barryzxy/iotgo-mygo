package account

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// APIKey is one masked account API key; Created is optional.
type APIKey struct {
	ID, Name, Prefix, Secret, Created string
	Revoked                           bool
}

// APIKeysOptions word the card; Label takes action and key name.
type APIKeysOptions struct{ Title, Copy, Copied, Revoke, Revoked, Label string }

// APIKeys copies and revokes masked keys; cue Pop, Delete.
func APIKeys(keys *[]APIKey, o APIKeysOptions) ui.Element {
	c := ui.Current()
	if keys == nil || len(*keys) == 0 {
		panic("account: APIKeys needs keys")
	}
	ids := make([]string, len(*keys))
	for i, key := range *keys {
		if key.Name == "" || key.Prefix == "" || key.Secret == "" {
			panic(fmt.Sprintf("account: APIKeys %q needs a name, prefix and secret", key.ID))
		}
		ids[i] = key.ID
	}
	unique("APIKeys", ids)
	def(&o.Title, "API keys")
	def(&o.Copy, "Copy")
	def(&o.Copied, "Copied")
	def(&o.Revoke, "Revoke")
	def(&o.Revoked, "Revoked")
	def(&o.Label, "%s %s")
	t := ui.Untrack(c.Theme)
	root := card().Role(ui.RoleList)
	copied := ui.NewSignal[string]("")
	copiedSecret := ui.NewSignal[string]("")
	gen := listGen()
	root.Children(func() {
		// 整张卡片跟着 gen 重建：撤销后计数与列表一起刷新。
		ui.DynamicOn(gen.Get, func(int) {
			live := 0
			for _, key := range *keys {
				if !key.Revoked {
					live++
				}
			}
			kit.CardHead("key", o.Title, func() { kit.Chip(fmt.Sprint(live), s.Palette.Accent) })
			list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)))
			list.Children(func() {
				for i, key := range *keys {
					row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius)).Key(key.ID)
					rowHot := wireHover(row)
					row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return t.Background.Mix(t.SurfaceHover, unit(rowHot.Get()))
					}, ui.Snappy).Get))
					kit.Stagger(list, row, i).Children(func() {
						ink := s.Palette.Accent
						if key.Revoked {
							ink = s.Palette.TextMuted
						}
						tile("key", ink, t.Space(9))
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
							name := ui.Text(key.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
							if key.Revoked {
								name.Style(s.TextColor(s.Palette.TextMuted), s.Strikethrough(true))
							}
							ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
								kit.Muted(key.Prefix+"••••••••").Style(s.Font("monospace"), s.FontSize(t.Rem(0.75)), s.MinWidth(0), s.SingleLine(true))
								if key.Created != "" {
									dot()
									kit.Muted(key.Created).Style(s.FontSize(t.Rem(0.75)), s.MinWidth(0), s.SingleLine(true))
								}
							})
						})
						if key.Revoked {
							kit.Chip(o.Revoked, s.Palette.Danger)
							return
						}
						done := func() bool { return copied.Get() == key.ID && copiedSecret.Get() == key.Secret }
						copyButton := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Label, o.Copy, key.Name)).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).
							Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
						copyButtonHot := wireHover(copyButton)
						copyButton.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(copyButtonHot.Get())) }, ui.Snappy).Get))
						copyButton.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Success, unit(done())) }, ui.Snappy).Get))
						copyButton.Children(func() {
							ui.Show(func() bool { return done() }, func() {
								kit.Arrive(glyph("check", 16), s.Transform{Scale: 0.5}, 0)
							}, func() {
								kit.Arrive(glyph("copy", 16), s.Transform{Scale: 0.5}, 0)
							})
						})
						copyButton.OnClick(func() {
							c.WriteClipboard(key.Secret)
							copied.Set(key.ID)
							copiedSecret.Set(key.Secret)
							root.SetChanged()
							sound.Play(sound.Pop)
							kit.Log("APIKeys", "copied", "index", i)
						})
						revoke := outline(fmt.Sprintf(o.Label, o.Revoke, key.Name), o.Revoke, "", s.Palette.Danger)
						revoke.OnClick(func() {
							id := key.ID
							for j := range *keys {
								if (*keys)[j].ID == id {
									(*keys)[j].Revoked = true
									break
								}
							}
							bumpList(gen)
							root.SetChanged()
							sound.Play(sound.Delete)
							kit.Log("APIKeys", "revoked", "id", id)
						})
					})
				}
			})
		})
	})
	return root
}
