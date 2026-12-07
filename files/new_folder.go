package files

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NewFolderOptions word the new folder row.
type NewFolderOptions struct {
	Label, Placeholder, Create, Invalid string
}

// NewFolder names and submits a new folder; cue Pop.
func NewFolder(name *string, o NewFolderOptions) (root, create ui.Element) {
	c := ui.Current()
	if name == nil {
		panic("files: NewFolder needs a bound name")
	}
	def(&o.Label, "New folder")
	def(&o.Placeholder, "Folder name")
	def(&o.Create, "Create")
	def(&o.Invalid, `Names cannot contain / or \`)
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = kit.Card().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Padding(t.Space(2.5), t.Space(2.5), t.Space(2.5), t.Space(3))).Role(ui.RoleGroup).Label(o.Label)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, style.Transform{Y: t.Space(1)}, 0)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	pending := ui.Local(root, "pending", func() bool { return false })
	valid := func() bool {
		s := strings.TrimSpace(*name)
		return s != "" && !strings.ContainsAny(s, `/\`)
	}
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Align(style.Center)).Children(func() {
			// TODO(mygo 1.0): .Background(style.Palette.Warning.Alpha(0.14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(style.Width(t.Space(8)), style.Height(t.Space(8))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(style.Palette.Warning.Alpha(0.14)), style.TextColor(style.Palette.Warning)).
				Children(func() {
					ui.Icon(icon.Must("folder-plus")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx))
				})
			in := ui.TextInput(name).Placeholder(o.Placeholder).Label(o.Placeholder).Style(style.Grow(1))
			in.OnTextKey(func(k ui.TextKey) bool {
				if k.Key != ui.KeyEnter || k.Mods != 0 {
					return false
				}
				*pending = true
				return true
			})
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			in.OnChange(func() {
				root.SetChanged()
			})
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			create = kit.Press(ui.ButtonBase().Label(o.Create).Style(style.Padding(t.Space(1.5), t.Space(3)), style.Radius(t.Radius))).Disabled(!valid())
			create.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Accent.Mix(t.AccentHover, unit(create.Hovered())) }, ui.Snappy).Get)).Style(style.TextColor(style.Palette.AccentText)).
				Children(func() { ui.Text(o.Create).Style(style.FontWeight(style.Bold), style.NoShrink(true)) })
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if strings.ContainsAny(*name, `/\`) {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(10.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			ui.Row().Key("invalid").Style(style.Gap(t.Space(1.5)), style.Align(style.Center), style.Padding(0, 0, 0, t.Space(10.5))).Transition(kit.Enter).Children(func() {
				ui.Icon(icon.Must("circle-x")).Style(style.Width(12), style.Height(12)).Style(style.TextColor(style.Palette.Danger))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Invalid).Style(style.FontSize(t.Rem(0.75)), style.TextColor(style.Palette.Danger))
			})
		}
	})
	submit := *pending || create.Clicked()
	*pending = false
	if submit && valid() {
		create.SetChanged()
		root.SetChanged()
		sound.Play(sound.Pop)
		kit.Log("NewFolder", "created", "runes", utf8.RuneCountInString(*name))
	}
	return root, create
}
