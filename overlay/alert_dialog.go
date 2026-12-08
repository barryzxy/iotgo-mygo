package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AlertDialogOptions tune an AlertDialog.
type AlertDialogOptions struct {
	// Buttons lists the actions, left to right; "OK" when empty.
	Buttons []string
	// Destructive marks the last button in the danger color.
	Destructive bool
	// OnChosen receives the index tapped, 0-based.
	OnChosen func(index int)
}

// AlertDialog shows a title and message over action buttons, like
// AppKit's alert. Chosen taps play a cue and report through OnChosen.
func AlertDialog(title, message string, open *bool, o AlertDialogOptions) ui.Element {
	c := ui.Current()
	if title == "" || open == nil {
		panic(fmt.Sprintf("overlay: AlertDialog %q needs open", title))
	}
	if len(o.Buttons) == 0 {
		o.Buttons = []string{"OK"}
	}
	t := ui.Untrack(c.Theme)
	root := ui.Box()
	var openSig *leaving
	openSig = dialog(root, hostOpen(root, open), t.Space(100), dialogOpts{Label: title}, func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(1.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1)))
		kit.Muted(message)
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Justify(s.End)).Children(func() {
			for i, label := range o.Buttons {
				var b ui.Element
				cue := sound.Tap
				switch {
				case i < len(o.Buttons)-1:
					b = button.Ghost(label)
				case o.Destructive:
					b = button.Destructive(label)
					cue = sound.Delete
				default:
					b = button.Solid(label)
				}
				b.Key(i)
				// kit.Click 而不是 .OnClick：库按钮把自己的轻响就装在这个槽位上，
				// 直接 .OnClick 会把它顶掉——这正是 1.0 里"选了没声"的来路。
				kit.Click(b, cue, func() {
					openSig.Choose()
					root.SetChanged()
					kit.Log("AlertDialog", "chose", "index", i)
					if o.OnChosen != nil {
						o.OnChosen(i)
					}
				})
			}
		})
	})
	// 收起的通知分两处：按钮这条自己报（上面），dim 与 Escape 那条由底座报，
	// 所以这里不再 onClosed 一遍——1.0 的 SetChanged 每次都跑 OnChange。
	moved(openSig.Signal, "AlertDialog", func() { sound.Play(sound.Open) }, nil)
	return root
}
