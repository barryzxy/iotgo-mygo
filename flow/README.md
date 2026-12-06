# flow：画面与图编辑

`flow` 一个包里住着两套东西，第 3 期会把它们合成一套，现在先各自说清楚：

| 入口 | 画什么 | 绘制模型 |
| --- | --- | --- |
| `Diagram` | 运行时组态画面：形状、指标行、会跑的管路、每块从 tag 读状态 | 外层 `ScrollBoth`，管路层一次 `Draw` 自绘，**每个节点是真 element**（可聚焦、可读、可点） |
| `NodeEditor` | 可编辑的流程图（类 React Flow）：拖节点、连线、小地图、packet | 一整块自绘画布，只有一个 `RoleImage` 元素 |

`Diagram` 这边原来住在宿主仓的 `internal/scada`，名字差异见文末对照表。两套共用
相机带宽（0.2–4 倍）与 `Side` 枚举；`PortSide` 现在是 `Side` 的别名。

只用代码写画面：不读文件、不懂协议、不认识具体设备。数值由调用方通过
`Resolver`/`Values` 给进来，词由调用方通过 `Labels` 传进来。

- 包级说明（英文，随代码走）：`doc.go`
- 画面数据与校验：`model.go`；建造器：`builder.go`；绘制：`render.go` / `node.go`
- 管路走线：`route.go`；形状与符号：`shape.go` / `symbol.go`；取数与状态：`state.go`
- 编辑画布：`node_editor*.go`、`edit.go`、`history.go`、`layout.go`

## 1. 最小画面

```go
doc := flow.New("Transmitter", 1920, 800).
    Node("osc", flow.ShapeRectRound).At(20, 40, 150, 110).Title("Oscillator").
    Dot("+15V", "osc.p15").
    Node("buf", flow.ShapeTriangle).At(210, 30, 200, 140).Title("Buffer").Status("buf.state").
    Link("osc", flow.SideRight, "buf", flow.SideLeft).Flow(flow.FlowForward).
    MustDoc()

flow.Diagram(c, flow.DiagramProps{Doc: doc, Resolver: a.tags.Value})
```

链式方法每次都返回同一个 builder，整幅画面读起来是一句话；`Node(...)` 之后的属性
方法写在“最近打开的节点”上，`Link(...)`/`Lead(...)` 之后的写在“最近打开的管路”上，
所以画完管路还能回头继续给节点加行。

`MustDoc()` 用于写死在代码里的画面（画错了就是作者还在看的那段代码）；画面来自
外部数据时用 `Doc() (*Doc, error)`，别让它 panic。

## 2. 坐标与缩放

`New(name, width, height)` 里的宽高是**画面自己的单位**，也就是“这张图纸有多大”，
1920x800 是这批画面的图纸尺寸。所有 `At`、`PointAt`、字号、线宽都用这个单位。视图
按 `Zoom`（每单位多少窗口 DIP）缩放绘制，所以任意窗口尺寸下画面比例不变。

`Zoom == 0` 表示“整幅画面放满可用区域”（fit），这是默认值；操作员点缩放按钮后写
进去的才是具体倍数。想让文字保持主题字号，就把图纸尺寸写成接近页面实际像素。

## 3. 节点与形状

```go
Node(id string, shape flow.ShapeKind)  // id 在这幅画面里唯一，是元素的 key，也是回调和 RevealTo 用的名字
At(x, y, w, h float32)
Title(text string)        // 可以含 \n 手工折行
TitleSize(size float32)   // 0 用 Palette 的
Status(tag string)        // 节点自身状态来自哪个 tag
Style(s flow.Style)       // 覆盖填充/边框/文字/圆角/线宽
Hidden(bool)              // 隐藏节点、它的行，以及所有接到它身上的管路
Symbol(data string, box flow.Box) // 用 SVG path data 画基本形状盖不住的符号
```

