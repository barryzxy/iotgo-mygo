# appkit：宿主聚合层

把类目件组合成应用常用形态：下拉宽度档、高危二次确认、侧栏行、页签包装、
二维码与快捷键。不是叶子组件库，分层上属 tier 5，可向下 import 各叶子类目。

## 本层提供

| 入口 | 说明 |
|---|---|
| `Choose` / `ChooseFixed` / `ChooseSearch` / `ChooseSearchFixed` | 泛型值绑定下拉，底座是 `choice.Select[T]` |
| `Hold` / `Busy` / `PeekBusy` | 弹层开着时挡住整页重装（`kit` 的门面，只算本窗口） |
| `HoldDanger` | 两次点击 + 武装过期的高危确认 |
| `Tabs` | 把 `navigation.TabBar` 与回调包成宿主习惯结构 |
| `RailItem` / `RailItemTip` | 侧栏折成图标条时的一行 |
| `NavItem` / `NavExternal` / `NavChildRow` | 侧栏单行、外链行与二级行 |
| `NavMarkRow` / `NavMarkBox` | 给已画好的行或卡片补「路由选中」外观 |
| `QRCode` / `Hotkey*` / `ActionButton` | 二维码、快捷键展示与录入、表驱动动作按钮 |

```go
import "github.com/barryzxy/iotgo-mygo/appkit"
```
