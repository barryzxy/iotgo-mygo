# flow

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `DevToolsPanel(st *EditorState; o DevToolsPanelOptions) ui.Element`

DevToolsPanel 是浮动检查器：视口、选中项、变更日志。

### `Diagram(props DiagramProps) ui.Element`

Diagram 以原生组件显示画面：应用视图中一次调用，填满布局所给空间。

### `EditorControls(st *EditorState; o EditorControlsOptions) ui.Element`

EditorControls 是缩放、适配并滚动图的浮动条。

### `NodeEditor(label string; g *FlowGraph; o NodeEditorOptions) ui.Element`

NodeEditor 在可平移缩放的画布上绘制可编辑的 g。

### `NodeSearch(st *EditorState; o NodeSearchOptions) ui.Element`

NodeSearch 是 Ctrl+K 面板，查找节点并居中。

### `NodeToolbar(st *EditorState; o NodeToolbarOptions; content func()) ui.Element`

NodeToolbar 在选中节点上方浮动内容，类似 React Flow 的 NodeToolbar，

### `ZoomSelect(st *EditorState; o ZoomSelectOptions) ui.Element`

ZoomSelect 是将相机固定到所选比例的下拉框。

## 函数

### `AutoLayout(dir LayoutDir; boxes []LayoutBox; edges [][2]string; rankGap float64; nodeGap float64) map[string]Pt`

AutoLayout 按拓扑给框定秩，再按重心排序各秩以减少边交叉，

### `Bezier(from Pt; to Pt) Pt, Pt`

Bezier 返回水平三次边的控制点。

### `CubicAt(p0 Pt; c1 Pt; c2 Pt; p1 Pt; t float64) Pt`

CubicAt 在 [0,1] 的 t 处求三次曲线值。

### `Default() Camera`

Default 返回自然缩放的 Camera。

### `DefaultLabels() Labels`

DefaultLabels 是应用留空字段时屏幕回退的英文措辞。

### `DefaultPalette(t *ui.Theme) Palette`

DefaultPalette 取 theme 色并补上 theme 无名的：活线、流动、状态。

### `InRect(p Pt; min Pt; max Pt) bool`

InRect 报告 p 是否在 box bounds 内。

### `LoadDoc(data []byte) *Doc, error`

LoadDoc 从 JSON 读出画面。结果经 Validate：连线指向不存在节点时，

### `LoadJSON(data []byte) *FlowGraph, error`

LoadJSON 将 SaveJSON 保存的文档解码到新的可编辑图。

### `New(name string; width float32; height float32) *Builder`

New 以画面单位启动给定尺寸的画面。尺寸由作者给定：1920×800 是常见板幅，

### `NewHistory[T any](limit int) *History[T]`

NewHistory 返回最多保留 limit 个状态的栈。

### `NodeTemplates() []NodeTemplate`

NodeTemplates 返回节点编辑器可提供的现成模板。

### `PointAt(x float32; y float32) Port`

PointAt 是画布上的点而非节点上的端口。

### `PresetDataPipeline() *FlowGraph`

PresetDataPipeline 返回带动画数据包的 ETL 线，可直接用于运行模拟。

### `PresetDatabaseSchema() *FlowGraph`

PresetDatabaseSchema 返回外键图：两张事实表及其指向的维表，自左向右布局。

### `Route(kind EdgeKind; from Pt; to Pt; steps int) []Pt`

Route 返回某种 kind 的一条边的折线。

### `SampleCubic(p0 Pt; c1 Pt; c2 Pt; p1 Pt; n int) []Pt`

SampleCubic 将三次曲线展平为 n+1 个点。

## 类型

### `type ArrowMode { int }`

### `type Box { X float32; Y float32; W float32; H float32 }`

### `type Builder { doc *Doc; nIdx int; lIdx int; first error }`

### `type Camera { Pan Pt (Pan 是屏幕空间的平移。); Zoom float64 (Zoom 是缩放因子；1 为自然尺寸。) }`

### `type DevToolsPanelOptions { Graph *FlowGraph (Graph 为摘要行提供节点计数。); Show *ui.Signal[bool] (Show 控制面板；× 按钮清空标志。); Change func() (Change 在面板关闭时运行。) }`

