---
name: iotgo-mygo
description: "IoTGo 桌面应用的 MyGo UI 设计系统，66 个顶层包（65 个有生成的 API 页）、组件在 GPU 上用纯 Go 绘制。选型、查签名与 Options 字段、写界面、迁移旧组件库、补组件测试或接宿主时使用。导入路径是 github.com/barryzxy/iotgo-mygo/<包名>。"
---

# iotgo-mygo

> IoTGo 桌面应用的 MyGo UI 设计系统，组件在 GPU 上用纯 Go 绘制。

## Setup

- 模块：`github.com/barryzxy/iotgo-mygo`（Go 1.27.3+；本库 pin MyGo `v1.0.0-beta.15`）
- 编译期依赖只有 `github.com/egoist/mygo`，三处按包隔离的例外：`appkit` 二维码用 `rsc.io/qr`、`diagram` 用 `pele-go`、`notes` 白导入 `golang.org/x/image/webp`
- 本技能自带的参考都在 [references/](references/)（相对本目录）；**下面索引里的其余链接一律按库根相对**（`docs/api/theme.md`、`uitest/uitest.go`）：在库里读到本文件时库根就是当前目录，在宿主里读它时先问一句
  `go list -m -f '{{.Dir}}' github.com/barryzxy/iotgo-mygo`（宿主 `go.mod` 的 `replace => ../iotgo-mygo` 就是它）
- 逐包签名（`tools/demogen` 生成，勿手改）：[docs/api/README.md](docs/api/README.md)
- 活体：`go run ./examples/demo`（加 `-stats` 只报三份数据条数就退出）

宿主 `go.mod`：

```
require github.com/barryzxy/iotgo-mygo v0.0.0
replace github.com/barryzxy/iotgo-mygo => ../iotgo-mygo
```

主题由宿主安装：接 `shell` 的窗口把 `theme.For` 交给它的 `Theme` 钩子（交回的主题与上一份不等时，
壳会把页面与头部重画一轮）；自己开窗的在根视图 `theme.Apply` 一次。1.0 的视图只装配一轮，
换档位要自己把子树重装。图标只走 `icon.Must("kebab")`。

## Workflow

1. 从下面的索引选件。分组对应导入包，包名就是 `github.com/barryzxy/iotgo-mygo/<包名>` 的最后一段。
2. 写代码前打开该包的 [docs/api/README.md](docs/api/README.md) 页面。页里是签名与 Options 字段；行为以源码里的
   中文文档注释为准，生成页里的英文句子可能滞后。件注释里写了 `Usage:` 的，生成页直接带一段示例。
   生成页只扫函数、类型与常量，**不列包级 `var`**（`brand.Known`、`flag.Countries`、`theme` 的
   `SoftFill` 一族都在 var 里），页里查不到不等于没有，去源码对一眼。
3. 只用页面和源码里写明的函数、Options 字段和变体。一个件最多**一根外观轴**：别另造 `Size`（尺寸由
   `theme.Space`/`Height`/`ControlPadY` 缩放），别在控件上各自听键（派发只归 `hotkey.Bindings.Dispatch`），
   别用函数表取图标，别为一次调用在宿主新造一件。
4. 改了导出件就 `make gen` 重生成 `docs/api` 与 demo 的 catalog/registry；提交前 `make check`
   （build + test + fmt-check + gen-check + vet），红线由 `internal/archtest` 守着。
5. 装配、主题、信号、间距与 panic 的红线见 [usage.md](references/usage.md)。分层与选型见
   [packages.md](references/packages.md)，图标见 [icons.md](references/icons.md)，测试见 [testing.md](references/testing.md)。

## Index

### 指南

- [写界面时的规则](references/usage.md) — 1.0 装配、主题、信号、文案和间距。
- [分包与分层](references/packages.md) — tier、`motion` 与 `fx`、`Table` 与 `GridTable`、轨与页签怎么选。
- [图标](references/icons.md) — `icon` / `brand` / `flag`，以及动作该用哪个 kebab 名。
- [测试](references/testing.md) — `uitest.Open` 与该写、不该写的测试。

### 基础

