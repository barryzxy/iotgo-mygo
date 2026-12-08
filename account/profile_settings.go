package account

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Profile is one editable account profile.
type Profile struct {
	Name, Handle, Bio string
}

// ProfileSettingsOptions word the form; Count takes used and limit.
type ProfileSettingsOptions struct {
	Title, Name, Handle, Bio, Save, Saved, Count string
	Limit                                        int
}

// ProfileSettings saves name, handle, and bio; cue Success.
func ProfileSettings(profile *Profile, o ProfileSettingsOptions) (root, save ui.Element) {
	c := ui.Current()
	if profile == nil || o.Limit < 0 {
		panic("account: ProfileSettings needs a profile and a bio limit of at least 0")
	}
	def(&o.Title, "Profile")
	def(&o.Name, "Name")
	def(&o.Handle, "Handle")
	def(&o.Bio, "Bio")
	def(&o.Save, "Save")
	def(&o.Saved, "Profile saved")
	def(&o.Count, "%d/%d")
	if o.Limit == 0 {
		o.Limit = 160
	}
	t := ui.Untrack(c.Theme)
	root = card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5))).Role(ui.RoleGroup)
	saved := ui.NewSignal[bool](false)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			face := strings.TrimSpace(profile.Name)
			def(&face, "?")
			display.Avatar(face, nil).Style(s.Width(t.Space(14)), s.Height(t.Space(14))).Style(s.FontSize(t.Rem(1.1)), s.NoShrink(true))
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				ui.Text(o.Title).Style(s.FontSize(t.Rem(1.05)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				kit.Muted(profile.Handle).Style(s.FontSize(t.Rem(0.8)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
			})
		})
		bioText := ui.NewSignal(profile.Bio)
		onFrame(func() string { return profile.Bio }, func(bio, _ string) {
			if bioText.Get() != bio {
				bioText.Set(bio)
				root.SetChanged()
			}
		})
		var bio ui.Element
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Children(func() {
			name := ptrString(&profile.Name)
			handle := ptrString(&profile.Handle)
			nameEl := fieldSignal(o.Name, "user", name, false)
			handleEl := fieldSignal(o.Handle, "at-sign", handle, false)
			ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(1))).Children(func() {
				frame := ui.Column().Style(s.RowStart(2), s.ColumnStart(1), s.Width(s.Fill), s.MinWidth(0), s.Gap(t.Space(1)), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius))
				frame.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(frame.FocusWithin())) }, ui.Snappy).Get))
				frame.Children(func() {
					bio = ui.TextAreaBase(bioText).Placeholder(o.Bio).Lines(3, 6).Label(o.Bio).Style(s.FontSize(t.Rem(0.88)), s.Width(s.Fill))
					bio.OnChange(func() { profile.Bio = bioText.Get() })
					count := kit.Numeric(func() string {
						used := utf8.RuneCountInString(bioText.Get())
						return fmt.Sprintf(o.Count, used, o.Limit)
					}).Style(s.FontSize(t.Rem(0.72)), s.AlignSelf(s.End), s.NoShrink(true))
					count.Style(s.TextColor(ui.AnimateColorTo(func() s.Color {
						used := utf8.RuneCountInString(bioText.Get())
						return t.TextMuted.Mix(t.Danger, unit(used > o.Limit))
					}, ui.Snappy).Get))
				})
				ui.Text(o.Bio).Style(s.RowStart(1), s.ColumnStart(1), s.FontSize(t.Rem(0.78)), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
			})
			unsaved := func() {
				saved.Set(false)
				root.SetChanged()
			}
			nameEl.OnChange(unsaved)
			handleEl.OnChange(unsaved)
			bio.OnChange(unsaved)
			// 保存的可用性读三处信号：简介、名字、句柄谁变了都算。
			okSave := func() bool {
				used := utf8.RuneCountInString(bioText.Get())
				return strings.TrimSpace(name.Get()) != "" && strings.TrimSpace(handle.Get()) != "" && used <= o.Limit
			}
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					ui.Show(saved.Get, func() {
						note("circle-check", o.Saved, s.Palette.Success).Key("saved")
					})
				})
				save = primary(o.Save, "check").Disabled(func() bool { return !okSave() })
			})
			save.OnClick(func() {
				if okSave() {
					saved.Set(true)
					save.SetChanged()
					root.SetChanged()
					sound.Play(sound.Success)
					kit.Log("ProfileSettings", "saved", "bioRunes", utf8.RuneCountInString(bioText.Get()))
				}
			})
		})
	})
	return root, save
}