### `type DiagramProps { Doc *Doc (Doc 为画面。nil 显示空画布不 panic，加载前也有可构建视图。); Palette *Palette (Palette 为颜色与度量；nil 用 theme。); Resolver Resolver (Resolver 在构建时为 tag 作答。Values 为应用推送并先于读取的快照；二者皆非 paint 内绘制。); Values Snapshot; View *View (View 保存 zoom、pan 与选择。应用持有；nil 则构建间无记忆。); Options ViewOptions (Options 为操作员可对画面做的。); OnNodeClick func( NodeRef) (OnNodeClick 为指针所选节点；OnNodeHover 为进入或离开者，经 over 区分。); OnNodeHover func( NodeRef,  bool); OnLinkClick func( LinkRef) (OnLinkClick 为指针所选管线，管线是描边非站立，应用可打开线间对象。); Tooltip func( Node) string (Tooltip 为指针悬停时节点自述；nil 无提示。文案由应用翻译。); Labels Labels (Labels 为画面自读的词：状态、标记、工具栏。零值英文，全译应用可省略。); Change func() (Change 在画面自行移动后运行，今指 undo/redo：文档属应用，故刷新画布旁面板。无此项仍重绘，仅旁面板可能过期。) }`

### `type Doc { Name string (Name 为画面标题，用于可访问描述。); Width float32 (Width、Height 为画面单位，视图自适应之框。1920×800 为常见板幅，作者须声明；); Height float32; Background string (Background 为画布色；空跟 palette。); Nodes []Node; Links []Link; hist *History[[]byte] (hist 记编辑途中的状态，不属于画面文件：保存写画面而非来路。) }`

### `type EdgeKind { int }`

### `type EditorChange { Kind string (Kind 为动作："add"、"link"、"move"、"undo"…); Target string (Target 命名动作触及的节点或边。); Detail string (Detail 带短可读尾巴。) }`

### `type EditorControlsOptions { Graph *FlowGraph (Graph 供撤销、重做、适配滚动此图；nil 则隐藏它们。); Labels Labels (Labels 是方按钮自名的文案，供读屏与测试。默认英文，与屏幕工具栏一致；); ZoomStep float64 (ZoomStep 为单次点击缩放倍率，同 React Flow 默认 1.2。); Change func() (Change 在任意按钮完成相机移动后运行。) }`

### `type EditorState { editState }`

### `type Finding { Kind FindingKind; Nodes []string (Nodes 为涉及的节点 ID；Link 为连接它们的连线，纯重叠为空。); Link string; Delta float32 (Delta 为偏差量（画面单位）：倾斜为两中线差，重叠为较小框被覆比例 0–1。) }`

### `type FindingKind { int }`

### `type FlowEdge { From, To string; Label string; Color style.Color; SourcePort string; TargetPort string; Animated bool }`

### `type FlowGraph { Nodes []FlowNode; Edges []FlowEdge; hist *History[flowSnapshot] }`

### `type FlowKind { int }`

### `type FlowNode { ID string (ID 稳定且唯一；端口按它连线。); Label string (Label 为框内绘制文字。); X, Y, W, H float64 (X、Y 为世界左上角；W、H 为尺寸。); In, Out bool (In、Out 为节点提供入、出端口。); Status theme.Status (Status 为节点实时状态；Neutral 不画指示器。); Busy bool (Busy 标记 Status 仍在运行，圆点加环。); Ports []Socket (Ports 若设置则以选定侧面的命名 socket 取代 In/Out；空则保留左进右出。); Variant NodeVariant (Variant 设节点视觉角色；Base 为普通框。); Subtitle string (Subtitle 为标签下较暗第二行。); Accent style.Color (Accent 给节点面上色；零值继承 surface。); Fields []NodeField (Fields 为标签下可选的标签/值行。) }`

### `type GridKind { int }`

### `type History { past []T; future []T; limit int }`

### `type Labels { Off string (Off、Running、Warning、Alarm、Fault 命名 tag 所报设备状态；); Running string; Warning string; Alarm string; Fault string; NoData string; Forced string; Masked string; ZoomIn string; ZoomOut string; Fit string; Undo string; Redo string; Minimap string (Minimap 是画布旁浮动的总览，按所绘内容命名而非按钮名。) }`

### `type LayoutBox { ID string (ID 标识节点，供边引用且调用方映射回去。); W, H float64 (W、H 为框尺寸，用于堆叠秩且互不重叠。) }`

### `type LayoutDir { int }`

