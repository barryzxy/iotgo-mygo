package navigation

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PagerOptions 调整 Pager。
type PagerOptions struct {
	// 上一个、下一个名称箭头；格式写入页面。
	Prev, Next, Format string
}

// 寻呼机围绕“第 x 页，共 y 页”步进分页。
func Pager(label string, page *int, pages int, o PagerOptions) ui.Element {
	c := ui.Current()
	if label == "" || page == nil || pages < 1 || *page < 1 || *page > pages {
		panic(fmt.Sprintf("navigation: Pager %q needs a page from 1 to %d", label, pages))
	}
	def(&o.Prev, "Previous")
	def(&o.Next, "Next")
	def(&o.Format, "Page %d of %d")
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Gap(t.Space(2))).FocusGroup(ui.Horizontal).Label(label)
	sel := ptrInt(page)
	to := func(p int) {
		if p < 1 || p > pages {
			return
		}
		sel.Set(p)
		sound.Play(sound.Tick)
		kit.Log("Pager", "paged", "page", p)
	}
	return root.Children(func() {
		pageButton(o.Prev, "chevron-left", nil, func() bool { return sel.Peek() == 1 }).OnClick(func() {
			to(sel.Peek() - 1)
		})
		kit.Numeric(func() string { return fmt.Sprintf(o.Format, sel.Get(), pages) })
		pageButton(o.Next, "chevron-right", nil, func() bool { return sel.Peek() == pages }).OnClick(func() {
			to(sel.Peek() + 1)
		})
	})
}
