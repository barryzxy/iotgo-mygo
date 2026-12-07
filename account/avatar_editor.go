package account

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AvatarEditorOptions word the card.
type AvatarEditorOptions struct{ Title, Hint, Change, Remove string }

// AvatarEditor changes or removes an avatar; cue Pop.
func AvatarEditor(image *ui.ImageSource, change *bool, o AvatarEditorOptions) ui.Element {
	c := ui.Current()
	if image == nil || change == nil {
		panic("account: AvatarEditor needs image and change state")
	}
	def(&o.Title, "Profile photo")
	def(&o.Hint, "PNG or JPG, at least 400 × 400 px.")
	def(&o.Change, "Change")
	def(&o.Remove, "Remove")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(t.Space(4)), s.Align(s.Center), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		frame := ui.Box().Size(t.Space(18), t.Space(18)).Style(s.NoShrink(true))
		frame.Children(func() {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(*image != nil)
			// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Border(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			face := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Radius(999), s.Overflow(s.Clip), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.Accent), s.BorderWidth(t.Space(0.75)), s.BorderColor(s.Palette.
				Background))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(face, s.Transform{Scale: 0.8}, 0).Children(func() {
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if *image != nil {
					ui.Image(*image).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
				} else {
					glyph("user-round", 32)
				}
			})
			// TODO(mygo 1.0): .Border(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.Position(s.Absolute), s.Right(0), s.Bottom(0), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.
				Accent), s.TextColor(s.Palette.
				AccentText), s.BorderWidth(t.Space(0.5)), s.BorderColor(s.Palette.
				Background)).Size(t.Space(7), t.Space(7)).
				Children(func() { glyph("camera", 14) })
		})
		// TODO(mygo 1.0): .MinWidth(t.Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Grow(1), s.MinWidth(t.Space(40)), s.Gap(t.Space(2.5))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Title).Style(s.FontSize(t.Rem(0.95)), s.FontWeight(s.Bold), s.Width(s.Fill))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Hint).Style(s.FontSize(t.Rem(0.78)), s.Wrap(true), s.Width(s.Fill))
			})
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Wrap(true), s.Gap(t.Space(2))).Children(func() {
				changeButton := outline(o.Change, o.Change, "upload", s.Palette.Text)
				// TODO(mygo 1.0): this handler changes *change, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				changeButton.OnClick(func() {
					*change = true
					root.SetChanged()
					sound.Play(sound.Pop)
					kit.Log("AvatarEditor", "change")
				})
				remove := outline(o.Remove, o.Remove, "trash-2", s.Palette.Danger).Disabled(*image == nil)
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if remove.Clicked() && *image != nil {
					*image = nil
					root.SetChanged()
					sound.Play(sound.Pop)
					kit.Log("AvatarEditor", "removed")
				}
			})
		})
	})
	return root
}
