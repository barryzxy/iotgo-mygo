package overlay

import "github.com/egoist/mygo/ui"

// MenuState is an anchored menu's open flag, held by the host instead of being
// made beside the menu on every build.
//
// 1.0 的视图只装配一轮：一块会变的内容靠 ui.DynamicOn 推一层代号重来，重来那一块里
// 现写的量也跟着重来。菜单的开合若就写在那里，点开的菜单会在下一格（任何一次重画：
// 采集每来一条读数、端口半秒一眼的轮询）连同那一块一起消失——侧栏按钮上的主题与语言
// 菜单报的就是这一条。所以开合归宿主拿着，与它存下拉弹层、存表选的那几张表放在一处；
// 库只借它一用。打勾不在这里：每次画都问宿主要（active），菜单栏、设置页改了它，
// 菜单跟着改。
type MenuState struct {
	open bool
}

// Open reports whether the menu is shown.
func (m *MenuState) Open() bool { return m.open }

// Close puts the menu down: a page change takes what the menu hangs from away,
// and coming back to it already unfolded is not what the operator asked for.
func (m *MenuState) Close() { m.open = false }

// Menu draws the menu with the host's active row ticked, reporting a pick to
// onPick. A list that no longer holds the active row ticks nothing, and an
// active row out of the list's range is no row at all, as in AnchorMenu.
func (m *MenuState) Menu(trigger ui.Element, label string, list []MenuItem, active int, onPick func(int)) ui.Element {
	if m == nil {
		panic("overlay: nil menu state")
	}
	if active < -1 || active >= len(list) {
		active = -1
	}
	chosen := active
	el := AnchorMenu(trigger, label, list, &chosen, &m.open)
	el.OnChange(func() {
		// 开合也会报变更，所以只认落在别的行上的那一次。
		if chosen != active && onPick != nil {
			onPick(chosen)
		}
	})
	return el
}
