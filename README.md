# iotgo-mygo

为 IoTGo 系列桌面应用提供完整的 MyGo UI 设计系统库。全部组件建在原生
`github.com/egoist/mygo/ui` 之上，随库内置 44 个组件包与本库自研的 token 层，
宿主按需导入，不需要额外的运行时框架。

## 环境要求

- Go 1.27.3 及以上
- 编译期依赖只有 `github.com/egoist/mygo`，另有两处按包隔离的例外（见下表与
  `go.mod`）：`appkit` 二维码用 `rsc.io/qr`，`diagram` 用 `pele-go`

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
    "github.com/barryzxy/iotgo-mygo/icon"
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
| [icon](icon/) | 唯一图标入口：按 kebab 名取内嵌 Lucide（`Must`/`Filled`/`Names`） | MyGo |
| [layout](layout/) | 骨架与容器：`AppFrame`/`Bar`/`ScrollArea`/`PageHeader`/`Card`/`Section`/`Tiles`/`AutoGrid` | MyGo + theme |
| [typography](typography/) | 文字族：`Display`/`Heading`/`Title`/`Subtitle`/`Caption` 及正文、代码、引用 | MyGo + theme |
| [kit](kit/) | 跨包共用小件：`Muted`/`IndexFold`/`Marked`/`Log` 等 | MyGo + theme |
| [shell](shell/) | 窗口壳：`NewSidebar`/`NewWindow` 起窗、`Header` 拖拽区与 brand 层、Windows 自绘 caption、侧栏拖拽、宿主 `feedback.Toaster` | MyGo + theme + 各叶子类目 |
| button / input / choice / form / overlay / feedback / display / data / chart | 通用控件与展示族：按钮、字段、分段与开关、表单装配、浮层、反馈、徽标统计、表格列表、图表 | MyGo + theme |
| [appkit](appkit/) | 宿主聚合面：`qrcode`、`hotkey`、`Choose*`、`Tabs`、`Rail`、高危确认 | MyGo（qrcode 另用 rsc.io/qr） |
| [diagram](diagram/) | Mermaid 图 | MyGo + pele-go |
| [smithchart](smithchart/) | 史密斯圆图：阻抗/反射系数盘面、三列外圈刻度、分档细网格、整图旋转（导纳读法）、指针取值与读屏、四套印刷/投影配色方案与线型双重编码 | MyGo |
| [notebook](notebook/) | 笔记本那一扇窗口与编辑层：`New(Options) *Book` 建一本，`ShowNotebook()` 开窗；块级编辑器、格式工具条与斜杠菜单、大纲树与拖放、双链替身、导出与更新说明种子都在库里，而词条（`Text/Textf/Count/Ago`）、本地存储（`KV`）、日志（`Log`）与域内链接（`Refs`）一律由宿主注入 | MyGo + theme + 各控件包 + notes |
| [notes](notes/) | 笔记本的真本与算式：`Library`/`Store` 的形状与读写合并、块级编辑、摊平的树、搜索、双链、结构标签、导出；不画界面 | 标准库 + x/image（webp） |
| [software](software/) | 软件分享货架整页：`New(Options)` 建状态、`Page()` 交给宿主开窗绘制，`Take` 下载/安装；发布服务的会话与三次往返走 `Cloud` 接口由宿主注入，线程跳转 `Post`、落包目录 `PackagesDir`、取字节来源 `Service`、文案 `Words` 同样注入 | MyGo + theme + 各控件包 |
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
- 一个件最多**一根外观轴**：有 `XxxVariant` 就不再自造 `XxxSize`。尺寸档由主题缩放
  （`theme.Space`/`Rem`/`ControlPad`），两根轴并立意味着宿主要同时回答「按钮多大」
  和「主题多密」，而这两个答案会打架——工具条里的控件于是永远对不齐。由
  `internal/archtest` 的 `checkAxes` 守（`Kind`/`Mode`/`Level` 是领域数据，不算外观轴）。

判定顺序：先问是不是同一件事（语义），再问是不是同一件东西的不同颜色
（变体），最后才问要不要配置（Options）。同一件事只允许一个引擎，
名字各异的门面必须委托它，不得各自重画。

