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
	t := ui.Untrack(c.Theme)
	// 图片指针归宿主，信号镜像它，视图才看得见换图与移除。
	img := ui.NewSignal[ui.ImageSource](*image)
	onFrame(func() ui.ImageSource { return *image }, func(v, _ ui.ImageSource) {
		if img.Peek() != v {
			img.Set(v)
		}
	})
	root := card().Style(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(t.Space(4)), s.Align(s.Center), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		frame := ui.Box().Style(s.Width(t.Space(18)), s.Height(t.Space(18))).Style(s.NoShrink(true))
		frame.Children(func() {
			face := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Radius(999), s.Overflow(s.Clip), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.Accent), s.BorderWidth(t.Space(0.75)), s.BorderColor(s.Palette.
				Background)).Key("face")
			kit.Arrive(face, s.Transform{Scale: 0.8}, 0).Children(func() {
				ui.Show(func() bool { return img.Get() != nil }, func() {
					ui.Image(img.Get).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
				}, func() {
					glyph("user-round", 32)
				})
			})
			ui.Box().Style(s.Position(s.Absolute), s.Right(0), s.Bottom(0), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.
				Accent), s.TextColor(s.Palette.
				AccentText), s.BorderWidth(t.Space(0.5)), s.BorderColor(s.Palette.
				Background)).Style(s.Width(t.Space(7)), s.Height(t.Space(7))).
				Children(func() { glyph("camera", 14) })
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(t.Space(40)), s.Gap(t.Space(2.5))).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Children(func() {
				ui.Text(o.Title).Style(s.FontSize(t.Rem(0.95)), s.FontWeight(s.Bold), s.Width(s.Fill))
				kit.Muted(o.Hint).Style(s.FontSize(t.Rem(0.78)), s.Wrap(true), s.Width(s.Fill))
			})
			ui.Row().Style(s.Wrap(true), s.Gap(t.Space(2))).Children(func() {
				changeButton := outline(o.Change, o.Change, "upload", s.Palette.Text)
				changeButton.OnClick(func() {
					*change = true
					root.SetChanged()
					sound.Play(sound.Pop)
					kit.Log("AvatarEditor", "change")
				})
				remove := outline(o.Remove, o.Remove, "trash-2", s.Palette.Danger).Disabled(func() bool { return img.Get() == nil })
				remove.OnClick(func() {
					if img.Get() != nil {
						*image = nil
						img.Set(nil)
						root.SetChanged()
						sound.Play(sound.Pop)
						kit.Log("AvatarEditor", "removed")
					}
				})
			})
		})
	})
	return root
}
