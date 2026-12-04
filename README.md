# iotgo-mygo

为 IoTGo 系列桌面应用提供自研的完整 MyGo UI 设计系统库。全部能力一律用原生
`github.com/egoist/mygo` 自研：不封装、不依赖、不转引任何第三方 UI 库。

## 环境要求

- Go 1.27.3 及以上
- 生产运行时仅需 `github.com/egoist/mygo` 与 `rsc.io/qr`（见 `go.mod`）

## 本地接入

在宿主 `go.mod` 中添加替换：

```
require github.com/barryzxy/iotgo-mygo v0.0.0
replace github.com/barryzxy/iotgo-mygo => ../iotgo-mygo
```

导入所需的包：

```go
import (
    "github.com/barryzxy/iotgo-mygo/theme"
    "github.com/barryzxy/iotgo-mygo/icons/lucide"
    "github.com/barryzxy/iotgo-mygo/components"
    "github.com/barryzxy/iotgo-mygo/date"
    "github.com/barryzxy/iotgo-mygo/chart"
)
```

## 包概览

| 包 | 说明 | 依赖 |
| --- | --- | --- |
| [theme](theme/) | 语义 token 层：颜色/间距/字阶/圆角/状态色/分类色，桥接原生 `c.Theme()` | MyGo |
| [icons/lucide](icons/lucide/) | 内置 Lucide 图标：`func Xxx() *ui.SVG`，由本库解析 SVG path 数据 | MyGo |
| [components](components/) | 基础组件：表单/浮层/拖拽面板/输入件（ComboBox/Statistic/Kbd/…） | MyGo + theme + icons |
| [date](date/) | 日历与日期/时间族：Calendar/Range/DateField/TimeField/DatePicker/RangePicker | MyGo + theme + icons |
| [chart](chart/) | 图表族 v1：直角系/极角系/工具，建在原生 `ui/chart` 上 | MyGo + theme |
| [tabsx](tabsx/) | 页签、关闭/新增请求、滚动及键盘导航 | MyGo |

## 运行示例

```sh
go run ./examples/gallery
```

示例逐族演示主题切换、图标、新基础件、表单、日期族与图表族，不访问网络、设备或数据库。

## 生命周期约定

- `ui.Element` 和 `tabsx.Result` 只在当前构建轮有效，**不可**保存到应用模型。
- 跨帧状态存入业务字段、`ui.Handle` 或 `ui.Local`。
- 有状态控件（选择器、分段、输入框等）之前先调用 `c.Key(key)`。

## 文案与国际化

库不调用任何 `T()` / `Tf()` 函数；宿主在调用时将字符串翻译完毕后传入。
日期族的月份/星期名走 `date.Locale`（内置中英文），避免引入业务翻译。
`IconButton` 等可交互控件必须携带非空 label，否则触发 panic。

## 许可证

AGPL-3.0，见 [LICENSE](LICENSE)。第三方素材与归因见 [NOTICE.md](NOTICE.md)。