每族件与 MyGo 原生 `ui` 的对应关系（锚点/扩展/直用/裁定不做）逐件记在
[`docs/native-parity.md`](docs/native-parity.md)；mygo 升级时按该文的对照表与
流程补齐本库，新增或换名锚点后同步更新那张表。

跨代升级（如 v0.11.1 → v1.0）时的逐包口径——读数改信号、绘制只 Peek、`TODO` 标注的
判定表、以及提交前的闸门顺序——写在 [`更新说明.md`](更新说明.md)，迁完一包就照它的
第四节把包名加进 `internal/archtest` 的 `migrated1_0`。

## 版式约定

下面几条是**跨包**契约，改任何一侧都要同时想另一侧；两侧各有一个回归测试守着。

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

守卫：`appkit/faces_test.go` 的 `TestToolbarFacesShareOneHeight`（容差 1 DIP）。

### 外壳的 gutter

`shell.Gutter()`（16 DIP）是外壳**唯一**的左内边距口径：header 标题槽与页面内容
必须站在同一条竖线上，否则标题、返回按钮会越过侧栏分隔线画到侧栏上。页面横向
留白直接取 `shell.Gutter()`（宿主侧写成 `var pagePad = shell.Gutter()`，别再写死
数字）；只有确实要用别的内边距时，才通过 `SidebarOptions.ContentGutter` 告知外壳，
而不是各页面自行加 `Padding` 补齐。

守卫：`shell/sidebar_test.go` 的 `TestHeaderTitleSitsOnTheGutter`。

### 容器内边距的六个档位

`theme.Inset`（`theme/inset.go`）是容器留白的唯一口径。各基元曾各写一次性数字
（同一张卡片在三个包里是 12/16/20 DIP），拼在一页就参差；档位把留白收进一张表，
**一档一个数、四边相同**，取值全是 `Space` 的半整数倍，因此随密度与字号一起收放：

| 档位 | × Space | 默认 DIP | 用在哪 |
| --- | --- | --- | --- |
| `InsetBadge` | 1 | 4 | 计数气泡、头像组 +N、kbd |
| `InsetChip` | 2 | 8 | chip、tag、状态徽章 |
| `InsetBar` | 2.5 | 10 | 工具条、分页条、表头、菜单项 |
| `InsetRow` | 3 | 12 | 列表行、内嵌凹槽 |
| `InsetCard` | 3.5 | 14 | 卡片、面板、弹层内容区 |
| `InsetSection` | 5.5 | 22 | 大表单、登录卡、空态、sheet、设置页内容区 |

要点：

- 用法是展开：`.Padding(theme.InsetCard.Pad(c))`。一个数就是四边，纵横不再分开取值——
  两值口径曾让同一档在横竖上量出两个数，页面拼起来对不齐；要单侧留白（满幅横杆左右
  交给外壳 gutter、避让强调色块）时在调用方写四值 `Padding(pad, pad, pad, pad+t.Space(3))`，
  别在档位之外另起数字。
- `InsetBar` 的 `Space(2.5)` 与「工具条脸等高」契约同格取用，两条口径共用同一格。
- **`kit.Card` 只给表面不给内衬**：满幅内容的卡（代码块、文件卡、商品卡）故意贴着
  边框排布，在 `kit.Card` 里装默认 `Padding` 会把它们全撑开。留白由调用方取档位。
- 页面最外层的 gutter 属于外壳契约（上一条），不在这六档里：`pagePad` 之类的
  页面级留白走 `shell.Gutter()`/`ContentGutter`。

守卫：`theme/inset_test.go`（档位递增、落在网格上、随 Spacing 缩放、越界钳到顶档）与
`appkit/container_insets_test.go`（同角色容器量出的内衬落在同一档上，容差 1 DIP 边框）。

### 设置页的三项口径

`form.SettingsPage`（`form/settings_page.go`）把「分类栏 + 内容区」的版式定在库里，
宿主只提供分类与条目，不再逐页面打补丁：

- 左栏有自己的材质（`t.Text.Alpha(0.035)`）与 1 DIP `t.Border` 分隔线，内衬取
  `InsetCard`；右栏内容区取 `InsetSection`，两者必须读得出区别。
- 左栏的分类列表与右栏各自滚动：分类多于八项就会顶出窗口，右栏 keyed 在分类上，
  换分类不带着上一页的滚动位置。
