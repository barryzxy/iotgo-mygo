package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AlertDialogOptions 调整 AlertDialog。
type AlertDialogOptions struct {
	// Buttons 从左到右列出这些动作；留空时就是一颗 "OK"。
	Buttons []string
	// Destructive 把最后一颗按钮按告警色标出来。
	Destructive bool
	// OnChosen 收到被点那一项的下标，从 0 数起。
	OnChosen func(index int)
}

// AlertDialog 把标题与消息显示在一排动作按钮之上，就像 AppKit 的告警。
// 点中的那一颗会播一声提示，并经 OnChosen 报上去。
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
		ui.Text(title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1)))
		kit.Muted(message)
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
