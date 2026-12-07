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
	rename                                  bool
}

// ask is a one-line dialog submitting a draft.
func ask(a asking, value *string, open *bool) (root, send ui.Element) {
	c := ui.Current()
	t := c.Theme()
	root = ui.Box()
	draft := ui.NewSignal(*value)
	submitOK := func() bool {
		d := strings.TrimSpace(draft.Peek())
		return d != "" && (!a.rename || d != *value)
	}
	doSubmit := func() {
		*value = draft.Get()
		root.SetChanged()
		sound.Play(sound.Success)
		kit.Log(a.component, "submitted", "length", len(*value))
	}
	openSig := dialog(root, open, t.Space(100), a.title, nil, func() {
		ui.Text(a.title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1)))
		inp := ui.TextInputBase(draft)
		inp.Label(a.label)
		if a.rename {
			// The selection marks the name being renamed, which is the host's
			// value the draft starts from rather than whatever a cancelled
			// session left behind.
			end := utf8.RuneCountInString(*value)
			if dot := strings.LastIndex(*value, "."); dot > 0 {
				end = utf8.RuneCountInString((*value)[:dot])
			}
			inp.SetTextSelection(0, end)
		}
		inp.AutoFocus()
		inp.OnSubmit(func() {
			if submitOK() {
				*open = false
				doSubmit()
			}
		})
		inp.Style(s.Width(s.Fill))
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Justify(s.End)).Children(func() {
			button.Ghost(a.cancel).OnClick(func() {
				*open = false
			})
			send = primary(a.submit, s.Palette.Accent, s.Palette.AccentText).Disabled(func() bool { return !submitOK() })
			send.OnClick(func() {
				if submitOK() {
					*open = false
					doSubmit()
				}
			})
		})
	})
	// Each opening starts from what the host holds now: the draft is the dialog's
	// own, so a cancelled session never leaks into the next one.
	ui.Watch(openSig.Get, func(v, _ bool) {
		if v {
			draft.Set(*value)
		}
	})
	onClosed(openSig, func() { root.SetChanged() })
	moved(openSig, a.component, nil, nil)
	return root, send
}