| 形状 | 样子 |
| --- | --- |
| `ShapeRect` | 矩形；零值：不写形状就是矩形 |
| `ShapeRectRound` | 圆角矩形，圆角取 `Palette.NodeRadius` |
| `ShapeTriangle` | 右指三角，放大级 |
| `ShapeTriangleUp` | 上指三角，与右指同一个画法，只是朝向不同 |
| `ShapeTrapezoid` | 梯形，右侧收窄，滤波/号角 |
| `ShapeDiamond` | 菱形，开关、判断 |
| `ShapeCircle` | 椭圆，填满包围盒 |
| `ShapeGroup` | 分组框：只有外框和顶上的标题，不填面 |
| `ShapePath` | 路径符号：线描，不填面 |

形状既用来绘制也用来命中：同一条 `ui.Path` 回答 `HitTest`，所以三角形只在画出来的
那块地方接收指针。

`Symbol` 的第二个参数是 path data 自己的取值范围，视图把它映射到节点的盒子上——
24x24 的图标写 `flow.Box{W: 24, H: 24}`：

```go
Node("ant", flow.ShapePath).
    Symbol("M12 2 L12 22 M3 9 L21 9 L12 2 L3 9 M7 22 L17 22", flow.Box{W: 24, H: 24}).
    At(700, 30, 140, 190).Title("Antenna")
```

`Style` 里的颜色写成 `#rgb`/`#rgba`/`#rrggbb`/`#rrggbbaa`，留空的字段跟 Palette 走。

## 4. 指标行

```go
Dot(label, tag string)                 // 文字 + 状态灯
Value(label, tag, format, unit string) // 文字 + 数字；format 空时用 "%.1f"
Text(label, tag string)                // 文字 + 文本值（tag 没值时只剩标签）
Trend(label, tag, format, unit string) // 数字前面再带一小段迷你趋势
Row(r flow.Row)                        // 整行直接给，行来自应用已有数据时用
Rows(layout flow.RowLayout)            // 设这些行怎么排（注意与上一行不是同一个方法）
RowStyle(s flow.Style)                 // 覆盖最近加的那一行
```

| 排法 | 效果 |
| --- | --- |
| `RowStack` | 一行压一行，标签在头、灯在尾；零值 |
| `RowGrid` | 按节点宽度摊成几列（量每行文字宽度算能放几列） |
| `RowBracket` | 并排在一条分叉线下，每行等宽——读起来是“一个检查有几个条件” |

行的 tag 留空就显示节点 `Status` 的状态。

## 5. 管路：走线要直

```go
Link(fromNode string, fromSide, toNode string, toSide flow.Side)
Lead(from, to flow.Port)          // 一端或两端落在画布上而不是节点上
PointAt(x, y float32) flow.Port   // 画布上的一个位置
Via(pts ...flow.Point)            // 只在这些点拐弯，其余不再自动走线
Route(kind flow.RouteKind)
```

- **默认就是直线**：`Route` 的零值是 `RouteStraight`，管路直接连两个端口，不折弯。
  这是刻意的——一条只去端口该去的地方的线，眼睛更容易跟。
- 想走“先出线、沿轴走、拐圆角”的正交走线，要显式写 `Route(flow.RouteOrthogonal)`；
  两个端口本来就对齐同一轴时，正交也退化成直线。
- 写了 `Via(...)` 就不再自动算路，只在这些点拐。
- 端口位置由 `Side` 决定：`SideLeft`/`SideRight` 在左右边中点，`SideTop`/`SideBottom`
  在上下边中点，`SideCenter`（或 `PointAt`）在盒中心。所以一排工位要摆成同一水平线
  （各盒子的 `Y+H/2` 相等），否则它们之间的直线会一段段往下斜，看着像拐了弯。
- `Lead(flow.PointAt(...), flow.Port{Node: "meter", Side: flow.SideRight})` 画的是
  “分支线/馈线”：一端可以完全不在节点上。

## 6. 管路：动态效果

```go
Flow(kind flow.FlowKind)
Tag(tag string)              // 由它决定这条管路是否“带电”
Paint(s flow.LinkStyle)      // Color/Live/Width/Dash/Arrows
```

