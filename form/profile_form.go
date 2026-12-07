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
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	ids := ui.Local(root, "rows", func() *rows { return &rows{} })
	keys := (*ids).keys(len(value.Links))
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(4)), s.Align(s.Center)).Children(func() {
			if blank(value.Name) && value.Avatar == nil {
				display.IconBox("user", display.IconBoxOptions{}).Style(s.Radius(999))
			} else {
				display.Avatar(value.Name, value.Avatar)
			}
			ui.Box().Style(s.Grow(1)).Children(func() {
				entry(o.Name, when(blank(value.Name), o.NameError), func() ui.Element {
					// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep value.Name in a *ui.Signal and pass it
					in := ui.TextInput(&value.Name).Style(s.Width(s.Fill))
					edited(root, in)
					return in
				})
			})
		})
		FieldGroup(o.Bio, FieldGroupOptions{}, func() {
			// TODO(mygo 1.0): ui.TextArea takes a signal in 1.0, not a pointer: keep value.Bio in a *ui.Signal and pass it
			edited(root, ui.TextArea(&value.Bio).Lines(3, 6).Style(s.Width(s.Fill)))
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
			ui.Text(o.Links).Style(s.FontWeight(500))
			gone := -1
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, key := range keys {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				ui.Row().Key(key).Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Transition(rowMotion()).Children(func() {
					// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep value.Links[i] in a *ui.Signal and pass it
					edited(root, ui.TextInput(&value.Links[i]).Label(o.Link).Style(s.Grow(1)))
					// TODO(mygo 1.0): this handler changes gone, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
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
