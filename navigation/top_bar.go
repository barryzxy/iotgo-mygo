package navigation

import (
	"github.com/barryzxy/iotgo-mygo/button"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TopBarOptions tune a TopBar.
type TopBarOptions struct {
	// Back names the back button.
	Back string
}

// TopBar is a title between back and actions; titles cross-fade.
func TopBar(title string, o TopBarOptions, actions func()) (root, back ui.Element) {
	c := ui.Current()
	if title == "" {
		panic("navigation: TopBar needs a title")
	}
	def(&o.Back, "Back")
	t := c.Theme()
	// TODO(mygo 1.0): .Height(t.Space(14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .PaddingX(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.PaddingX(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Row().Style(s.Width(s.Fill), s.Height(t.Space(14)), s.Align(s.Center), s.Gap(t.Space(2)), s.Padding(0, t.Space(2), 0, t.Space(2)), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Radius(t.Radius))
	root.Children(func() {
		back = button.IconButton(o.Back, "chevron-left", button.IconButtonOptions{})
		ui.Text(title).Style(s.FontWeight(s.Bold), s.Grow(1), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if actions != nil {
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(actions)
		}
	})
	return root, back
}