| 动效 | 效果 |
| --- | --- |
| `FlowNone` | 静止管线；零值 |
| `FlowForward` | 虚线从 From 跑到 To |
| `FlowBackward` | 虚线反向跑 |
| `FlowPulse` | 一段虚线来回跑，像轮询一个联锁/校验 |
| `FlowGlow` | 一个亮头带着渐隐的彗尾沿管路跑：说的是“此刻正有东西过去” |

虚线的节奏是画面单位：段长 10、间隔 8、每秒跑 24 个单位；脉冲用同样的速度跑完一个
来回，所以短管一眨眼、长管慢悠悠。流光尾长 90 个单位，切成 6 段由后往前渐淡渐细，
头部一个圆点，每秒跑 120 个单位——管路短于一段尾长时不画彗尾。`FlowGlow` 与虚线
滚动是两种画法，同一条管路只出现一种。

**什么时候真的在动**：

- 管路**没有 tag**：`Flow != FlowNone` 就一直动。演示画面正是靠这个办法常动。
- 管路**有 tag**：tag 是 `Off` 或 `Unknown` 就不动，其余才动；`Alarm`/`Fault` 会把线
  换成报警色——也就是“线还在跑，但报的是故障”。
- 颜色：静止暗色（`Palette.Pipe`），带电亮色（`PipeLive`，主题的 Accent），报警
  （`PipeAlarm`），跑动的虚线与流光头（`Flow`，主题的 Warning 琥珀色）。

箭头由 `LinkStyle.Arrows` 控制：`ArrowAuto`（有动效时在 To 端画，零值）、
`ArrowAlways`、`ArrowBoth`、`ArrowNever`。线在静止时想要图案就用
`Dash: []float32{6, 6}`；跑动时盖在上头的动效虚线不受 `Dash` 影响。

## 7. 数据从哪来

```go
type Resolver func(tag string) (flow.Value, bool)   // 构建时按 tag 取
type Snapshot map[string]flow.Value                 // 应用推好的值，读得更快
type Value struct { State State; Number float64; Text string; Valid bool; Quality uint8; Updated time.Time }
```

`DiagramProps` 上两个都能给：`Values` 里的 tag 先读，读不到的落到 `Resolver`。取数
只在构建阶段发生，一次构建同一个 tag 只问一次——绘制回调一帧会跑好几遍，绝不能往
里调应用。

| 状态 | 含义 | 画法 |
| --- | --- | --- |
| `StateUnknown` | 没有值，或旧到不可信 | 灰；和“测出来是关”不是一回事 |
| `StateOff` | 停/断电 | 暗 |
| `StateOn` | 正常运行 | 绿（Success） |
| `StateWarn` | 超出舒适范围 | 黄（Warning） |
| `StateAlarm` | 操作员必须处理 | 红（Danger） |
| `StateFault` | 坏了 | 红黄之间 |

`Value{Valid: true}` 但没写 `State` 时按 `On` 处理；`Valid: false`，或者 `Updated` 比
`ViewOptions.StaleAfter` 还旧，就当成没有值。数字行取值无效时显示 `--`，格式写错也
显示 `--`，不会把格式化报错打进画面。

节点整体的状态取“最坏”：任一行的 `Alarm`/`Fault` 优先，其次是节点自己的 tag，再往
后取第一个有值的行；无障碍描述里说的就是这个词。

### 质量码：值可不可信是另一件事

`Quality` 是一个 `uint8`，图库不认识点表，也不问应用为什么这么标：

| 常量 | 含义 | 画法 |
| --- | --- | --- |
| `QualityGood` | 来源在答，值得信 | 不标 |
| `QualityUncertain` | 答了但没说什么时候测的 | 整个节点半透明 |
| `QualityBad` | 没有值（源断了，或旧过头） | 右下角斜纹角标，值显示 `--` |
| `QualityForced` | 操作员按进去的值 | 斜纹角标（Accent），值照旧显示 |
| `QualityMasked` | 被人有意从报警里摘出去 | 斜纹角标（Warning），值照旧显示 |

角标只画在节点自己的 tag 上（行不画），位置选在形状真的画出来的角落，并避开状态灯。
取不到值或值旧过头时，图库自己把 `Quality` 写成 `QualityBad`，所以“测出来是 0”和
“很久没人答”在画面上是分得开的。

