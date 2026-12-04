// Package iotgomygo 为 IoTGo 系列应用提供自研的原生 UI 设计系统库。
//
// # 核心原则
//
// 全部功能只用原生 github.com/egoist/mygo/ui 能力实现：布局用 ui.Row/Column/Grid/Box，
// 绘制/动画/命中/浮层/输入用原生 ui.Element 与原生控件，图表建在原生 ui/chart 之上，
// 图标用原生 ui.MustParseSVG 解析。不依赖 Onevra / lobe-mygo / mygoui 任何运行时；
// 它们仅作设计参考，Lucide 只取其 SVG path 数据。
//
// # 包边界
//
// theme    token 层：颜色每帧从 c.Theme() 派生，度量、字阶、动效、效果与投影
// 作为「设计语言」在启动时用 Use 发布一次，组件只读不写。
// icons/lucide  内置 Lucide 图标，每个返回 *ui.SVG，同名的解析一次并缓存。
// components    基础组件（含浮层、拖拽面板），读 theme token 与 lucide 图标。
// date          日历与日期/时间族，含状态机与键盘导航。
// chart         图表族，建在原生 ui/chart 上。
// navigation    导航族：页签栏（原 tabsx）、分页、可拖拽侧边导航。
// 不包含协议、账户、数据库、全局语言状态或应用生命周期管理。
//
// # 本地接入
//
// 模块路径为 github.com/barryzxy/iotgo-mygo。宿主 go.mod 可添加：
//
//	require github.com/barryzxy/iotgo-mygo v0.0.0
//	replace github.com/barryzxy/iotgo-mygo => ../iotgo-mygo
//
// 按 iotgo-mygo 下的 theme、icons/lucide、components、date、chart、navigation 导入所需包。
// examples/gallery 是可编译运行的原生窗口示例：go run ./examples/gallery。
//
// # 生命周期与本地化
//
// ui.Element 及各组件返回的 Result 只在当前构建轮有效，不可保存到应用模型。
// 状态保存在业务字段、ui.Handle 或 ui.Local；每个有状态控件使用稳定 c.Key。
// 主题由宿主根视图（或 shell）每帧安装；视图内部与组件都不调用 SetTheme。
// 所有文案由宿主先翻译后传入；库不调用应用 T/Tf，不建立全局翻译器。
// 组件不发起后台任务。
//
// # 来源与许可
//
// 本库封装抽自 tmai-iotgo-modbus，保留原项目 AGPL-3.0 许可证，见 LICENSE。
// icons/lucide 的图标数据源自 Lucide（ISC），生成形态参考 lobe-mygo（ISC）；
// 语义 token 与部分组件设计参考 mygoui（MIT）。第三方素材归因见 NOTICE.md。
package iotgomygo
