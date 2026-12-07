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
	t := c.Theme()
	root := card().Role(ui.RoleList)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	copied := ui.NewSignal[string]("")
	copiedSecret := ui.NewSignal[string]("")
	gen := listGen()
	root.Children(func() {
		live := 0
		for _, key := range *keys {
			if !key.Revoked {
				live++
			}
		}
		kit.CardHead("key", o.Title, func() { kit.Chip(fmt.Sprint(live), s.Palette.Accent) })
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)))
		list.Children(func() {
			ui.DynamicOn(gen.Get, func(int) {
				for i, key := range *keys {
					row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius)).Key(key.ID)
					rowHot := wireHover(row)
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
						return t.Background.Mix(t.SurfaceHover, unit(rowHot.Get()))
					}, ui.Snappy).Get))
					kit.Stagger(list, row, i).Children(func() {
						ink := s.Palette.Accent
						if key.Revoked {
							ink = s.Palette.TextMuted
						}
						tile("key", ink, t.Space(9))
						// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							name := ui.Text(key.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
							if key.Revoked {
								// TODO(mygo 1.0): .Strikethrough is an attribute now: put s.Strikethrough(…) in the element's Style, given a signal or a function of the state
								// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
								name.Style(s.TextColor(s.Palette.TextMuted), s.Strikethrough(true))
							}
							// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Muted(key.Prefix+"••••••••").Style(s.Font("monospace"), s.FontSize(t.Rem(0.75)), s.MinWidth(0), s.SingleLine(true))
								if key.Created != "" {
									dot()
									// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
						copyButton.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(copyButtonHot.Get())) }, ui.Snappy).Get))
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						copyButton.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Success, unit(done())) }, ui.Snappy).Get))
						copyButton.Children(func() {
							ui.Show(func() bool { return done() }, func() {
								kit.Arrive(glyph("check", 16), s.Transform{Scale: 0.5}, 0)
							}, func() {
								kit.Arrive(glyph("copy", 16), s.Transform{Scale: 0.5}, 0)
							})
						})
						// TODO(mygo 1.0): this handler changes *copied, *copiedSecret, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
						copyButton.OnClick(func() {
							c.WriteClipboard(key.Secret)
							copied.Set(key.ID)
							copiedSecret.Set(key.Secret)
							root.SetChanged()
							sound.Play(sound.Pop)
							kit.Log("APIKeys", "copied", "index", i)
						})
						revoke := outline(fmt.Sprintf(o.Label, o.Revoke, key.Name), o.Revoke, "", s.Palette.Danger)
						// TODO(mygo 1.0): this handler changes (*keys)[i].Revoked, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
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