## 8. 外观

```go
Palette *flow.Palette   // nil 时用 flow.DefaultPalette(c.Theme())
```

`DefaultPalette` 跟着窗口主题走（深浅两套都能读），并补上主题里没有对应语义的颜色：
带电的线、流光的颜色、六个状态。要控制室那种味道就自己传一个 `Palette`——
`Canvas/NodeFill/NodeBorder/Pipe/PipeLive/PipeAlarm/Flow/Grid/Text/TextMuted/Accent/State*/DotBorder`
是语义色，`NodeRadius/BorderWidth/PipeWidth/TitleSize/RowSize/DotSize/Stub/Corner/Arrow/GridStep/GridLine`
是画面单位下的尺寸。

`Palette.Grid` 不为全透明且 `GridStep > 0` 时，画布底下会铺格线；缩放后格距小于
2 DIP 就不画（那样读起来是一片糊而不是一张格子，而每根线都要一次描边）。

## 9. 操作员能做什么

```go
Options: flow.ViewOptions{
    EnableZoom: true,      // 右下角 +/− 按钮，同时接管 Ctrl+滚轮与捏合
    EnablePan:  true,      // 按住拖动画面（滚动/触摸板本来就能滚）
    ShowFitButton: true,   // “放满”按钮
    MinZoom: 0.2, MaxZoom: 4, ZoomStep: 1.4,   // 留空就是这三个默认值
    StaleAfter: 2 * time.Second,
}
```

`View` 是操作员的位置：倍数、滚动、选中、悬停。**由应用自己保管**
（`DiagramProps.View`），传 nil 的画面每次构建都什么都不记得。同一块仪表盘上多个页
签各有一幅画面时，每页各存一个 `View`，翻回来还是那个大小。

```go
View: &a.diagramView,
OnNodeClick: func(n flow.NodeRef) { ... },         // 点了哪个节点
OnNodeHover: func(n flow.NodeRef, entering bool),  // 指针进入/离开，只在变化时报一次
OnLinkClick: func(l flow.LinkRef) { ... },         // 点在管路描到的地方
Tooltip:     func(n flow.Node) string,             // 悬停说什么；文字由应用翻译
```

代码里主动操作 `View`：`Fit()` 回到放满、`Select(id)` 记住选中、`RevealTo(id)` 把某个
节点滚进视野。`Zoom`/`Scroll` 字段也可以直接写。

## 10. 词：Labels

库不建翻译器，也几乎不带自己的词：只有工具条三个（`Zoom in`/`Zoom out`/`Fit`）、六个
状态名（`Running`/`Off`/`Warning`/`Alarm`/`Fault`/`No data`）和两个质量名
（`Forced`/`Masked`）需要念出来，其余标题、行标签、`Doc.Name`、tooltip 全部由调用方
传入。这些词从 `DiagramProps.Labels` 进：

```go
flow.Diagram(c, flow.DiagramProps{
    Doc: doc, Labels: flow.Labels{Running: T("Running"), Fit: T("Fit"), /* … */},
})
```

留空就回落 `flow.DefaultLabels()` 的英文。宿主侧把每个字段接上自己的 `T()`，并把新增
key 登记进 `internal/i18n/zh_cn.go`——那边的 `TestCatalogHasEveryKey` 会扫过去。

## 11. 帧与性能

静止的画面不该要帧：一次绘制之后就安静下来，等有值了再画。规则是

- 没有任何管路在跑（`paintLinks` 返回 false）→ 不请求帧；
- 有管路在跑 → `AnimationFrameRate(30)`；
- 缩放过渡（180ms 缓动）和首帧定尺寸才额外请求帧。

也就是说：演示管路（不带 tag + `FlowGlow`）会一直请求帧，这在演示页是刻意的；**接
真实数据的画面必须给管路带 tag**，端口断开时画面就会静下来。帧预算由 `perf_test.go`
守着。想看实际画面，用 `MM_FRAMES=<目录>` 跑测试会存 PNG，没设这个变量时截图测试
直接 skip。

## 12. 校验、画面文件与排版

