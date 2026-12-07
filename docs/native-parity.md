# 与 MyGo 原生 ui 的件对比（升级参考线）

基线：`github.com/egoist/mygo@v0.11.1` 的 `ui` 包公开构造器（实测 178 个导出函数，
其中件级构造器约 90 个，其余为内核、布局基元与工具）。原生每件的权威说明在
mygo 模块 `docs/ui/<kebab>.md` 与 `ui/` 包源码 doc comment；库内每件的权威说明在
本仓 `docs/api/<包>.md`（demogen 生成）与包源码。

本表的角色：**mygo 升级时按此表逐族对齐**。规矩见 README「组件边界口径」：
每族必须先有原生语义的锚点件（名字跟原生），其余都是锚点之上的扩展。

## 三种关系

- **锚点**：与原生件语义一一对应，名字跟原生；原生加了能力，先加到锚点。
- **扩展**：建在锚点/内核之上的变体、门面、数据驱动壳；原生更新时按需跟进。
- **直用**：原生基元与内核，本库不包装，宿主照 MyGo 习惯直接调用。

## 锚点对比表

### 按钮（原生 → button）

| 原生 | 库内锚点 | 同族扩展 / 备注 |
| --- | --- | --- |
| `Button(c, label)` / `ButtonBase` | `button.Button` | Solid/Ghost/Outline/Soft/Pill 门面；引擎是 ButtonBase |
| `Toggle(on *bool, label)` | `button.Toggle` | 按下保持态；文件名 toggle.go |
| `MenuButton(label, build func(m *ui.Menu))` | `button.MenuButton` | 本轮新增锚点 |
| `SplitButton(...)` | `button.SplitButton` | DropdownButton 是同族扩展 |
| `PrimaryButton` / `PrimarySplitButton` | `button.PrimaryButton` / `button.PrimarySplitButton` | 原生名门面：委托 Solid/SplitButton；原生返回 parts，库保持 (root, main) 对 |
| `PopoverMenuButton` | `button.PopoverMenuButton` | 菜单画在窗口层；Options 是 ui.PopoverMenuButtonOptions 别名（At/Self 锚点） |
| `BackButton` / `ForwardButton` | `button.ArrowButton` 承载 | 浏览器 chrome 归 shell/header |

### 选择（原生 → choice，除标注外）

| 原生 | 库内锚点 | 同族扩展 / 备注 |
| --- | --- | --- |
| `Checkbox(label, checked *bool)` / `CheckboxBase` / `CheckboxState` | `choice.Check` | TriCheck、CheckCard 是扩展 |
| `Switch(on *bool, label)` / `SwitchBase` | `choice.Switch` | LabeledSwitch/SwitchOnly 扩展 |
| `ToggleGroup(fn)` | `choice.ToggleSet` | ToggleRow 扩展 |
| `RadioGroup(labels, selected *int)` | `choice.RadioGroup` | |
| `CheckboxGroup(labels, selected *[]string)` | `choice.CheckboxGroup` | |
| `Select(selected *string, options)` | `choice.Select`（泛型）/ `choice.Dropdown` | Choose* 在 components 是门面 |
| `Segmented(selected *int, labels...)` / `SegmentedBase` | `choice.Segments` / `choice.Segmented` | 双命名；IconSegments 扩展 |
| `Slider(value *float64, lo, hi)` / `SliderBase` | `choice.ValueSlider` / `choice.Slider` | 双命名 |
| `RangeSlider(...)` | `choice.RangeSlider` | |
| `StepSlider(...)` | `choice.StepSlider` | 刻度吸附 |
| `Stepper(value, lo, hi, step)` | `choice.Stepper` | AppKit 箭头对 |
| `Rating(value *int, max)` | `choice.StarRating` / `choice.Rating` | 双命名；EmojiRating/Likert/NPS 扩展 |
| `Combobox(selected *string, options)` / `ComboboxBase` | `input.Combobox` | MultiCombo 扩展 |
| `Autocomplete(value *string, suggestions)` | `input.Autocomplete` | |
| `TokenField(...)` | `input.TokenField` | |

### 输入（原生 → input，除标注外）

