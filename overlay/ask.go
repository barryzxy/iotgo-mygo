package overlay

import (
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// asking is how a one-line dialog reads and sends.
type asking struct {
	component, title, label, cancel, submit string
	// rename selects the name's stem and needs a change.
	rename bool
}

// ask is a one-line dialog submitting a draft.
func ask(a asking, value *string, open *bool) (root, send ui.Element) {
	c := ui.Current()
	t := c.Theme()
	root = ui.Box()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	draft := ui.Local(root, "draft", func() string { return *value })
	was := ui.Local(root, "was", func() bool { return false })
	opening := *open && !*was
	if opening {
		*draft = *value
	}
	*was = *open
	// TODO(mygo 1.0): Dismissed() is gone: overlays close by their open signal
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if dialog(open, t.Space(100), a.title, nil, func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(1.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(a.title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1)))
		field := ui.TextInput(draft).Label(a.label).Style(s.Width(s.Fill)).AutoFocus()
		if opening && a.rename {
			end := utf8.RuneCountInString(*draft)
			if dot := strings.LastIndex(*draft, "."); dot > 0 {
				end = utf8.RuneCountInString((*draft)[:dot])
			}
			field.SetTextSelection(0, end)
		}
		ok := strings.TrimSpace(*draft) != "" && (!a.rename || *draft != *value)
		submitted := false
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Justify(s.End)).Children(func() {
			button.Ghost(a.cancel).OnClick(func() {
				*open = false
				root.SetChanged()
			})
			send = primary(a.submit, s.Palette.Accent, s.Palette.AccentText).Disabled(!ok)
			// TODO(mygo 1.0): Submitted() is gone: run the code in .OnSubmit(func() { … })
			submitted = ok && (send.Clicked() || field.Submitted())
		})
		if submitted {
			*value, *open = *draft, false
			root.SetChanged()
			sound.Play(sound.Success)
			kit.Log(a.component, "submitted", "length", len(*value))
		}
	}).Dismissed() {
		root.SetChanged()
	}
	moved(root, *open, a.component)
	return root, send
}
