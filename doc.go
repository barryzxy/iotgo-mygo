// Package iotgomygo 为 IoTGo 系列应用提供独立的原生 UI 组件库。
//
// # 包边界
//
// tabsx 只依赖 MyGo，提供页签、关闭/新增请求、插槽、滚动及键盘导航。
// kit 在 MyGo 和 Onevra 之上提供通用控件，不依赖任何应用内部包。
// theme 提供供 Onevra shell 安装的主题函数；控件始终读取 c.Theme()。
// 不包含协议、账户、数据库、全局语言状态或应用生命周期管理。
//
// # 本地接入
//
// 模块名暂为 iotgo-mygo。宿主 go.mod 可添加：
//
//	require iotgo-mygo v0.0.0
//	replace iotgo-mygo => ../iotgo-mygo
//
// 使用 iotgo-mygo/kit、iotgo-mygo/tabsx 和 iotgo-mygo/theme 导入所需包。
// 将来发布到远程仓库时，再统一设置实际模块路径和语义化版本。
// examples/gallery 是可编译运行的原生窗口示例：go run ./examples/gallery。
//
// # 生命周期与本地化
//
// ui.Element 和 tabsx.Result 只在当前构建轮有效，不可保存到应用模型。
// 状态保存在业务字段、ui.Handle 或 ui.Local；每个有状态控件使用稳定 c.Key。
// Onevra 按钮使用稳定的父容器身份，不在创建后再修改按钮 Key。
// 所有文案由宿主先翻译后传入；库不调用应用 T/Tf，不建立全局翻译器。
// 组件不发起后台任务，也不在视图中安装主题。
//
// # 来源与许可
//
// tabsx 及部分 kit/theme 封装抽自 tmai-iotgo-modbus，保留原项目 AGPL-3.0
// 许可证，见 LICENSE；MyGo 与 Onevra 作为 Go 模块依赖使用。
package iotgomygo
