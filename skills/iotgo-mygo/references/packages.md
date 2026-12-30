# 分包与分层

本库各组件包按 tier 组织，由 `internal/archtest` 在 CI 校验（权威来源是
`internal/archtest/rules_test.go` 的 `tiers` / `ours`）：

1. **只允许向下 import**：被依赖包的 tier 必须 `<` 依赖方（`to < from`）。
2. **每个含 `.go` 的目录都必须在 tier 表登记**，否则报 "package not in a tier"。
   新包没登记，`go test ./internal/...` 当场红，不用等人提醒。
3. **类目包（tier 2–5，且不在 `ours`，见 `isCategory`）的组件签名**：一文件最多一个导出无接收者函数；
   不得再收 `*ui.Context`（体内用 `ui.Current()`）；若带 Options，类型名为 `<件名>Options`
   且处于末位（或倒数第二 + 尾 `func()`）；返回 `ui.Element`；恰好一个导出函数时文件名 =
   件名的 snake_case（按 `snake()`：`KPIGrid` 只能放在 `kpi_grid.go`）。
   `ours` 包（如 `appkit`、`shell`、`smithchart`、`flow`、`notebook`）免签名/一文件一导出件规矩，
   仍受分层约束。

## tier 一览

| tier | 角色 | 包 |
| --- | --- | --- |
| 0 | 资产 / 音效 / 主题 token | `theme`*、`sound`、`icon`、`brand`、`flag`，根包 `.`* |
| 1 | 纯逻辑（非类目，免签名规则） | `kit`、`series`、`ansi`、`tonal`、`fuzzy`、`formula`、`mdstream`、`tileproj`、`hotkey`、`packager`*、`notes`、`uitest`* |
| 2 | 版式与基础件 | `layout`、`typography`、`button`、`display` |
| 3 | 输入、反馈与动效 | `input`、`choice`、`feedback`、`motion`、`fx` |
| 4 | 结构容器 / 可视结构 | `form`、`datetime`、`color`、`navigation`、`overlay`、`data`、`chart`、`media`、`diagram`、`smithchart`*、`flow`* |
| 5 | 领域件 + 宿主聚合面 | 聚合：`appkit`*；领域：`chat`、`agent`、`code`、`files`、`shop`、`finance`、`dashboard`、`schedule`、`project`、`mail`、`social`、`account`、`devtools`、`game`、`learn`、`health`、`home`、`marketing`、`content`、`desktop`、`geo`、`software`*、`tmaitools`* |
| 6 | 窗口壳与拼合层 | `shell`*、`toolkit`、`block`、`tools`*、`tools/demogen`*、`tools/genshots`* |
| 7 | 整页与整窗 | `notebook`*、`screen` |
| 8 | 演示宿主 | `examples`*、`examples/demo`* |

带 `*` 的在 `ours` 表里（本仓自研目录，沿用本仓的注释与文件组织习惯）：`.`、`theme`、
`internal`、`internal/archtest`、`appkit`、`examples`、`examples/demo`、`tools/demogen`、
`tools/genshots`、`packager`、`shell`、`smithchart`、`flow`、`software`、`tmaitools`、`notebook`。
理由都写在 `rules_test.go` 的注释里，一句话版：它们的公开面不是「一族返回 `ui.Element` 的件」——
`smithchart` 交的是阻抗几何，`flow` 交的是 DSL 与文档模型，`software`/`tmaitools`/`notebook`
交的是「一整页/一整窗的状态机」。分层照样守。

`uitest` 也在 tier 1，但 `checkImports` 对它另开口子：它是测试助手，不进生产构建，
放低一层才能让组件包的**包内**测试够得到它。

## 1.0 专属守卫（`migrated1_0`）

四条守卫盯的是「退回立即模式」的写法，**只对 `migrated1_0` 名单里的包启用**：

- `legacyPoll`：元素上的零参轮询读法（`Clicked`/`Hovered`/`Pressed`/`Changed`/`Submitted`/`PressedOutside`/`HandleInput`）——换成 `On*` 事件或 `s.Hover` 外观属性。
- `goneAPIs`：`ui.Local`、`ui.Handle`、`ui.ElementTransition`、`ui.Drop`、`ui.DragOver`，以及 `ui.X(c, …)` 这种把窗口上下文当第一个实参的形状。
- `silent`：能编译但画面悄悄错——`style.Color` 字面量（用 `s.RGB`/`s.Hex`）、对 `s.Palette` 符号色做 `Mix`/`Over`（混出来是黑的）、零值 `ui.Matrix`（用 `ui.Identity`/`Translation`/`Rotation`）。
- `cueWatch`：在 `ui.Watch` 的 apply 直接体内出声——`Watch` 登记那一趟就跑一次 apply 且 `prev` 是零值，整页重装会每轮补一声；一次性反馈写进 `kit.WhenMoved`。

它是「完成即纳入持续保护」的闸门，不是迁移进度表：进行中的包必然还留着旧写法，全量启用
会把门禁变成噪音。每扫平一个包就把它加进 `migrated1_0`，改完跑 `go test ./internal/...`。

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
- `notes` → `golang.org/x/image/webp`（blank import，让 `SniffImage` 的 `DecodeConfig` 认识 webp 魔数）

除这几处，库的编译期依赖只有 `github.com/egoist/mygo`。

## 落位原则

- 纯算术 / 解析放 **tier 1**；UI 只做绘制与事件。
- 动效 → `motion`；色板/取色 → `color`；跨域聚合 → `appkit`；跨两三个类目包的成品块 → `block`；
  整页 → `screen`；整扇窗 → `notebook`（存储与算式仍在 `notes`）。
- 新顶层包必须登记进 `tiers`（必要时进 `ours`），并补 `docs/api/<包>.md`（跑 `make gen`）。
- 同时把新目录名补进 `Makefile` 的 `GODIRS`：它只喂 `make fmt`（`gofmt -w`）与 `make migrate-check/apply`。
  格式本身的红不靠这张表——`fmt-check` 跑的是 `internal/archtest` 的 `TestGoFormat`，按目录全扫；
  `vet` 也是 `mygo vet .` 整模块。所以漏登记不会静默变红，只是那一个目录没人帮你格式化。
