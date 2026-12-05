# iotgo-mygo

为 IoTGo 系列桌面应用提供完整的 MyGo UI 设计系统库。全部组件建在原生
`github.com/egoist/mygo/ui` 之上，随库内置 43 个组件包与本库自研的 token 层，
宿主按需导入，不需要额外的运行时框架。

## 环境要求

- Go 1.27.3 及以上
- 编译期依赖只有 `github.com/egoist/mygo`，另有两处按包隔离的例外（见下表与
  `go.mod`）：`components/qrcode` 用 `rsc.io/qr`，`diagram` 用 `pele-go`

## 本地接入

在宿主 `go.mod` 中添加替换：

```
require github.com/barryzxy/iotgo-mygo v0.0.0
replace github.com/barryzxy/iotgo-mygo => ../iotgo-mygo
```

导入所需的包，主题由宿主根视图每帧安装：

```go
import (
    "github.com/barryzxy/iotgo-mygo/theme"
    "github.com/barryzxy/iotgo-mygo/layout"
    "github.com/barryzxy/iotgo-mygo/button"
    "github.com/barryzxy/iotgo-mygo/input"
    "github.com/barryzxy/iotgo-mygo/chart"
    "github.com/barryzxy/iotgo-mygo/icons/lucide"
)

mygo.NewWindow(mygo.WindowOptions{Content: ui.View(func(c *ui.Context) {
    theme.Apply(c, theme.Options{Accent: &accent})
    // ... 绘制
})})
```

## 包概览

完整的逐包清单交给示例浏览器（见下），这里只列骨架层与几个约定入口。

| 包 | 说明 | 依赖 |
| --- | --- | --- |
| [theme](theme/) | 本库自研 token 层：`Apply`/`Base` 安装主题，`Palette`/`Style`/`Metrics`/`SeriesColor` 只读 | MyGo |
| [icons/lucide](icons/lucide/) | 本库自研图标函数表：`func Xxx() *ui.SVG`，解析一次并缓存 | MyGo |
| [icon](icon/) | 按 kebab 名取内嵌 SVG（`Must`/`Filled`/`Names`），供按钮、标签、导航使用 | MyGo |
| [layout](layout/) | 骨架与容器：`AppFrame`/`Bar`/`ScrollArea`/`PageHeader`/`Card`/`Section`/`Tiles`/`AutoGrid` | MyGo + theme |
| [typography](typography/) | 文字族：`Display`/`Heading`/`Title`/`Subtitle`/`Caption` 及正文、代码、引用 | MyGo + theme |
| [kit](kit/) | 跨包共用小件：`Muted`/`IndexFold`/`Marked`/`Log` 等 | MyGo + theme |
| [shell](shell/) | 窗口壳：`NewSidebar`/`NewWindow` 起窗、`Header` 拖拽区与 brand 层、Windows 自绘 caption、侧栏拖拽、宿主 `feedback.Toaster` | MyGo + theme + 各叶子类目 |
| button / input / choice / form / overlay / feedback / display / data / chart | 通用控件与展示族：按钮、字段、分段与开关、表单装配、浮层、反馈、徽标统计、表格列表、图表 | MyGo + theme |
| [components](components/) | 本库独有件：`qrcode`、`hotkey`、`hotkey_input` | MyGo（qrcode 另用 rsc.io/qr） |
| [diagram](diagram/) | Mermaid 图 | MyGo + pele-go |
| 其余 28 个领域包 | account agent chat code color content dashboard datetime desktop devtools files finance fx game geo health home learn mail marketing media motion navigation project schedule shop social sound | MyGo + theme |

## 组件边界口径

本库的组件以**语义**为边界：一个导出函数就是一个语义件，名字承诺它的全部行为。

- 行为、副作用或参数形态不同 → 拆成独立函数：`CopyButton` 碰剪贴板、
  `HoldButton` 有计时状态、`SpeedDial` 管理子项，Go 无重载，塞不进同一签名。
- 同一语义的色彩/状态枚举 → 单一引擎 + Options 的 `Variant` 字段 + 具名薄门面：
  `button.Button(c, label, ButtonOptions{Variant})` 是唯一画法主干，`Solid`/
  `Outline`/`Ghost`/`Soft`/`TextButton`/`Destructive` 只是委托它的别名门面；
  `Badge`、`TabBar`（`UnderlineTabs` 等收为其门面）同此形态，变体只换 token，
  不换主干，也不允许出现第二个平行实现。

判定顺序：先问是不是同一件事（语义），再问是不是同一件东西的不同颜色
（变体），最后才问要不要配置（Options）。同一件事只允许一个引擎，
名字各异的门面必须委托它，不得各自重画。

## 版式约定

下面两条是**跨包**契约，改任何一侧都要同时想另一侧；两侧各有一个回归测试守着。