- [theme](docs/api/theme.md) — 设计语言。`Apply`/`For`/`Base` 装主题，`Palette` / `Style` / `Metrics` /
  `Space` / `Height` / `Inset*` / `ControlPadY` 只读取数。颜色派生走 `AccentSoft` 一族与 `Shares`
  （`SoftFill`/`RaiseFace`/`StrongLine`/`NudgeInk`），投影走 `Cast(layer)`/`Paint`，同心圆角走
  `Inner`/`InnerRadius`，强调色族是 `Accents()` + `Options.Family`。
- [icon](docs/api/icon.md) — Lucide 1.88 的唯一入口。`Must` / `Filled` / `Names`，名字是 kebab。`View` 画调用方已有的 SVG。
- [brand](docs/api/brand.md) — 彩色服务商 logo。`Has` / `Get` / `Lookup` / `Names` + `Brand{ID,Name,Docs}`；种子名单是包级变量 `Known`。svg 默认为空，缺了就回退到线标。
- [flag](docs/api/flag.md) — 国旗与国家元数据。`Get` / `Has` / `Lookup` / `CodeByName` / `Names` / `Gallery` + `Country{Code,Name,Region}`；名单变量是 `Countries`。
- [sound](docs/api/sound.md) — 提示音。`Play` 按 cue 播放，`SetEnabled` / `SetVolume` 由宿主控制。
- [kit](docs/api/kit.md) — 跨包小件。`Click` / `WhenMoved` 管一次性反馈，`Press` / `Lift` / `Arrive` 管姿态，`Muted` 管次要文字，`MirrorPtr` 把宿主指针镜像成信号，`EveryTick` 是合法的轮询口。整页 `DynamicOn(rev)` 且通信在推 rev 时用 `Hold(rev.Get)` 挡弹层闪烁（`appkit.Hold` 是同一件的门面），弹层侧靠 `TrackOpen` 登记。
- [hotkey](docs/api/hotkey.md) — 键串解析、键帽与动作表。`Binding` / `Format` / `Kind` / `Plain` / `Caps` / `Tip` / `Badge` / `Float`；窗口级动作登记成 `NewBindings(actions…)`，把 `Dispatch()` 包在根视图那一个组件里——它**不返回**触发的动作 ID，通知写在 `Action.Run`。

### 版式与文字

- [layout](docs/api/layout.md) — 骨架。`AppFrame`、`Bar`、`ScrollArea`、`PageHeader`、`Card`、`Section`、`Tiles`、`AutoGrid`、`Accordion`、`Rail`、`TriPane`、`ControlStack`、`Frame`、`Inset`。
- [typography](docs/api/typography.md) — 文字族。`Display`、`Heading`、`Title`、`Subtitle`、`Caption`、`Blockquote`、`BulletList`、`InlineCode`、`Kbd`、`Text`（内容过渡是 `TextOptions.Transition`，默认关）。
- [button](docs/api/button.md) — 按钮。`Button` 是唯一主干，`Variant` 换外观；`Solid`、`Outline`、`Ghost`、`Soft`、`TextButton`、`Destructive` 只是门面。另有 `IconButton`、`CopyButton`、`HoldButton`、`ShortcutButton`、`ConfirmButton`、`DownloadButton`、`DropdownButton`、`PopoverMenuButton`、`Fab`。挂键串用 `ButtonOptions.Keys` / `IconButtonOptions.Keys`。
- [display](docs/api/display.md) — 展示。`Badge`、`Avatar`、`AvatarGroup`、`Chip`、`Stat`、`Placeholder`。键帽在 `typography.Kbd`。

### 输入

