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
	t := ui.Untrack(c.Theme)
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4)))
	name, bio := ptrString(&value.Name), ptrString(&value.Bio)
	// The link rows are the caller's slice: adding or removing one renews every
	// key, so no row keeps a pointer into a spot another link took.
	ids := &rows{}
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(4)), s.Align(s.Center)).Children(func() {
			// The avatar shows the name's initial, so it follows what is typed.
			ui.Dynamic(func() {
				if blank(name.Get()) && value.Avatar == nil {
					display.IconBox("user", display.IconBoxOptions{}).Style(s.Radius(999))
					return
				}
				display.Avatar(name.Get(), value.Avatar)
			})
			ui.Box().Style(s.Grow(1)).Children(func() {
				entry(o.Name, func() string { return when(blank(name.Get()), o.NameError) }, func() ui.Element {
					return ui.TextInput(name).Style(s.Width(s.Fill))
				})
			})
		})
		FieldGroup(o.Bio, FieldGroupOptions{}, func() {
			ui.TextArea(bio).Lines(3, 6).Style(s.Width(s.Fill))
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
			ui.Text(o.Links).Style(s.FontWeight(500))
			ui.For(func() []int {
				rev.Get()
				return ids.keys(len(value.Links))
			}, func(key int) int { return key }, func(key int) {
				i := ids.at(key)
				if i < 0 || i >= len(value.Links) {
					return
				}
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Style(rowMotion()...).Children(func() {
					ui.TextInput(ptrString(&value.Links[i])).Label(o.Link).Style(s.Grow(1))
					kit.Click(button.IconButton(o.Remove, "x", button.IconButtonOptions{}), sound.Tap, func() {
						value.Links = append(value.Links[:i], value.Links[i+1:]...)
						ids.reset()
						bump()
						kit.Log("ProfileForm", "links", "count", len(value.Links))
					})
				})
			})
			kit.Click(button.Ghost(o.AddLink), sound.Tap, func() {
				value.Links = append(value.Links, "")
				ids.reset()
				bump()
				kit.Log("ProfileForm", "links", "count", len(value.Links))
			})
		})
		save = primary(o.Save).Disabled(func() bool { return blank(name.Get()) })
	})
	kit.Click(save, sound.Success, func() {
		kit.Log("ProfileForm", "saved", "links", len(value.Links))
	})
	return root, save
}