### `type Link { ID string (ID 可选，仅画面自有簿记用，不必唯一。); From Port; To Port; Via []Point (Via 为连线途经点（画面单位）；有则停止自动路由仅经此转折。); Route RouteKind; Flow FlowKind; Tag string (Tag 声明是否载流；空则在 Flow 非 FlowNone 时视为载流。); Style LinkStyle }`

### `type LinkRef { Link Link; At Point }`

### `type LinkStyle { Color string; Live string; Width float32; Dash []float32; Arrows ArrowMode }`

### `type Node { ID string (ID 在 Doc 内唯一：元素 key 及回调、View.RevealTo 所用。); Shape ShapeKind (Shape 为轮廓；SVG、SVGBox 仅 ShapePath 需要。); SVG string (SVG 为路径数据，等同 SVG d，用于 ShapePath。); SVGBox Box (SVGBox 为数据绘制范围，视图映射到 Box；24×24 图标即 Box{W:24,H:24}。恒写入：); Box Box; Title string (Title 为组件名，可含换行，如窄级手折标签。); TitleSize float32 (TitleSize 为画面单位字号；零用 palette。); Rows []Row (Rows 为内部标签与状态列表。); RowLayout RowLayout (RowLayout 为行如何排。); Tag string (Tag 为节点自身状态来源；行无 tag 时显示此 tag。); Style Style; Hidden bool (Hidden 隐藏节点、其行及相连连线。) }`

### `type NodeEditorOptions { Height float32 (Height 限制视图高度；0 则填满父级。); EdgeKind EdgeKind (EdgeKind 为连线路由；默认直线。); Background s.Color (Background 为画布色；零用 surface。); Grid GridKind (Grid 在节点下绘制格子；GridNone 保持素面。); Change func() (Change 在编辑落地后于 UI 线程运行。); Controls func(st *EditorState) (Controls 在画布上构建浮动面板，同 React Flow Panel；经 st 共享编辑器状态。) }`

### `type NodeField { Label string; Value string }`

### `type NodeRef { ID string; Title string; Shape ShapeKind; Box Box; Tag string }`

### `type NodeSearchOptions { Graph *FlowGraph (Graph 提供查询所筛选的节点。); Show *ui.Signal[bool] (Show 控制面板；× 按钮与选中项会清空。); Limit int (Limit 限制结果行数；0 表示八行。); Change func() (Change 在选中节点后运行。) }`

### `type NodeTemplate { Kind string (Kind 是生成节点 ID 前缀背后的稳定 id。); Title string (Title 是框标签与面板行文本。); Subtitle string (Subtitle 是较暗的第二行。); Badge string (Badge 是行右缘短标签。); Accent s.Color (Accent 同时为面板条与节点填充上色。); Status theme.Status (Status 为节点实时指示器设初值。); Variant NodeVariant (Variant 设置节点的视觉角色。); In, Out bool (In、Out 在 Ports 为空时为生成节点提供旧式把手。); Ports []Socket (Ports 若设置，则以命名 socket 取代把手。); Fields []NodeField (Fields 是标签下打包的起始标签/值行。) }`

### `type NodeToolbarOptions { Graph *FlowGraph (Graph 定位编辑器当前选中的节点。); Gap float32 (Gap 是节点顶与工具栏底边之间的 DIPs。) }`

### `type NodeVariant { int }`

### `type Palette { Canvas style.Color (Canvas 衬整屏，NodeFill 为节点面，NodeBorder 为轮廓。); NodeFill style.Color; NodeBorder style.Color; Pipe style.Color (Pipe 为静止线，PipeLive 为载流线，PipeAlarm 为须操作的 tag 线，Flow 为沿线流动的虚线。); PipeLive style.Color; PipeAlarm style.Color; Flow style.Color; Grid style.Color (Grid 在画布非透明时铺格。); Text style.Color; TextMuted style.Color; Accent style.Color; StateOn style.Color (状态色，用于圆点及 tag 报此状态的节点。); StateOff style.Color; StateWarn style.Color; StateAlarm style.Color; StateFault style.Color; StateUnknown style.Color; DotBorder style.Color (DotBorder 勾状态圆点轮廓，使暗点于暗面上可见。); NodeRadius float32 (度量，单位为画面单位。); BorderWidth float32; PipeWidth float32; TitleSize float32; RowSize float32; DotSize float32; Stub float32 (Stub 为管道离端口后直行距离再拐弯。); Corner float32 (Corner 为管道弯折最大半径。); Arrow float32 (Arrow 为箭头长度。); PortSize float32 (PortSize 为画面显示引线插口时在管端所画正方形的边长（画面单位）。); GridStep float32 (GridStep、GridLine 为画布底纹间距与线宽（画面单位）。); GridLine float32 }`

