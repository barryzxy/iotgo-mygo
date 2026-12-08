package form

import (
	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Profile is what a ProfileForm edits; Avatar may be nil.
type Profile struct {
	Name, Bio string
	Links     []string
	Avatar    *ui.Bitmap
}

// ProfileFormOptions tune a ProfileForm.
type ProfileFormOptions struct {
	// Labels, button copy and the name error.
	Name, Bio, Links, Link, Remove, AddLink, Save, NameError string
}

// ProfileForm edits name, bio and links beside an avatar.
func ProfileForm(value *Profile, o ProfileFormOptions) (root, save ui.Element) {
	c := ui.Current()
	if value == nil {
		panic("form: ProfileForm needs a value")
	}
	def(&o.Name, "Name")
	def(&o.Bio, "Bio")
	def(&o.Links, "Links")
	def(&o.Link, "Link")
	def(&o.Remove, "Remove link")
	def(&o.AddLink, "Add link")
	def(&o.Save, "Save profile")
	def(&o.NameError, "Enter your name.")
	t := c.Theme()
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4)))
	ids := ui.NewSignal(&rows{})
	keys := (*ids).keys(len(value.Links))
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(4)), s.Align(s.Center)).Children(func() {
			if blank(value.Name) && value.Avatar == nil {
				display.IconBox("user", display.IconBoxOptions{}).Style(s.Radius(999))
			} else {
				display.Avatar(value.Name, value.Avatar)
			}
			ui.Box().Style(s.Grow(1)).Children(func() {
				entry(o.Name, when(blank(value.Name), o.NameError), func() ui.Element {
					in := ui.TextInput(&value.Name).Style(s.Width(s.Fill))
					edited(root, in)
					return in
				})
			})
		})
		FieldGroup(o.Bio, FieldGroupOptions{}, func() {
			edited(root, ui.TextArea(&value.Bio).Lines(3, 6).Style(s.Width(s.Fill)))
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
			ui.Text(o.Links).Style(s.FontWeight(500))
			gone := -1
			for i, key := range keys {
				ui.Row().Key(key).Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Transition(rowMotion()).Children(func() {
					edited(root, ui.TextInput(&value.Links[i]).Label(o.Link).Style(s.Grow(1)))
					button.IconButton(o.Remove, "x", button.IconButtonOptions{}).OnClick(func() {
						gone = i
					})
				})
			}
			button.Ghost(o.AddLink).OnClick(func() {
				value.Links = append(value.Links, "")
				(*ids).add()
				root.SetChanged()
				kit.Log("ProfileForm", "links", "count", len(value.Links))
			})
			if gone >= 0 {
				value.Links = append(value.Links[:gone], value.Links[gone+1:]...)
				(*ids).drop(gone)
				root.SetChanged()
				kit.Log("ProfileForm", "links", "count", len(value.Links))
			}
		})
		save = primary(o.Save).Disabled(blank(value.Name))
	})
	kit.Click(save, sound.Success, func() {
		kit.Log("ProfileForm", "saved", "links", len(value.Links))
	})
	return root, save
}