| 原生 | 库内锚点 | 备注 |
| --- | --- | --- |
| `TextInput(value *string, o)` / `TextInputBase` / `TextInputBuffer` | `input.TextInput` | TextField/FilledField 等是带脸扩展 |
| `TextArea(...)` / `TextAreaBuffer` | `input.TextArea` | AutosizeInput 扩展 |
| `NumberInput(value *float64, lo, hi, step)` | `input.NumberField` | IntegerField/PercentField 扩展 |
| `DecimalInput(value *string, lo, hi, step)` | `input.NumberField` 的精度场景 | 大数走字符串的内核直用 ui 件 |
| `EditableText(value *string)` | `input.EditableText` | |
| `SearchField(value *string)` | `input.SearchField` | DebouncedSearch/FilterSearch 扩展 |
| `FindBar(open, query, matches, current)` | `input.FindBar` | 本轮收编入库 |
| `Field(...)`（带标签表单项） | `form.Field` | Description/Error 链式内核直用；点击标签聚焦控件 |
| `Fieldset` | `form.Fieldset` | |
| `Form(...)` | `form.Form` | 标签右对齐成列（macOS 风）；SettingsForm/LoginBox 等仍是扩展 |

### 布局与滚动（原生 → layout，除标注外）

| 原生 | 库内锚点 | 备注 |
| --- | --- | --- |
| `Box/Row/Column/Grid/Sizer` | **直用** `ui.Box/ui.Row/ui.Column` | 基元不包装（README 版式契约） |
| `Divider` | `layout.Divider` | VDivider 扩展 |
| `Spacer` | `layout.Gutter(c, n)` 近似 | 纯推开仍直用 `ui.Spacer` |
| `Scroll` / `ScrollHorizontal` | `layout.ScrollArea`（带滚动条设计） | 裸横滚直用 `ui.ScrollHorizontal` |
| `ScrollBoth` | `layout.ScrollBoth` | 双向设计件：State 跟双轴、四边渐隐阴影 |
| `Toolbar` | `layout.Toolbar` | 委托内核 ui.Toolbar 加 bar 脸 |
| `Split` / `SplitVertical` / `Split(Vertical)Percent` | `layout.SplitPane` / `SplitStack` / `SplitPanePercent` / `SplitStackPercent` | 门面直接返回内核 split，SplitLimits/SplitReset/SplitGap/SplitSecond 由调用点链式；只加 panic 与移动日志 |
| `Collapsible(label, open *bool, fn)` / `CollapsibleBase` | `layout.Collapsible` | Collapse 是无头引擎 |
| `Accordion(fn)` + `AccordionItem(title, open *bool, fn)` | `layout.Accordion` + `AccordionItem` | 本轮新增锚点；AccordionList 在 data 是扩展 |
| `Sidebar(selected *string, fn)` / `SidebarItem` / `SidebarSection` | `shell.NewSidebar` + `components.NavItem` / `RailItem` | layout.SidebarLayout 管窗口分栏 |

### 浮层与对话框（原生 → overlay，除标注外）

| 原生 | 库内锚点 | 备注 |
| --- | --- | --- |
| `DialogBase` | overlay 内部 dialog 引擎 | ConfirmDialog/PromptDialog 等是扩展 |
| `AlertDialog(open, title, message, buttons...) int` | `overlay.AlertDialog` | 库件只准返回 ui.Element，序号走 `OnChosen` 回调 |
| `Menu` / `MenuBase` / `ContextMenuBase` | `overlay.Menu` / `AnchorMenu` / `ContextMenu` | |
| `Popover(anchor, open *bool, fn)` / `PopoverBase` | `overlay.PopoverCard`（族：CalloutPopover/HoverCard） | |
| `Modal(open *bool, fn)` | `overlay.Modal` | FullscreenModal/BottomSheet 扩展 |
| `TooltipBase` | `overlay.RichTooltip` | |
| `ToastBase` / `ToastViewportBase` | `feedback.Toaster` / `ToastCard` | Snackbar/UndoToast 扩展 |
| `Overlay` | **裁定不做**：内核层 | 裸 Overlay 刻意省略 |
| `NativeView` / `WebView` | **裁定不做**：平台宿主能力 | web/ 目录是 WASM 构建工程，非 WebView 封装 |

### 导航与数据（原生 → navigation / data / components）

| 原生 | 库内锚点 | 备注 |
| --- | --- | --- |
| `Breadcrumbs(items, chosen *int)` | `navigation.Breadcrumbs` | code.Breadcrumb 是编辑器域扩展 |
| `Tabs` / `TabsBase` | `components.Tabs` | navigation 下closable/pill 等是变体扩展 |
| `Table(cols, rows, o)` | `data.Table` | EditTable/Spreadsheet 等扩展 |
| `Table(c, s, cols, n, cell)` | `data.GridTable` | 内核表格套库的框、空态与声响；`data.Table` 是手绘轻表，不吃 ui.TableColumn |
| `GridView(...)` | `data.GridView` | |
| `List(s *ListState, n, row...)` | `data.VirtualList` | 内核 ui.ListState |
| `Tree` / `TreeItem` / `TreeBase` | `data.DirTree` / `CheckTree` / `NavTree` | 内核直用 ui.TreeBase |
| `Meter(value, lo, hi, levels)` | `feedback.Meter` | 量程阈值色条；LevelMeter 是音频 VU，语义不同 |

