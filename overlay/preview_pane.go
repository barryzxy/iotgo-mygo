package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PreviewPaneOptions tune a PreviewPane.
type PreviewPaneOptions struct {
	Empty string
}

var pageFade = s.Of(
	s.Enter(s.Opacity(0)),
	s.Exit(s.Opacity(0)),
	ui.Animate(&ui.Transition{Opacity: true, Animation: ui.Snappy}),
)

// PreviewPane shows the selected item; content cross-fades by key.
//
// key 是指针而不是值：1.0 的视图只装配一轮，按值传进来的号一旦变了也没人知道，
// 换项、交叉淡入就永远不会发生。拿指针，组件才跟得住宿主的选中项。
func PreviewPane(label string, key *int, o PreviewPaneOptions, content func()) ui.Element {
	if label == "" || key == nil || *key < -1 || content == nil {
		panic(fmt.Sprintf("overlay: PreviewPane %q needs content and a key or -1", label))
	}
	def(&o.Empty, "Select an item to preview")
	t := ui.Untrack(ui.Current().Theme)
	root := ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Width(s.Fill), s.Padding(theme.InsetCard.Pad()), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Label(label)
	// 选中项镜像成信号：换号时按新号重建那一页，key 也跟着换，旧页才走退场、
	// 新页才淡进来。
	keySig := hostInt(root, key)
	return root.Children(func() {
		ui.DynamicOn(keySig.Get, func(k int) {
			page := ui.Column().Style(s.ColumnStart(1), s.RowStart(1), s.Gap(t.Space(2)), pageFade).Key(k)
			if k < 0 {
				page.Children(func() { kit.Muted(o.Empty) })
				return
			}
			page.Children(content)
		})
	})
}
