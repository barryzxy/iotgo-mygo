// Package screen 放整页成品：一扇已经开好的窗里那一整页——监控大屏、后台管理台、
// 带脏标记与保存条的设置窗。
//
// 一页一文件，文件名叫那页（monitor_wall.go 里是 MonitorWall）。页返回 ui.Element，
// 多返回值的第一个叫 root；要往外递的按钮、面板跟着排在其后。
//
// 块与页的分别是高度而不是样式：块是窗里的一块地方，页是把块与导航、工具条、
// 分页拼成一整屏。所以本包 import block（它在第 6 层），也 import 任何类目包。
//
// 开窗不归本页：装主题、摆窗框、开新窗仍是 shell 与宿主的活，本包也不 import
// shell。页里不起后台线程、不在绘制轮次里阻塞——数据与页码都从宿主的指针与
// func() 现问，宿主写了什么，下一帧就跟到什么。
//
// 状态同 block 一条口径：镜像宿主标量走 kit.MirrorPtr，红线是把 ui.Signal 存进
// 元素——视图只装配一轮，那种信号活不过换页。
//
//	wall := screen.MonitorWall(screen.MonitorWallOptions{})
package screen
