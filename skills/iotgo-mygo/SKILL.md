---
name: iotgo-mygo
description: "IoTGo 桌面应用的 MyGo UI 设计系统，组件在 GPU 上用纯 Go 绘制。选型、查 props 与签名、或用本库写界面时使用。导入路径是 github.com/barryzxy/iotgo-mygo/<包名>。"
---

# iotgo-mygo

> IoTGo 桌面应用的 MyGo UI 设计系统，组件在 GPU 上用纯 Go 绘制。

## Setup

- 模块：`github.com/barryzxy/iotgo-mygo`
- 仓库内技能与规则：[usage.md](references/usage.md)
- 逐包签名（生成物）：[docs/api](../../docs/api/README.md)
- 活体：`go run ./examples/demo`

宿主 `go.mod`：

```
require github.com/barryzxy/iotgo-mygo v0.0.0
replace github.com/barryzxy/iotgo-mygo => ../iotgo-mygo
```

根视图 `theme.Apply` 一次（1.0 视图只跑一次，换主题档位要自己把子树重画一轮）；接 shell
的窗口把 `theme.For` 交给它的 `Theme` 钩子，换主题时外壳代劳重画页面与头部。
图标只走 `icon.Must("kebab")`。

## Workflow

1. 从下面的索引选件。分组对应导入包，包名就是 `github.com/barryzxy/iotgo-mygo/<包名>` 的最后一段。
2. 写代码前打开该包的 [docs/api](../../docs/api/README.md) 页面。页里是函数签名；字段与行为以源码里的中文文档注释为准，生成页里的英文句子可能滞后。
3. 只用页面和源码里写明的函数、Options 字段和变体。不要另造 `Size` 轴，不要再注册一套窗口快捷键，不要用函数表取图标。
4. 装配、主题、间距和测试的红线见 [usage.md](references/usage.md)。分层见 [packages.md](references/packages.md)。

## Index

### 指南

- [写界面时的规则](references/usage.md) — 1.0 装配、主题、信号、文案和间距。
- [分包与分层](references/packages.md) — tier、`motion` 与 `fx`、`Table` 与 `GridTable`、轨与页签怎么选。
- [图标](references/icons.md) — `icon` / `brand` / `flag`，以及动作该用哪个 kebab 名。
- [测试](references/testing.md) — `ui.NewTester` 与该写、不该写的测试。

### 基础

- [theme](../../docs/api/theme.md) — 设计语言。`Apply` 装到窗口，`Palette` / `Style` / `Metrics` / `Space` / `Inset*` 只读。
- [icon](../../docs/api/icon.md) — Lucide 1.88 的唯一入口。`Must` / `Filled` / `Names`，名字是 kebab。`View` 画调用方已有的 SVG。
- [brand](../../docs/api/brand.md) — 彩色服务商 logo。`Has` / `Get` / `Lookup` / `Names`。svg 默认为空，缺了就回退到线标。
- [flag](../../docs/api/flag.md) — 国旗与国家元数据。`Get` / `Lookup` / `CodeByName` / `Countries`。
- [sound](../../docs/api/sound.md) — 提示音。`Play` 按 cue 播放，`SetEnabled` / `SetVolume` 由宿主控制。
- [kit](../../docs/api/kit.md) — 跨包小件。`Click` / `WhenMoved` 管一次性反馈，`Press` / `Lift` / `Arrive` 管姿态，`Muted` 管次要文字。整页 `DynamicOn(rev)` 且通信在推 rev 时用 `Hold(rev.Get)` 挡弹层闪烁。
- [hotkey](../../docs/api/hotkey.md) — 键串解析与键帽。`Binding` / `Format` / `Caps` / `Tip`。窗口级登记用 `Bindings`，根视图只 `Dispatch` 一次。

### 版式与文字

- [layout](../../docs/api/layout.md) — 骨架。`AppFrame`、`Bar`、`ScrollArea`、`PageHeader`、`Card`、`Section`、`Tiles`、`AutoGrid`、`Accordion`、`Rail`。
- [typography](../../docs/api/typography.md) — 文字族。`Display`、`Heading`、`Title`、`Subtitle`、`Caption`、`Blockquote`、`BulletList`、`InlineCode`。
- [button](../../docs/api/button.md) — 按钮。`Button` 是唯一主干，`Variant` 换外观；`Solid`、`Outline`、`Ghost`、`Soft`、`TextButton`、`Destructive` 只是门面。另有 `IconButton`、`CopyButton`、`HoldButton`、`ShortcutButton`、`ConfirmButton`、`DownloadButton`、`DropdownButton`、`Fab`。
- [display](../../docs/api/display.md) — 展示。`Badge`、`Avatar`、`AvatarGroup`、`Chip`、`Stat`、`Placeholder`。键帽在 `typography.Kbd`。

### 输入

