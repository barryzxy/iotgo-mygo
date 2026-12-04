# iotgo-mygo

为 IoTGo 系列桌面应用提供通用的 MyGo / Onevra 组件封装。

## 环境要求

- Go 1.27.3 及以上
- CGO 可用（MyGo 需要原生绘图）

## 本地接入

在宿主 `go.mod` 中添加替换：

```
require iotgo-mygo v0.0.0
replace iotgo-mygo => ../iotgo-mygo
```

导入所需的包：

```go
import (
    "iotgo-mygo/kit"
    "iotgo-mygo/tabsx"
    "iotgo-mygo/theme"
)
```

## 包概览

| 包 | 说明 | 依赖 |
| --- | --- | --- |
| [tabsx](tabsx/) | 页签、关闭/新增请求、滚动及键盘导航 | MyGo |
| [kit](kit/) | 通用控件封装（按钮、选择器、确认门、布局工具） | MyGo + Onevra |
| [theme](theme/) | Shell 主题钩子，支持自定义强调色与细滚动条 | MyGo + Onevra |

## 运行示例

```sh
go run ./examples/gallery
```

示例展示全部组件，不访问网络、设备或数据库。

## 生命周期约定

- `ui.Element` 和 `tabsx.Result` 只在当前构建轮有效，**不可**保存到应用模型。
- 跨帧状态存入业务字段、`ui.Handle` 或 `ui.Local`。
- 有状态控件（选择器、分段、输入框等）之前先调用 `c.Key(key)`。
- Onevra 按钮本身不设 Key，Key 在其父容器上。

## 文案与国际化

库不调用任何 `T()` / `Tf()` 函数；宿主在调用时将字符串翻译完毕后传入。
`IconButton` 等可交互控件必须携带非空 label，否则触发 panic。

## 许可证

AGPL-3.0，见 [LICENSE](LICENSE)。与 [tmai-iotgo-modbus](../tmai-iotgo-modbus) 保持一致。
