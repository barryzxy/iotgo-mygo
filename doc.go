// Package iotgomygo 为 IoTGo 系列应用提供完整的原生 UI 设计系统库。
//
// # 核心原则
//
// 组件一律建在原生 github.com/egoist/mygo/ui 之上：布局用 ui.Row/Column/Grid/Box，
// 绘制/动画/命中/浮层/输入用原生 ui.Element 与原生控件，图表建在原生 ui/chart 上，
// 图标用原生 ui.MustParseSVG 解析。不依赖 Onevra / lobe-mygo / mygoui 的任何运行时，
// 它们仅作设计与 API 参考。
//
// 只有两处例外，且都被关在单个包里：diagram 用 pele-go（Mermaid 的 Go 移植）绘制，
// appkit 的 qrcode 用 rsc.io/qr。不导入这两个包的程序不会链接它们。
//
// # 包边界
//
// theme         token 层，本库自研：颜色按窗口从 c.Theme() 派生，度量、字阶、动效、
// 效果与投影作为「设计语言」在启动时用 Use 发布一次，组件只读不写。
// icon          唯一的图标入口：按 kebab 名取内嵌 Lucide（Must/Filled/Names）。
// appkit        宿主聚合面：qrcode、hotkey、Choose*、Tabs、Rail、高危确认等。
// kit           跨包共用的小件（Muted、IndexFold、Marked、Log 等）。
// layout        骨架与容器：AppFrame/Bar/ScrollArea/PageHeader/Card/Section/Collapsible/
// Tiles/AutoGrid 等布局容器。
// typography    文字族：Display/Heading/Title/Subtitle/Caption 及正文、代码、引用。
// button input choice form overlay feedback display data chart 等功能族各自成包，
// flow 是可视流程图（tier 4）；其余按领域分：account agent chat code color content
// 以及 dashboard datetime desktop devtools diagram files finance fx game geo health home
// learn mail marketing media motion navigation project schedule shop social sound 等。
//
// 不包含协议、账户、数据库、全局语言状态或应用生命周期管理。
//
// # 本地接入
//
// 模块路径为 github.com/barryzxy/iotgo-mygo。宿主 go.mod 可添加：
//
//	require github.com/barryzxy/iotgo-mygo v0.0.0  // 版本占位
//	replace github.com/barryzxy/iotgo-mygo => ../iotgo-mygo  // 本地路径
//
// 按上面的包名导入所需即可。主题由宿主安装：接 shell 的窗口把 theme.For 交给
// 它的 Theme 钩子（两个都是 func()，不接 *ui.Context）：
//
//	shell.NewWindow(shell.WindowOptions{ // 窗口示例
//		Theme:   func() *ui.Theme { return theme.For(theme.Options{Accent: &accent}) },
//		Content: func() { /* ... 绘制 ... */ },
//	})
//
// 自己开窗的宿主在根视图 theme.Apply 一次（装同一份主题是空操作）；1.0 的视图每个
// 窗口只跑一次，所以主题档位会变时要把重装放在会重画的那一块里（参考 examples/demo）。
//
// # 示例
//
// go run ./examples/demo 打开组件示例浏览器：三页——示例页用反射把注册表里的
// 导出件当场渲染成活控件，目录页可检索全部导出符号，主题页集中调明暗、强调色、
// 字号、圆角与音效并即时预览。两份数据由 go run ./tools/demogen 生成，改了组件
// 签名就重新生成。
//
// # 生命周期与本地化
//
// ui.Element 只在当前构建轮有效，不可保存到应用模型。跨帧状态存在业务字段或
// 视图外建好的 ui.Signal 里，结构交 ui.Show / ui.Dynamic / ui.For；有状态控件的
// 身份在元素建好之后用 .Key(...) 链上去（c.Key 在 1.0 已删）。主题由宿主安装
// （shell 的 Theme 钩子或根视图的 theme.Apply）；视图内部与组件都不调用
// SetTheme。所有文案由宿主先翻译后传入；库不调用应用 T/Tf，不建立全局翻译器。
// 组件不发起后台任务。
//
// # 来源与许可
//
// 随附的 icon/svg 是 Lucide 1.88.0（ISC，部分派生自 Feather，MIT）。
// 本仓库当前未附带许可证文件，但上述第三方素材的 MIT/ISC 文本要求随副本保留署名；
// 完整归因与许可文本见 NOTICE.md。
package iotgomygo