### `type Point { X float32; Y float32 }`

### `type Port { Node string (Node 为节点 ID，Side 为所接侧面。); Side Side; At *Point (At 为画布点，用于无节点的引线：锁框内支路、天线馈线等。) }`

### `type PortKind { int }`

### `type PortSide { Side }`

### `type Pt { X, Y float64 }`

### `type Resolver { func(tag string) (Value, bool) }`

### `type RouteKind { int }`

### `type Row { Label string; Tag string (Tag 为值来源；空则退回节点 tag。); Kind RowKind; Unit string; Format string (Format 为 RowValue 的浮点动词，如 "%.1f"。); Trend []float64 (Trend 为 RowTrend 数值走势，最旧在前。画面只绘制不管填：); Style Style }`

### `type RowKind { int }`

### `type RowLayout { int }`

### `type ShapeKind { int }`

### `type Side { int }`

### `type Snapshot { map[string]Value }`

### `type Socket { ID string (ID 在节点内唯一，由 FlowEdge 端引用。); Kind PortKind (Kind 标输入或输出 socket。); Side PortSide (Side 为 socket 所在节点边。) }`

### `type State { int }`

### `type Style { Fill string; Border string; Text string; Radius float32; BorderWidth float32 }`

### `type Value { State State; Number float64; Text string; Valid bool; Quality uint8 (Quality 表示该值可信多少，取上列常数。画面标记需标者而非隐藏。); Updated time.Time (Updated 为源上次更新时刻；早于视图 stale 时间的值视为无值。) }`

### `type View { Zoom float32 (Zoom 为一画面单位占多少窗口 DIP。0 表示一次显示整屏，直至操作员放大。); Scroll *ui.ScrollState (Scroll 为画布滚动量。滚动容器与拖拽平移均写入；首次建屏时创建，零值 View 仍可滚动。); Selected string (Selected 为操作员所选节点 ID，Hovered 为指针所在节点 ID。空串表示无。); Hovered string; fit, at float32 (fit 为在上次画布尺寸下显示整屏的倍率，at 为上次实际绘制倍率。构建只知已有尺寸，); want, easeFrom float32 (want 为操作员所求倍率，easeFrom 为缓动起点，easeStart 为起点时刻。绘制倍率读时钟不写时钟，构建只读当前进度。); easeStart time.Time; reveal string (reveal 为请求滚入视口的节点，reveals 为请求次数，同一节点问两次听两次。); reveals int; pan *Point (pan 为进行中的拖拽：指针抓住画布处及当时内容滚动量。); panStart Point; press *Point (press 为画布抓住指针处（画布 DIP），该处释放为选管，滑移释放为拖结束。); look bool (look 为按住总览：移动跟随指针而非掠过，直至松开。); keys ui.Element (keys 为画面自身元素，焦点在屏内时缩放与适配快捷键挂其上。); moved *ui.Signal[int] (moved 计数画面自行变更。1.0 视图建一次，跟相机、选中与指针的部件挂此计数，任一变化则重建它们。); loop *ui.FrameLoop (loop 为缓动缩放尚在途中时所要的帧循环，到位后为 nil。); pending bool (pending 表示尚有未展示的变更，用于唤醒已安静的 loop。) }`

### `type ViewOptions { EnableZoom bool (EnableZoom 添加放大缩小按钮。); EnablePan bool (EnablePan 允许指针拖拽画面，画布可用滚轮与触控板滚动。); ShowFitButton bool (ShowFitButton 添加一次显示整屏的按钮。); EnableHistory bool (EnableHistory 添加前进后退（按钮与键）。本身不承诺：仅经 ResetHistory 或 Commit 的画面有可退状态。); EnableMinimap bool (EnableMinimap 在画布远离工具栏的角浮动整屏缩略图，点击可跳转。墙面已显全屏，不需此项。); ShowPorts bool (ShowPorts 为每条管线两端画方口，编排时显示引线插位。墙面隐藏：操作员读设备而非接线。); MinZoom float32 (MinZoom、MaxZoom 限制缩放；ZoomStep 为按钮每按一次的倍率因子。默认 0.2、4、1.4。); MaxZoom float32; ZoomStep float32; StaleAfter time.Duration (StaleAfter 为值可陈旧多久，超则显示为无而非旧值。) }`

