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
// components 的 qrcode 用 rsc.io/qr。不导入这两个包的程序不会链接它们。
//
// # 包边界
//
// theme         token 层，本库自研：颜色每帧从 c.Theme() 派生，度量、字阶、动效、
// 效果与投影作为「设计语言」在启动时用 Use 发布一次，组件只读不写。
// icons/lucide  本库自研的图标函数表，每个返回 *ui.SVG，同名解析一次并缓存。
// components    本库独有件：qrcode、hotkey、hotkey_input。
// icon          按 kebab 名字取内嵌 SVG（icon.Must/Filled/Names），随组件包内置。
// kit           跨包共用的小件（Muted、IndexFold、Marked、Log 等）。
// layout        骨架与容器：AppFrame/Bar/ScrollArea/PageHeader/Card/Section/Collapsible/
// Tiles/AutoGrid。
// typography    文字族：Display/Heading/Title/Subtitle/Caption 及正文、代码、引用。
// button input choice form overlay feedback display data chart 等功能族各自成包，
// 其余按领域分：account agent chat code color content dashboard datetime desktop
// devtools diagram files finance fx game geo health home learn mail marketing
// media motion navigation project schedule shop social sound。
//
// 不包含协议、账户、数据库、全局语言状态或应用生命周期管理。
//
// # 本地接入
//
// 模块路径为 github.com/barryzxy/iotgo-mygo。宿主 go.mod 可添加：
//
//	require github.com/barryzxy/iotgo-mygo v0.0.0
//	replace github.com/barryzxy/iotgo-mygo => ../iotgo-mygo
//
// 按上面的包名导入所需即可，主题由宿主每帧安装：
//
//	mygo.NewWindow(mygo.WindowOptions{Content: ui.View(func(c *ui.Context) {
//		theme.Apply(c, theme.Options{Accent: &accent})
//		// ... 绘制
//	})})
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
// ui.Element 只在当前构建轮有效，不可保存到应用模型。状态保存在业务字段、
// ui.Handle 或 ui.Local；每个有状态控件使用稳定 c.Key。主题由宿主根视图（或
// shell）每帧安装；视图内部与组件都不调用 SetTheme。所有文案由宿主先翻译后
// 传入；库不调用应用 T/Tf，不建立全局翻译器。组件不发起后台任务。
//
// # 来源与许可
//
// 除 theme、components、icons 三处自研外，组件包源码按 CrychicUI（MIT）内置，
// 随附的 icon/svg 是 Lucide 1.58.0（ISC，部分派生自 Feather，MIT）；自研的
// icons/lucide 是 Lucide 1.70.0 的另一份副本。本仓库当前未附带许可证文件，
// 但上述第三方素材的 MIT/ISC 文本要求随副本保留署名；完整归因与许可文本见
// NOTICE.md。
package iotgomygo
