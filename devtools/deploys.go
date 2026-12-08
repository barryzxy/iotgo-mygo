package devtools

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DeployRecord is one past deploy.
type DeployRecord struct {
	ID, Version, Commit, Author, When string
	Current, Failed                   bool
}

// DeploysOptions word the panel; Label takes action and version.
type DeploysOptions struct{ Title, Current, Failed, Rollback, Label string }

// Deploys lists deploy history with rollback; cue Warning.
func Deploys(deploys []DeployRecord, rollback *string, o DeploysOptions) ui.Element {
	c := ui.Current()
	if len(deploys) == 0 || rollback == nil {
		panic("devtools: Deploys needs deploys and a rollback target")
	}
	ids := make([]string, len(deploys))
	current := 0
	for i, d := range deploys {
		if d.Version == "" || d.Commit == "" || d.Author == "" || d.When == "" || d.Current && d.Failed {
			panic(fmt.Sprintf("devtools: Deploys %q needs a version, commit, author and time, and cannot be current and failed", d.ID))
		}
		ids[i] = d.ID
		if d.Current {
			current++
		}
	}
	unique("Deploys", ids)
	if current != 1 {
		panic(fmt.Sprintf("devtools: Deploys needs one current deploy, has %d", current))
	}
	def(&o.Title, "Deploys")
	def(&o.Current, "Current")
	def(&o.Failed, "Failed")
	def(&o.Rollback, "Roll back")
	def(&o.Label, "%s to %s")
	t := ui.Untrack(c.Theme)
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("history", o.Title, nil)
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(3), t.Space(4)))
		list.Children(func() {
			for i, d := range deploys {
				ink := s.Palette.TextMuted
				switch {
				case d.Current:
					ink = s.Palette.Success
				case d.Failed:
					ink = s.Palette.Danger
				}
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Stretch)).Key(d.ID)
				kit.Stagger(list, row, i).Children(func() {
					ui.Column().Style(s.Width(t.Space(3)), s.NoShrink(true), s.Align(s.Center), s.Padding(t.Space(1.5), 0, 0, 0)).Children(func() {
						dot := ui.Box().Style(s.Width(t.Space(3)), s.Height(t.Space(3))).Style(s.NoShrink(true), s.Radius(999), s.Background(ink))
						if d.Current {
							dot.Style(s.BorderWidth(t.Space(0.75)), s.BorderColor(ink.Alpha(0.3)))
						}
						if i < len(deploys)-1 {
							ui.Box().Style(s.Width(1), s.Grow(1), s.MinHeight(t.Space(3)), s.Background(s.Palette.Border))
						}
					})
					ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(2)), s.Align(s.Start), s.Padding(0, 0, t.Space(3), 0)).Children(func() {
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
							ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
								ui.Text(d.Version).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
								ui.Text(d.Commit).Style(s.Font("monospace"), s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.TextMuted), s.MinWidth(0), s.SingleLine(true))
							})
							ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
								kit.Muted(d.Author).Style(s.FontSize(t.Rem(0.75)), s.MinWidth(0), s.SingleLine(true))
								dot()
								kit.Muted(d.When).Style(s.FontSize(t.Rem(0.75)), s.MinWidth(0), s.SingleLine(true))
							})
						})
						switch {
						case d.Current:
							kit.Chip(o.Current, s.Palette.Success)
						case d.Failed:
							kit.Chip(o.Failed, s.Palette.Danger)
						default:
							b := outline(fmt.Sprintf(o.Label, o.Rollback, d.Version), o.Rollback, "undo-2", s.Palette.Warning)
							b.OnClick(func() {
								*rollback = d.ID
								root.SetChanged()
								sound.Play(sound.Warning)
								kit.Log("Deploys", "rollback", "index", i)
							})
						}
					})
				})
			}
		})
	})
	return root
}
