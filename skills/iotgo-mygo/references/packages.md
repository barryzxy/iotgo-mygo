# 分包与分层

本库各组件包按 tier 组织，由 `internal/archtest` 在 CI 校验（权威来源是
`internal/archtest/rules_test.go` 的 `tiers` / `ours`）：

1. **只允许向下 import**：被依赖包的 tier 必须 `<` 依赖方（`to < from`）。
2. **每个含 `.go` 的目录都必须在 tier 表登记**，否则报 "package not in a tier"。
3. **类目包（tier 2–5，且不在 `ours`）的组件签名**：一文件最多一个导出无接收者函数；
   不得再收 `*ui.Context`（体内用 `ui.Current()`）；若带 Options，类型名为 `<件名>Options`
   且处于末位（或倒数第二 + 尾 `func()`）；返回 `ui.Element`；恰好一个导出函数时文件名 =
   蛇形件名。`ours` 包（如 `appkit`、`shell`、`smithchart`、`flow`）免签名/一文件一导出件规矩，
   仍受分层约束。

## tier 一览

| tier | 角色 | 包 |
| --- | --- | --- |
| 0 | 资产 / 音效 / 主题 token | `theme`、`icon`、`brand`、`flag`、`sound` |
| 1 | 纯逻辑（非类目，免签名规则） | `kit`、`series`、`ansi`、`tonal`、`fuzzy`、`formula`、`mdstream`、`tileproj`、`hotkey`、`packager` |
| 2 | 版式与基础件 | `layout`、`typography`、`button`、`display` |
| 3 | 输入、反馈与动效 | `input`、`choice`、`feedback`、`motion`、`fx` |
| 4 | 结构容器 / 可视结构 | `form`、`datetime`、`color`、`navigation`、`overlay`、`data`、`chart`、`media`、`diagram`、`smithchart`、`flow` |
| 5 | 领域件 + 宿主聚合面 | 领域：`account`、`agent`、`chat`、…；聚合：`appkit` |
| 6 | 窗口壳与工具 | `shell`、`tools`、`tools/demogen`、`tools/genshots` |
| 7 | 演示宿主 | `examples`、`examples/demo` |

## motion vs fx

- **`motion`**：元素级动效（进场、循环、手势、数字翻动），Keyframes / Animated。
- **`fx`**：绘制期场景与装饰（背景、粒子、描边、shader），scene + Draw。
- 两者同属 tier 3，互不 import；按管线选用，不要合成一包。

## Rail / Tabs 选型

- **整条图标轨、选中指示滑块**：`layout.Rail`。
- **窄轨、图标下带文字**：`navigation.NavRail`。
- **折叠侧栏里的单独一行**（路由自己排、行间可插分组）：`appkit.RailItem` / `RailItemTip`。
- **页签引擎**：`navigation.TabBar`。`appkit.Tabs` 只是把它收成宿主习惯的返回值，不是第二套页签。

## Table vs GridTable（`data`）

- **`Table`**：手绘轻表 + `Column`；适合自定义单元格。支持 `Density`、`Fill`、`Sorted`、
  列 `ID`/`Sortable`。
- **`GridTable`**：内核 `ui.Table`；列宽拖拽、横滚、虚拟化与 a11y 更强。列用 `ui.TableColumn`；
  同样支持 `Density`（映射到 `RowHeight`）与 `Fill`/`Sorted`。网格线默认就画（`Grid` 零值 `GridLines`），
  要素面的表写 `Grid: data.GridPlain`，见 README「表格的网格线」。
- 周边（`TableToolbar`、`Facets`、`ColumnPicker`）由应用拼装，不焊死成一页组件。

## 依赖例外

- `appkit` 的二维码 → `rsc.io/qr`
- `diagram` → `pele-go`（Mermaid）

## 落位原则

- 纯算术 / 解析放 **tier 1**；UI 只做绘制与事件。
- 动效 → `motion`；色板/取色 → `color`；跨域聚合 → `appkit`。
- 新顶层包必须登记进 `tiers`（必要时进 `ours`）。