- [input](../../docs/api/input.md) — 字段。`TextField`、`TextArea`、`SearchField`、`PasswordField`、`NumberField`、`Autocomplete`、`Combobox`、`EditableText`、`SignaturePad`。
- [choice](../../docs/api/choice.md) — 选择。`Check`、`RadioGroup`、`Switch`、`Slider`、`Segmented`、`Dropdown`、`ChipChoice`、`FilterChips`。
- [form](../../docs/api/form.md) — 表单装配。`Field`、`SettingsPage`、`FormSection`、`Wizard`、`DirtyBar`、`ActionBar`、`Consent`。
- [datetime](../../docs/api/datetime.md) — 日期与时间。`Calendar`、`DateInput`、`DateRangePicker`、`TimePicker`、`AnalogClock`、`Countdown`。
- [color](../../docs/api/color.md) — 取色。`ColorPicker`、`ColorWell`、`HexField`、`Contrast`、`GradientEditor`。

### 反馈与浮层

- [feedback](../../docs/api/feedback.md) — 反馈。`Alert`、`Banner`、`Toaster`、`ToastCard`、`Progress`、`Spinner`、`Skeleton`、`EmptyState`。
- [overlay](../../docs/api/overlay.md) — 浮层。`Modal`、`AlertDialog`、`ConfirmDialog`、`DangerDialog`、`PopoverCard`、`ContextMenu`、`Menu`、`BottomSheet`、`CommandPalette`、`Drawer`。
- [motion](../../docs/api/motion.md) — 元素动效。进场、循环、手势、数字翻动。场景背景不要放这里。
- [fx](../../docs/api/fx.md) — 绘制期装饰。极光、粒子、描边、背景。和 `motion` 互不引用。

### 导航与壳

- [navigation](../../docs/api/navigation.md) — 导航。`TabBar` 是页签引擎，另有 `SideNav`、`NavRail`、`Breadcrumbs`、`Pagination`、`Steps`、`Commander`。
- [shell](../../docs/api/shell.md) — 窗口壳。`NewWindow` / `NewSidebar` 起窗，`Header` 与 `Gutter` 对齐标题槽，`CaptionRoom` 让开系统按钮。
- [appkit](../../docs/api/appkit.md) — 宿主聚合面。`QRCode`、`Hotkey`、`HotkeyInput`、`Choose`、`Tabs`、`RailItem`、`ActionButton`、`HoldDanger`。

### 数据与图

- [data](../../docs/api/data.md) — 表与列表。`Table` 手绘单元格；`GridTable` 用原生 `ui.Table`。另有 `SelectTable`、`Tree`、`Empty`、`ColumnPicker`。选型见 [packages.md](references/packages.md)。
- [chart](../../docs/api/chart.md) — 图表。`Bars`、`Area`、`Line`、`Pie`、`Sparkline`、`ChartCard`。
- [diagram](../../docs/api/diagram.md) — `Mermaid`，用 pele-go 画，不导入的程序不链接它。
- [flow](../../docs/api/flow.md) — 可视流程图。`Diagram` 展示，`NodeEditor` 编辑。
- [smithchart](../../docs/api/smithchart.md) — 史密斯圆图。`Chart` 填满布局所给区域，`FormatZ` 写读数。
- [media](../../docs/api/media.md) — 媒体。`AudioPlayer`、`Carousel`、`Gallery`、`Waveform`。

### 领域

每个包一条导入。完整件名在对应 API 页，不要按英文旧文档猜字段。

- [account](../../docs/api/account.md) — 登录、资料、会话、两步验证。
- [agent](../../docs/api/agent.md) — 提示框、思考态、模型选择、用量。
- [chat](../../docs/api/chat.md) — 消息、会话、输入条。
- [code](../../docs/api/code.md) — 代码块、diff、高亮。
- [content](../../docs/api/content.md) — 文章、Markdown、文档导航。
- [dashboard](../../docs/api/dashboard.md) — 指标卡、目标、异常。
- [desktop](../../docs/api/desktop.md) — 坞、菜单栏、通知中心、窗口框。
- [devtools](../../docs/api/devtools.md) — 日志、请求、追踪、部署。
- [files](../../docs/api/files.md) — 文件列表、上传、配额。
- [finance](../../docs/api/finance.md) — 账单、行情、转账。
- [game](../../docs/api/game.md) — 计时、经验、棋钟。
- [geo](../../docs/api/geo.md) — 地区选择、门店。
- [health](../../docs/api/health.md) — 健康记录与指标。
- [home](../../docs/api/home.md) — 家居设备与场景。
- [learn](../../docs/api/learn.md) — 填空、回忆、课程。
- [mail](../../docs/api/mail.md) — 收件、通知、来电。
- [marketing](../../docs/api/marketing.md) — 落地页、定价、页眉页脚。
- [project](../../docs/api/project.md) — 看板、议题、迭代。
- [schedule](../../docs/api/schedule.md) — 日历、预约、班次。
- [shop](../../docs/api/shop.md) — 购物车、商品、结算。
- [social](../../docs/api/social.md) — 动态、关注、个人主页。

### 逻辑件

这些包不画主界面，给上面的组件用。

- [ansi](../../docs/api/ansi.md)、[fuzzy](../../docs/api/fuzzy.md)、[formula](../../docs/api/formula.md)、[mdstream](../../docs/api/mdstream.md)、[series](../../docs/api/series.md)、[tileproj](../../docs/api/tileproj.md)、[tonal](../../docs/api/tonal.md)、[packager](../../docs/api/packager.md)。
