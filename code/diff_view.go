package code

import (
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// DiffViewOptions tune a DiffView.
type DiffViewOptions struct {
	// Height of the viewer; zero gives the default.
	Height float32
	// Name is the file compared.
	Name           string
	Split, Unified string
}

// DiffView is MyGo's diff viewer under a file bar.
func DiffView(st *editor.DiffState, split *bool, o DiffViewOptions) ui.Element {
	c := ui.Current()
	if st == nil || split == nil {
		panic("code: DiffView needs a state and a layout flag")
	}
	t := c.Theme()
	size("DiffView", &o.Height, t.Space(80))
	def(&o.Name, "Changes")
	def(&o.Split, "Split")
	def(&o.Unified, "Unified")
	st.Layout = editor.DiffUnified
	if *split {
		st.Layout = editor.DiffSplit
	}
	added, deleted := st.Stats()
	// TODO(mygo 1.0): .Height(o.Height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Height(o.Height), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Role(ui.RoleGroup).Label(o.Name)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	var one, two ui.Element
	root.Children(func() {
		codeHeader(o.Name, "", func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric("+"+strconv.Itoa(added)).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Success))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric("−"+strconv.Itoa(deleted)).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Danger))
			one, two = pair(o.Split, o.Unified, "columns-2", "rows-2", *split)
		})
		editor.DiffView(st).Style(s.Grow(1), s.Width(s.Fill))
	})
	pick := func(to bool, name string) {
		if *split == to {
			return
		}
		*split = to
		root.SetChanged()
		sound.Play(sound.Select)
		kit.Log("DiffView", "layout", name)
	}
	one.OnClick(func() {
		pick(true, "split")
	})
	two.OnClick(func() {
		pick(false, "unified")
	})
	return root
}
