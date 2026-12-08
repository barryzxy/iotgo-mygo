package account

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Setting is one on/off preference; Icon is optional.
type Setting struct {
	ID, Title, Detail, Icon string
	On                      bool
}

// PrivacyOptions word the card.
type PrivacyOptions struct{ Title string }

// Privacy toggles privacy settings; cue Toggle.
func Privacy(settings *[]Setting, o PrivacyOptions) ui.Element {
	c := ui.Current()
	if settings == nil || len(*settings) == 0 {
		panic("account: Privacy needs settings")
	}
	ids := make([]string, len(*settings))
	for i, s := range *settings {
		if s.Title == "" || s.Detail == "" {
			panic(fmt.Sprintf("account: Privacy %q needs a title and detail", s.ID))
		}
		ids[i] = s.ID
	}
	unique("Privacy", ids)
	def(&o.Title, "Privacy")
	t := ui.Untrack(c.Theme)
	root := card().Role(ui.RoleGroup)
	gen := listGen()
	root.Children(func() {
		kit.CardHead("shield", o.Title, nil)
		list := ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(1.5)))
		list.Children(func() {
			ui.DynamicOn(gen.Get, func(int) {
				for i, s := range *settings {
					row := kit.Press(ui.ButtonBase().Label(s.Title).Style(style.Width(style.Fill), style.Padding(t.Space(2.5), t.Space(2)), style.Radius(t.Radius)).
						Role(ui.RoleSwitch).Checked(s.On)).Key(s.ID)
					rowHot := wireHover(row)
					row.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Background.Mix(t.SurfaceHover, unit(rowHot.Get())) }, ui.Snappy).Get))
					kit.Stagger(list, row, i).Children(func() {
						ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Center)).Children(func() {
							mark := s.Icon
							def(&mark, "eye")
							ink := style.Palette.TextMuted
							if s.On {
								ink = style.Palette.Accent
							}
							tile(mark, ink, t.Space(9))
							ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.5))).Children(func() {
								ui.Text(s.Title).Style(style.FontSize(t.Rem(0.85)), style.FontWeight(style.Bold), style.Width(style.Fill))
								kit.Muted(s.Detail).Style(style.FontSize(t.Rem(0.75)), style.Wrap(true), style.Width(style.Fill))
							})
							track(func() bool { return s.On }, rowHot)
						})
					})
					row.OnClick(func() {
						id := s.ID
						for j := range *settings {
							if (*settings)[j].ID == id {
								(*settings)[j].On = !(*settings)[j].On
								break
							}
						}
						bumpList(gen)
						root.SetChanged()
						sound.Play(sound.Toggle)
						kit.Log("Privacy", "toggled", "id", id)
					})
				}
			})
		})
	})
	return root
}