- [input](docs/api/input.md) — 字段。裸框是 `TextInput`（`TextInputOptions.LeadingIcon` 收 kebab 名），带标题的 `TextField`、`IntegerField`（`NoLabel`/`OutOfRange`/`NoRangeWarn` 管工具条那一行）、`NumberInput`（绑 `*ui.Signal[float64]`）、`TextArea`、`SearchField`、`PasswordField`、`Autocomplete`、`Combobox`、`EditableText`、`ColorField`、`FindBar`、`SignaturePad`。
- [choice](docs/api/choice.md) — 选择。`Check`、`RadioGroup`、`Switch`、`SwitchOnly`、`Slider`、`Segmented`、`Dropdown`、`ChipChoice`、`FilterChips`。
- [form](docs/api/form.md) — 表单装配。`Field`、`Fieldset`、`SettingsPage`、`SettingsItem`/`Setting`（`Stacked`、`Toggle`）、`FormSection`、`Wizard`、`DirtyBar`、`ActionBar`、`Consent`。
- [datetime](docs/api/datetime.md) — 日期与时间。`Calendar`、`DateInput`、`DateRangePicker`、`TimePicker`、`AnalogClock`、`Countdown`。
- [color](docs/api/color.md) — 取色。`ColorPicker`、`ColorWell`、`HexField`、`Contrast`、`GradientEditor`。

### 反馈与浮层

- [feedback](docs/api/feedback.md) — 反馈。`Alert`、`Banner`、`Toaster`、`ToastCard`、`Progress`、`Spinner`、`Skeleton`、`EmptyState`、`LoadingVeil`、`Beacon`。
- [overlay](docs/api/overlay.md) — 浮层。`Modal`（`ModalOptions.WidthOf` 让面板宽跟着宿主读数走）、`AlertDialog`、`ConfirmDialog`、`DangerDialog`、`PopoverCard`、`AnchorMenu`、`ContextMenu`、`Menu`/`MenuState`/`MenuItem`、`BottomSheet`、`CommandPalette`、`Drawer`。
- [motion](docs/api/motion.md) — 元素动效。进场、循环、手势、数字翻动。场景背景不要放这里。
- [fx](docs/api/fx.md) — 绘制期装饰。极光、粒子、描边、背景。和 `motion` 互不引用。

### 导航与壳

- [navigation](docs/api/navigation.md) — 导航。`TabBar` 是页签引擎（`TabItem.Icon` 是 kebab 字符串），另有 `SideNav`、`NavRail`、`NavItem`、`Breadcrumbs`、`Pagination`、`Steps`、`Commander`、`Sitemap`。
- [shell](docs/api/shell.md) — 窗口壳。`NewWindow` / `NewSidebar` 起窗（返回 `*Frame`），`Header` 与 `Gutter` 对齐标题槽，`CaptionRoom` 让开系统按钮。内容顶部由壳垫，宿主别再按 `shell.Header()` 补一段；头部右端插槽是 `SidebarOptions.HeaderActions`，整页顶到窗最上是 `ContentBehindHeader`。
- [appkit](docs/api/appkit.md) — 宿主聚合面。`QRCode`、`Hotkey`、`HotkeyInput`、`Choose*`/`ChooseOptions`、`Tabs`、`RailItem`/`RailItemTip`、`NavItem`/`NavChildRow`、`ActionButton`（表驱动，标签键串禁用回调都取自 `hotkey.Action`）、`HoldDanger`、`Hold`。

### 数据与图

- [data](docs/api/data.md) — 表与列表。`Table` 手绘单元格；`GridTable` 用原生 `ui.Table`（`Grid` 零值即画网格线，要素面写 `data.GridPlain`；列序列宽跨帧活下来要传 `Columns`，滚动条常驻是 `KeepBars`）。另有 `VirtualList`（`State`/`Keys`/`Submitted`）、`GridView`、`SelectTable`、`Tree`、`ColumnPicker`。选型见 [packages.md](references/packages.md)。
- [chart](docs/api/chart.md) — 图表。`Bars`、`Area`、`Line`、`Pie`、`Sparkline`、`ChartCard`。
- [diagram](docs/api/diagram.md) — `Mermaid`，用 pele-go 画，不导入的程序不链接它。
- [flow](docs/api/flow.md) — 可视流程图。`Diagram` 展示，`NodeEditor` 编辑。
- [smithchart](docs/api/smithchart.md) — 史密斯圆图。`Chart` 填满布局所给区域，`FormatZ` 写读数。
- [media](docs/api/media.md) — 媒体。`AudioPlayer`、`Carousel`、`Gallery`、`Waveform`。

### 领域

每个包一条导入。完整件名在对应 API 页，不要按英文旧文档猜字段。