### 工具条脸等高

同一横排里的输入框、下拉、按钮必须等高，否则整排锯齿。基准脸高 ≈32.6 DIP
= 单行行盒 + 上下各 `theme.Space(1.5)` + 1 DIP 边框。要点：

- 纵向 padding 一律 `Space(1.5)`，**不要**写 `Space(2)`——多出的 2 DIP 就是
  当年「输入框比旁边的按钮低半格」的全部原因。
- 1 DIP 边框计入脸高，所以**无边框的变体也要留边框槽**：`button.textBase`
  恒画 `Border(1, ui.Transparent)`，`default`/`ghost`/`soft`/`text` 分支再覆盖颜色。
  新加无边框变体时沿用这条，别删掉那 1 DIP。
- `Dense` 是刻意的第二档（更矮），只用于密集行，不与标准脸混排；
  `button.IconButton` 的方块取整 32 DIP，与 32.6 相差不足 1 DIP，视为同线。
- 对齐常量不改：MyGo 的 `alignAuto` 在交叉轴解析为 `Stretch`，裸删
  `AlignSelf(ui.Start)` 会让列内按钮被拉满宽度。做法是统一脸高，让 Start 与
  Center 结果相同。

守卫：`components/faces_test.go` 的 `TestToolbarFacesShareOneHeight`（容差 1 DIP）。

### 外壳的 gutter

`shell.Gutter()`（16 DIP）是外壳**唯一**的左内边距口径：header 标题槽与页面内容
必须站在同一条竖线上，否则标题、返回按钮会越过侧栏分隔线画到侧栏上。页面若
用别的内边距（例如 `pagePad = 40`），必须通过 `SidebarOptions.ContentGutter` 告知
外壳，而不是各页面自行加 `Padding` 补齐。

守卫：`shell/sidebar_test.go` 的 `TestHeaderTitleSitsOnTheGutter`。

## 运行示例

```sh
go run ./examples/demo
```

示例浏览器共三页：

- **示例**：用反射把注册表里的 1640 个导出件当场渲染成活控件（1525 条可自动
  构造参数），单页滚动浏览，单个组件 panic 只坏一张卡片；
- **目录**：全量导出符号检索，按包与种类（组件/函数/类型/常量）过滤；
- **主题**：明暗、强调色、字号、圆角、细滚动条与音效的实时调节与预览。

两份数据由 `go run ./tools/demogen` 生成（`examples/demo/catalog.txt` 与
`registry_gen.go`），改了组件签名就重新生成。示例不访问网络、设备或数据库。

## 生命周期约定

- `ui.Element` 只在当前构建轮有效，**不可**保存到应用模型。
- 跨帧状态存入业务字段、`ui.Handle` 或 `ui.Local`。
- 有状态控件（选择器、分段、输入框等）之前先调用 `c.Key(key)`。
- 主题由宿主根视图（或 shell）每帧安装；视图内部与组件都不调用 `SetTheme`。

## 错误与 panic 契约

组件对**不合法入参一律 `panic`**（空列表、越界 `Variant`、交叉的买卖盘、
份额之和 >1 等）。这是刻意的 fail-fast：panic 表示**契约被违反**（程序员错误
或脏数据），不是可恢复的运行时错误，库内不提供 `error` 返回值。

- MyGo 是**单进程 GUI**，一个未兜住的 panic 会崩掉整个应用，因此宿主对
  数据来源不完全可信的子树应自行兜底。
- 宿主可用 `recover` 包住渲染，但要清楚它的边界：组件在 `Children` 内 panic 会
  让 MyGo 跳过还原父节点那一步，**当前帧的绘制栈被污染**，要到下一帧 `c.parent`
  重置回根才干净。所以 `recover` 只是「不崩」的兜网，**不是能就地降级的干净回退**；
  兜住后应跳过本轮剩余绘制并请求下一帧（参考 `examples/demo/auto.go` 的 `guard`）。
- **首选做法**：调用前校验数据满足组件不变量（label 非空、`from < to`、份额之和 ≤1
  等），把 panic 当断言而非控制流。反射造参满足不了不变量的组件会在示例页显示为
  占位卡片，正是这一契约的体现。

## 文案与国际化

库不调用任何 `T()` / `Tf()` 函数；宿主在调用时将字符串翻译完毕后传入。
日期族的月份/星期名走 MyGo 自带的 `github.com/egoist/mygo/i18n`（CLDR），
语言从 `c.Locale()` 读，库内不建立全局翻译器。
可交互控件必须携带非空 label，否则触发 panic。

## 第三方素材

组件包源码按 CrychicUI（MIT）内置，图标有两份 Lucide 副本（`icons/lucide`
1.70.0 自研函数表、`icon/svg` 1.58.0 原始 SVG）。归因与许可文本见
[NOTICE.md](NOTICE.md)。
