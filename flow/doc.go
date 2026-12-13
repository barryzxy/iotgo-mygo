// Package flow 是可视流程图/组态屏，分层上属 structure（tier 4）。
// 在原生 MyGo UI 中绘制只读运行时画面，完全由
// Go 值构成：形状、位置、文本、指示行、虚线流动或彗星滑过的管道，
// 以及各部分从其 tag 读取的状态。
//
// 画面是 *Doc，用 builder 构建或手写填充，
// 一次组件调用即可显示，示例：
//
//	doc := flow.New("Transmitter", 1920, 800). // 新建画面
//		Node("osc", flow.ShapeRectRound).At(20, 40, 150, 110).Title("Oscillator"). // 振荡器节点
//		Dot("+15V", "osc.p15"). // 电压点
//		Node("buf", flow.ShapeTriangle).At(210, 30, 200, 140).Title("Buffer"). // 缓冲级
//		Link("osc", flow.SideRight, "buf", flow.SideLeft).Flow(flow.FlowForward). // 正向管
//		MustDoc() // 完成构建
//
//	flow.Diagram(flow.DiagramProps{ // 显示：值仍由应用接上
//		Doc: doc, Resolver: readTag, // readTag 是 func(tag string) (flow.Value, bool)
//	})
//
// 位置是画面自身单位，如图纸上所示；视图放置元素与构建路径时按 zoom 缩放，
// 故任意窗口中比例不变。此处不读文件、不知协议：值来自 props.Resolver，
// 在视图构建时调用，标签均由调用方提供。
//
// 形状在元素的 Draw 中用 ui.Path 绘制，同一路径回答 HitTest，
// 指针只有画到之处才能点到三角形。管道在整屏一次 Draw 中绘制，
// 仅在有流动或画面过渡到操作员所求大小时才要帧。
//
// 本文件旁的 README.md 是作者指南：各调用的用途、管道如何找两端端口、
// 何者令其流动何者令其静止，以及画面如何从知晓协议的应用取数——本包不知该协议。
package flow
