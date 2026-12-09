package flow

import (
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// panel 用共享卡片皮肤包住浮动控件，使各浮层读起来同一族而非四个无关弹窗。
func panel(w float32) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Box().Style(s.Width(w), s.Gap(t.Space(0.5)), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Radius(t.Radius), s.Shadow(s.BoxShadow{X: 0, Y: 6, Blur: 18, Spread: 0, Color: s.RGB(0, 0, 0).Alpha(0.20)}))
}

// poke 通知宿主控件已编辑并再次构建编辑器。只闭包共享状态，不闭包画布元素句柄，
// 这是安全浮层与已修复崩溃的区别。
func poke(st *editState, change func()) {
	if change != nil {
		change()
	}
	st.changed()
}

// chime 在浮层升起与收起时发声，不论宿主如何清空标志。画布上控件随每次编辑重建，
// 新建的 watcher 只与创建时的值比较，故上一状态须由外传入：编辑器面板记在 state，比单块面板长寿。
func chime(was *bool, show *ui.Signal[bool]) {
	ui.Effect(func() {
		up := show.Get()
		if up == *was {
			return
		}
		*was = up
		if up {
			sound.Play(sound.Open)
		} else {
			sound.Play(sound.Close)
		}
	})
}

// pressFace 在按住时缩小控件，同 kit.Press。flow 与 kit 分层，导入被禁止；
// 姿势在此复制而非省掉反馈。
func pressFace(e ui.Element) ui.Element {
	return e.Style(s.Pressed(s.Scale(0.97)), ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true}))
}