- [account](docs/api/account.md) — 登录、资料、会话、两步验证。
- [agent](docs/api/agent.md) — 提示框、思考态、模型选择、用量。
- [chat](docs/api/chat.md) — 消息、会话、输入条。
- [code](docs/api/code.md) — 代码块、diff、高亮。
- [content](docs/api/content.md) — 文章、Markdown、文档导航。
- [dashboard](docs/api/dashboard.md) — 指标卡、目标、异常。
- [desktop](docs/api/desktop.md) — 坞、菜单栏、通知中心、窗口框。
- [devtools](docs/api/devtools.md) — 日志、请求、追踪、部署。
- [files](docs/api/files.md) — 文件列表、上传、配额。
- [finance](docs/api/finance.md) — 账单、行情、转账。
- [game](docs/api/game.md) — 计时、经验、棋钟。
- [geo](docs/api/geo.md) — 地区选择、门店。
- [health](docs/api/health.md) — 健康记录与指标。
- [home](docs/api/home.md) — 家居设备与场景。
- [learn](docs/api/learn.md) — 填空、回忆、课程。
- [mail](docs/api/mail.md) — 收件、通知、来电。
- [marketing](docs/api/marketing.md) — 落地页、定价、页眉页脚。
- [project](docs/api/project.md) — 看板、议题、迭代。
- [schedule](docs/api/schedule.md) — 日历、预约、班次。
- [shop](docs/api/shop.md) — 购物车、商品、结算。
- [social](docs/api/social.md) — 动态、关注、个人主页。

### 成页与货架

这些不是一族件，而是一整页或一扇窗，公开面是状态机加纯函数，签名规则对它们不适用（见 `ours` 表）。

- [notes](docs/api/notes.md) — 笔记本的真本与算式：`Library`/`Store` 的读写合并、`Blocks`/`Outline` 的块级算式、`Flatten`/`MoveNote` 的树、`ParseWikiRefs`/`Backlinks` 的双链、`LibraryZip` 导出。不画界面，只依赖标准库（外加 x/image 的 webp）。
- [notebook](docs/api/notebook.md) — 笔记本那一扇窗：`New(Options) *Book` + `Book.Window`。存储与算式在 `notes`，宿主经 `Options` 注入目录、文案、日志、主题与重绘。
- [software](docs/api/software.md) — 软件分享货架整页：`New(Options)` 建状态、`Page()` 交给宿主画、`Take` 下载/安装。会话与 HTTP 走 `Cloud`（平台服务可用自带的 `NewPortal`），开窗与 toast 仍归宿主。
- [tmaitools](docs/api/tmaitools.md) — 小工具箱那一页：`Page(section, tool, groups, PageOptions)` 画左栏分节、中栏列表、右面板区；目录是纯数据，宿主 append 一条 `Tool` 就多一件。
- [toolkit](docs/api/toolkit.md) — 内置目录：`Builtin(Options)` 把 `tmaitools` 那四十二件连同 `code` 现成的 Base64/JSON/SHA-256/Unix 时间/正则拼成 `[]tmaitools.Group`，给人看的字都过一遍 `Options.T`。
- [block](docs/api/block.md) — 跨两三个类目包拼成的成品块：`StatusPage`、`ReleaseGate`、`DeployPipeline`、`LatencyTable`、`ReviewPanel`、`TeamDirectory`。
- [screen](docs/api/screen.md) — 整页：`AdminDesk`（侧栏 + 工具条 + 表 + 分页）、`MonitorWall`（大屏分格）、`SettingsWindow`（设置窗那一整页）。

### 逻辑件

这些包不画主界面，给上面的组件用。

- [ansi](docs/api/ansi.md)、[fuzzy](docs/api/fuzzy.md)、[formula](docs/api/formula.md)、[mdstream](docs/api/mdstream.md)、[series](docs/api/series.md)、[tileproj](docs/api/tileproj.md)、[tonal](docs/api/tonal.md)、[packager](docs/api/packager.md)。
- [uitest](uitest/uitest.go) — 组件测试助手（无 API 页，读源码）。`Open`/`OpenAt` 收尾核对四项反应性报告；只许 `_test.go` import。
