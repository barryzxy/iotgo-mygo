package hotkey

import (
	"github.com/egoist/mygo/ui"
)

// 角标：裸单键贴在控件的左上角，常驻、不占布局。
// 键是动作的一部分，但比动作的名字次要，所以给它角上的位置，
// 不让它和标签抢同一行。组合键不配角标——那是 Float 的事。

// Badge 把裸键帽浮到 anchor 的左上角，圆心对圆心，因此它骑在框角上：
// 标签一个字也不挪，控件的宽高也不因录了键而变。
//
// 角标一律不带外框——框会让它比标签更抢眼，那就不是次要层级了。
// 键形不是 ShapeBare 时什么也不画，判断只这一处。
//
// anchor 只在当前绘制轮里有效，必须与控件同帧调用，不要存到下一帧。
// 父级若开了 Clip，出框的那一半会被裁掉。
func Badge(c *ui.Context, anchor ui.Element, keys string, p Options) {
	if Kind(keys) != ShapeBare || anchor == (ui.Element{}) {
		return
	}
	p.Variant = Borderless
	if p.FontSize == 0 {
		p.FontSize = 10
	}
	ui.Overlay(c, func() {
		Caps(c, keys, p).AttachTo(anchor, ui.AnchorTopLeft, ui.AnchorCenter)
	})
}
