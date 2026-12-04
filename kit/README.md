# kit

通用控件封装，依赖 MyGo 与 Onevra。

## 控件一览

| 函数 | 说明 |
| --- | --- |
| `Button` | Onevra 按钮 + 强制可访问名称 |
| `BusyButton` | 忙碌时禁用并叠加 Spinner |
| `IconButton` | ButtonGhost 安全路径，避免 IconButtonPlain 跨帧崩溃 |
| `Badge` | 修正工具条对齐的状态徽标 |
| `Segmented` / `DialogSegmented` | 基于 tabsx.Segment 的分段选择 |
| `Choose[T]` | 泛型选择器，可选搜索过滤 |
| `ChooseFixed[T]` | 固定宽度选择器（工具条场景） |
| `HoldDanger` | 两次点击确认，10 秒超时窗口 |
| `HScroll` | 横向滚动带，只在溢出时消费滚轮 |
| `EmptyState` | 空状态占位（图标由宿主传入） |
| `ChipRow` | 标签:值行 |
| `RailItem` | 纵向导航栏条目 |
| `SortRows[T]` | 表格列排序（降序溢出安全） |

## IconButton 示例

```go
iconBtn := kit.IconButton(c, lucide.Search(), "搜索", false)
iconBtn.Disabled(m.query == "")
```

`compact=true` 时尺寸约 20px，适合密集工具条。

## 注意

- 按钮本身不设 Key，在其父容器上设。
- 所有文案由宿主翻译后传入，空 label 触发 panic。
- `BusyButton` 只展示忙碌状态，不管理任务取消。
