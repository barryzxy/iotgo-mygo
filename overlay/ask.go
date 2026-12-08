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
	t := ui.Untrack(c.Theme)
	root = ui.Box()
	draft := ui.NewSignal(*value)
	submitOK := func() bool {
		d := strings.TrimSpace(draft.Peek())
		return d != "" && (!a.rename || d != *value)
	}
	var openSig *leaving
	// 提交只报一次：值先落到宿主，再经 openSig 收起，通知由这里发出，别在
	// onClosed 那边再来一遍（1.0 的 SetChanged 每次都跑 OnChange，会多一次）。
	doSubmit := func() {
		*value = draft.Get()
		openSig.Choose()
		root.SetChanged()
		sound.Play(sound.Success)
		kit.Log(a.component, "submitted", "length", len(*value))
	}
	openSig = dialog(root, hostOpen(root, open), t.Space(100), dialogOpts{Label: a.title}, func() {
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
				doSubmit()
			}
		})
		inp.Style(s.Width(s.Fill))
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Justify(s.End)).Children(func() {
			// 取消也走 kit.Click：库按钮的 cue 装在同一个 onClick 槽位上，谁直接
			// 调 .OnClick 谁就把它的轻响顶掉了。
			kit.Click(button.Ghost(a.cancel), sound.Tap, func() {
				openSig.Choose()
				root.SetChanged()
			})
			send = primary(a.submit, s.Palette.Accent, s.Palette.AccentText).Disabled(func() bool { return !submitOK() })
			send.OnClick(func() {
				if submitOK() {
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
	// 三条收起的路各报一次：提交与取消在上面的处理器里，dim 与 Escape 由底座报。
	moved(openSig.Signal, a.component, nil, nil)
	return root, send
}