### 时间与颜色（原生 → datetime / color）

| 原生 | 库内锚点 | 备注 |
| --- | --- | --- |
| `Calendar(date *time.Time)` | `datetime.Calendar` | 月网格；MonthPicker/RangeCalendar 扩展 |
| `DateInput` | `datetime.DateInput` | 字段+日历下拉 |
| `TimeInput(tm *time.Time)` | `datetime.TimePicker` / `datetime.TimeInput` | 双命名 |
| `ColorPicker` | `color.ColorPicker` | 字段开 picker |
| `ColorWell` | `color.ColorWell` | 色块开 picker |

### 反馈与展示（原生 → feedback / display / typography / media）

| 原生 | 库内锚点 | 备注 |
| --- | --- | --- |
| `Spinner` | `feedback.Spinner` | 尺寸常量仍叫 `SpinSize/SpinSmall` |
| `Progress(value)`（进度条） | `feedback.Progress` | ProgressRing/QuotaBar 扩展 |
| `Badge` | `display.Badge` | StatusBadge/DotBadge 扩展 |
| `Avatar` | `display.Avatar` | AvatarGroup/AvatarStatus 扩展 |
| `Text` / `Textf` | `typography.Text` | 排版族 Heading/Prose… |
| `RichText(spans...)` | 无设计件 | 内嵌混排直用原生；Markdown 走 content |
| `Link(label, url)` | `typography.TextLink` / `ExternalLink` | |
| `Image(src)` | 基元直用 `ui.Image`；网络图 `media.NetImage` | Figure/Picture 展示壳在 display |
| `Icon(*ui.SVG)` | `icon.Must/View` 族 | 组件传 kebab 名，不传 *ui.SVG |
| `Video(p *VideoPlayer)` | 无设计件 | 播放器族 media.PlayerControls 等是扩展，播放面直挂原生 |
| `View(fn)` | 内核，**直用** | 自绘表面 |

## 命名差异与缺口（下次对齐候选）

以下不算破坏锚点规矩，但下次碰到该族时应顺手对齐或补齐：

1. ~~换名候选~~ → 已实现双命名：`choice.Segmented`、`choice.Slider`、`choice.Rating`、
   `datetime.TimeInput` 作为原生名薄门面，委托库名引擎、type alias Options。
   用户可选任一名；未来 mygo 新增或改签名时按门面委托模式跟进。
2. ~~缺口件~~ → 已补齐：`layout.ScrollBoth`（双向滚动设计件，State/Gap/KeepBars
   + 四边阴影）；`button.PopoverMenuButton`（Options 为内核别名，直通 At/Self 锚点）、
   `button.PrimaryButton`/`button.PrimarySplitButton`（薄门面委托）；
   `form.Form`/`form.Field`（直托内核，Description/Error 链式可用）。
3. **裁定不做**：`NativeView`、`WebView`（平台宿主能力）、裸 `Overlay`（内核层）、
   `DropData`（拖拽数据类型，非件）。
4. **刻意保留原名**：`feedback` 的 `SpinSize/SpinSmall/SpinMedium/SpinLarge`
   常量族（只改件名，尺寸常量未随动）。

## mygo 升级对照流程

1. 换依赖版本后先跑 `go build ./...`，原生签名破坏会在这里现形。
2. 取原生新清单：在 mygo 模块目录 `go doc -all github.com/egoist/mygo/ui`，
   或对 `ui/*.go` 扫 `^func [A-Z]`（区分大小写），与本文表格逐族 diff：
   新增件→按三种关系定夺（锚点/扩展/直用）；签名变化→先改锚点，再核扩展门面。
3. 原生 `docs/ui/*.md` 的新能力段（新 Options、新事件）对照到库内锚点的
   Options；受 archtest 约束（固定末参、只返回 ui.Element），原生返回值语义
   在库里翻成回调（见 AlertDialog.OnChosen 先例）。
4. 改完在库根跑三件套：`go run ./tools/demogen -api docs/api`、
   `-registry examples/demo/registry_gen.go`、`-catalog examples/demo/catalog.txt`；
   新锚点补 `examples/demo/cn_names.go` 中文键与 owner 包测试。
5. 过 `go test ./internal/archtest ./<改动包>/...`，再同步宿主仓调用点。
