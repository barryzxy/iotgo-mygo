// Package block 放成品块：一块就是两三件现成件拼出来的那一小片界面——
// 带事件线的 uptime 矩阵、内嵌 sparkline 的服务延迟表、有阻断项就按不动的发布闸。
//
// 一块一文件，文件名叫那件东西（status_page.go 里是 StatusPage）。导出的函数
// 返回 ui.Element，多返回值的按本库口径第一个叫 root。
//
// 入选只有一条口径：要跨两三个包才拼得出来，而且两个以上宿主会各自重写一遍。
// 单件已经有的（display.StatCard、dashboard.KPIGrid、devtools.LogView）就直接
// import 那一件，不改名重画一层——挡在宿主与真件之间的封装没人受益。
//
// 块不开窗、不起后台线程、不碰主题装配：它画的是一扇已经开好的窗里的一块地方。
// 开窗与装主题是 shell 与宿主的事，货架与目录是 software 与 toolkit 的事，
// 一本笔记是 notebook 的事——这四个都不 import 本包，本包也不 import 它们。
//
// 状态一律走宿主指针：块内要镜像宿主的标量就用 kit.MirrorPtr（与各类目件同一个
// 桥），需要现问就用宿主递进来的 func()。红线是把 ui.Signal 存进元素里——
// 视图只装配一轮，存在元素上的信号活得比那一轮短，换页就丢。
//
//	status := block.StatusPage(a.services, &a.at, block.StatusPageOptions{})
package block
