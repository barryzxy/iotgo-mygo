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
	t := c.Theme()
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("history", o.Title, nil)
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(d.ID)
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Stretch))
				kit.Stagger(list, row, i).Children(func() {
					// TODO(mygo 1.0): .Width(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Width(t.Space(3)), s.NoShrink(true), s.Align(s.Center), s.Padding(t.Space(1.5), 0, 0, 0)).Children(func() {
						dot := ui.Box().Size(t.Space(3), t.Space(3)).Style(s.NoShrink(true), s.Radius(999), s.Background(ink))
						if d.Current {
							// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
							dot.Border(t.Space(0.75), ink.Alpha(0.3))
						}
						if i < len(deploys)-1 {
							// TODO(mygo 1.0): .MinHeight(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Box().Style(s.Width(1), s.Grow(1), s.MinHeight(t.Space(3)), s.Background(s.Palette.Border))
						}
					})
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(2)), s.Align(s.Start), s.Padding(0, 0, t.Space(3), 0)).Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
							// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(d.Version).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
								// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(d.Commit).Style(s.Font("monospace"), s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.TextMuted), s.MinWidth(0), s.SingleLine(true))
							})
							// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Muted(d.Author).Style(s.FontSize(t.Rem(0.75)), s.MinWidth(0), s.SingleLine(true))
								dot()
								// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
							// TODO(mygo 1.0): this handler changes *rollback, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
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