- 宽控件（路径、输入框、色块行）用 `SettingsItem.Stacked`/`Setting.Stacked` 竖排到
  文字下方、占满行宽。平排会被窗口右缘裁掉，而宿主用 `Width(260)` 之类包装列伪装
  竖排正是「逐页面打补丁」的做法，库里有这一档就不该出现。

守卫：`form/settings_page_test.go` 的 `TestSettingsPageStackedRow`（竖排控件必须落在
文字下方，平排仍在右侧同行）与 `TestSettingsPageRailReadsApart`（采样两栏像素，底色不同）。

### 交叉轴：件报默认，宿主链式改

MyGo 的交叉轴只有两种表态：件自报 `AlignSelf`（按 `ui` 的文档，它 **overriding the parent's
`AlignItems`**），或不自报——而 `alignAuto` 在布局里解析为 `Stretch`。库里**没有**「跟随父容器
又保持内容尺寸」的第三种状态：`Element` 不暴露 parent 与 align，件无从探测宿主写了什么。

好在自报不等于抢权。`self` 是一个字段，**后写覆盖**，宿主永远收得回来（实测）：

| 件报了 | 宿主链 | 结果 |
| --- | --- | --- |
| `AlignSelf(ui.Start)`（脸） | `.AlignSelf(ui.Center)` | x=0 → **x=150**，居中成立 |
| `AlignSelf(ui.Center)`（空态块） | `.AlignSelf(ui.Start)` | x=80 → **x=0**，贴边成立 |
| `ButtonOptions{Full}`（通栏） | `.AlignSelf(ui.Start)` | w=360 → **w=360**，只能再钉死 `Width` |

所以口径是一句话：**件把自己最常见场景下的样子报出来，宿主的特殊需求在返回值上链一句改**。
脸（按钮、图标钮、徽章、chip）报 `AlignSelf(ui.Start)`——它的默认是内容宽贴起始边；空态、
通知这类提示块报 `Center`——居中就是它默认该长的样子；聊天气泡按消息身份报 `End`/`Start`，
贴角的反馈钮报 `End`；卡片、列表行、段落块这类「面」报 `FillWidth()`，全库 621 处，是它们的
默认而不是越界。判定标准始终是「它出现在大多数地方时长什么样」，不是包名，也不是谁有权。

只有铺满例外，因为它**收不回原样**（宿主只能钉一个死宽度），所以必须由宿主明确要：
`button.ButtonOptions.Full`（`AlignSelf(ui.Stretch)` + `FillWidth()`）。宿主在纵列上链
`Grow(1)` 是误用——纵向容器里 `Grow` 长的是高度，当年「保存按钮撑成一坨」就是这么来的。

两条走过的死路，别再走。其一，给件套一层**放置层**：`ui.Box` 是列容器，宿主链在库件返回值上
的 `Grow`/`MinWidth`（两仓 25 处）会被这层收到另一根轴去。其二，用 `Margin(_, ui.Auto)` 让位：
auto 边距压过 `AlignSelf`，件于是永远居中，比自报更僵。

守卫只有 `button/place_test.go` 四条：脸保持内容尺寸、宿主 `AlignSelf` 覆盖件的默认、件自报
`Center` 时宿主仍收得回、脸仍是宿主的直接子元素（掉任何一条，两仓的侧卡与登录页就会重新排不齐）。
这里**不立 AST 规则**：放置的自报既可覆盖又各有语义，`AlignSelf(Center/End)` 与 `FillWidth()`
的绝大多数出现都是对的，静态判不出错，硬判只会得到一张比规则本身更长的豁免册。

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
- 有状态控件（选择器、分段、输入框等）的身份在**构造之前**用 `c.Key(key)` 绑定；
  元素建好之后再调 `.Key()` 晚于控件读自己的状态，在应用里记警告、在 Tester 里
  panic，不是风格问题。由 `checkKeying` 守。
- 主题由宿主根视图（或 shell）每帧安装；视图内部与组件都不调用 `SetTheme`
  ——组件装一次会把用户选的强调色与明暗盖掉，下一帧又被 shell 改回来，症状是
  「偶发的颜色不对」。由 `checkThemeInstall` 守。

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

图标是一份 Lucide（`icon/svg` 1.88.0）。归因与许可文本见
[NOTICE.md](NOTICE.md)。