`Doc.Validate()`（`Doc()`/`MustDoc()` 会调）检查那些“只在绘制时表现为少个形状、多个
数字”的问题：画面没有尺寸；节点没有 ID / 重复 / 没有大小；`ShapePath` 节点没有能读的
path data 或没有映射用的盒子；`RowValue` 的 `Format` 装不下一个数字；管路某端既没有
节点也没有坐标，或指向画面里不存在的节点。

隐藏的节点不参与绘制；某端指向隐藏节点的管路也不画（`VisibleNodes`/`VisibleLinks`），
但画面仍然合法。

```go
data, err := doc.JSON()          // 带 schemaVersion 的信封
back, err := flow.LoadDoc(data)  // 读进来就先 Validate
```

`DocSchemaVersion = 1`，版本不对直接拒绝。字段全带 `json` tag：符号的 path data、
`svgBox`、管路端点的 `at` 指针、`via` 折点、样式都能原样往返
（`TestDocRoundTripsThroughJSON` 守着）。枚举写的是序号而不是名字，因为画面文件是程序
生成和消费的。

`Lint()` 返回 `[]Finding`（`FindingSlantHoriz`/`FindingSlantVert`/`FindingOverlap`），
是“看不出来但不该报 error”的排版体检：左右端口相接而两节点中线差 8 单位以内、上下
同理、两个非 `ShapeGroup` 节点重叠超过小者的 25%。回来的是结构和数字，话由应用自己
说；`String()` 只给日志和测试看。

## 13. 从 internal/scada 迁过来的名字差异

宿主仓的 `internal/scada` 里那些短别名**没有进库**，因为它们与 `ui.Rect`、`ui.Path`
撞脸，同一文件里读起来分不清说的是谁：

| 原来 | 库里 |
| --- | --- |
| `scada.Rect` / `RectRound` / `Triangle` / `TriangleUp` / `Trapezoid` / `Diamond` / `Circle` / `Group` / `Path` | `flow.ShapeRect` / `ShapeRectRound` / `ShapeTriangle` / `ShapeTriangleUp` / `ShapeTrapezoid` / `ShapeDiamond` / `ShapeCircle` / `ShapeGroup` / `ShapePath` |
| `scada.Left` / `Right` / `Top` / `Bottom` / `Center` | `flow.SideLeft` / `SideRight` / `SideTop` / `SideBottom` / `SideCenter` |
| `scada.New` / `Diagram` / `DiagramProps` / `Doc` / `Node` / `Link` / `Port` / `View` / `Palette` / `DefaultPalette` | 同名，直接换包名 |
| 错误串前缀 `scada: ` | `flow: ` |
| 构建 key `c.Key("scada-surface")` 等 | `c.Key("diagram-surface")` 等 |

**两个反直觉的地方**，迁移时必须逐个看过而不是全局替换：

- 旧的 `flow.Port`（编辑画布的端口，字段 `ID`/`Kind`/`Side`）已改名 **`flow.Socket`**，
  现在 `flow.Port` 指的是画面的管路端点（字段 `Node`/`Side`/`At`）。
- 旧的 `flow.DefaultPalette()`（节点模板）已改名 **`flow.NodeTemplates()`**，现在
  `flow.DefaultPalette(t)` 是画面的配色。

## 14. 写这个库的代码时

- `.go` 文件里不出现中文（字符串和注释都算），中文说明写在本文件。
- 本包是 tier1：只能 import `theme`/`sound`/`icon` 这些 tier0 和根包，**不能 import
  `button`**（tier2）。需要一颗按钮就自绘，工具条那几颗走 `controlBtn`。
- `ui.Element` 的 `Label` 只给无障碍和测试用，**不画任何东西**：glyph 必须自己作为
  子元素画出来，`Label` 放那句可读的话。
- 只测真会坏的行为：走线怎么算、弧长截取、状态取最坏、数字格式化、帧预算；“标签有没有
  显示在屏幕上”不值得测，那是重复一遍视图代码。
- `Diagram` 返回的 `ui.Element` 不能存进应用状态，能存的是 `Doc`、`View` 和应用自己的
  数据。