### `type ZoomSelectOptions { Graph *FlowGraph (Graph 支撑 Best Fit 项；没有则省略该项。); Open *ui.Signal[bool] (Open 控制弹出层；宿主由其触发按钮切换。); Change func() (Change 在缩放级别落到相机上之后运行。) }`

## 常量

### `ArrowAlways `

ArrowAlways 总在 To 画，不论流动。

### `ArrowAuto ArrowMode`

ArrowAuto 有流动时在 To 画箭头：零值。

### `ArrowBoth `

ArrowBoth 两端都画。

### `ArrowNever `

ArrowNever 不画。

### `DefaultHistory `

### `DocSchemaVersion `

### `EdgeBezier `

### `EdgeStep `

### `EdgeStraight EdgeKind`

### `FindingOverlap `

FindingOverlap 为两节点部分重叠。

### `FindingSlantHoriz FindingKind`

FindingSlantHoriz 为两侧端口台架不在同一中线上的管，致管线倾斜。

### `FindingSlantVert `

FindingSlantVert 为上下端口中心未对齐的引线。

### `FlowBackward `

FlowBackward 反向。

### `FlowForward `

FlowForward 虚线自 From 向 To。

### `FlowGlow `

FlowGlow 亮头暗尾沿管移动，表示此刻有物在线而非仅可载流。

### `FlowNone FlowKind`

FlowNone 静止管线：零值。

### `FlowPulse `

FlowPulse 单格往返，如轮询检查或联锁。

### `GridCross `

### `GridDots `

### `GridLines `

### `GridNone GridKind`

### `LayoutLR LayoutDir`

LayoutLR 秩自左向右推进；默认。

### `LayoutTB `

LayoutTB 秩自上向下推进。

### `NodeAnnotation `

### `NodeBase NodeVariant`

### `NodeGroup `

### `PortInput PortKind`

### `PortOutput `

### `QualityBad `

### `QualityForced `

### `QualityGood uint8`

### `QualityMasked `

### `QualityUncertain `

### `RouteOrthogonal `

RouteOrthogonal 沿轴圆角折线，需垂直离侧且不横穿中间障碍。

### `RouteStraight RouteKind`

RouteStraight 直线相连：零值，也是本屏管线画法，只走端口间更易目追。

### `RowBracket `

RowBracket 均分宽并列于支线下，联锁一行多读作一项多条件而非多项检查。

### `RowGrid `

RowGrid 尽量多列铺开，如锁框下「external, wind, door」行。

### `RowIndicator RowKind`

RowIndicator 为带状态点的标签：零值。

### `RowStack RowLayout`

RowStack 逐行堆叠，标签起、点止：零值。

### `RowText `

RowText 为带文字值或仅标签。

### `RowTrend `

RowTrend 为 RowValue 并在旁绘制近期走势：同标签读数加走向。

### `RowValue `

RowValue 为带数字的标签，按 Format 与 Unit。

### `ShapeCircle `

ShapeCircle 为填满外框的椭圆。

### `ShapeDiamond `

ShapeDiamond 为菱形，用于开关与判决。

### `ShapeGroup `

ShapeGroup 为子项浅色框，标题在上。

### `ShapePath `

ShapePath 绘制 SVG 路径，用于基元未覆盖的符号：天线、变压器等。数据在 Node.SVG。

### `ShapeRect ShapeKind`

ShapeRect 为普通矩形：零值，未声明形状即为矩形。

### `ShapeRectRound `

ShapeRectRound 为带 palette 圆角的矩形。

### `ShapeTrapezoid `

ShapeTrapezoid 右侧收窄，如滤波器或号筒。

### `ShapeTriangle `

ShapeTriangle 指向右，如放大级。

### `ShapeTriangleUp `

ShapeTriangleUp 指向上。

### `SideBottom `

### `SideCenter `

SideCenter 为正中，用于无起点的引线。

### `SideLeft Side`

### `SideRight `

### `SideTop `

### `StateAlarm `

StateAlarm 须操作员处置。

### `StateFault `

StateFault 故障：级烧、转换坏等。

### `StateOff `

StateOff 未激励、空闲：暗。

### `StateOn `

StateOn 正常运行。

### `StateUnknown State`

StateUnknown 无值或过旧不可信：绘灰。

### `StateWarn `

StateWarn 超出舒适范围仍运行。

