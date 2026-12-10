# chart

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Annotated(label string; labels []string; series []Series; notes []Note; at *int; o AnnotatedOptions) ui.Element`

Annotated draws lines with labeled notes on points.

### `Area(label string; labels []string; series []Series; at *int; o AreaOptions) ui.Element`

Area 在各折线系列下方填充。

### `Bars(label string; labels []string; vs []float64; at *int; o BarsOptions) ui.Element`

Bars 为每个标签画一根竖柱。

### `BoxPlot(label string; groups []Group; at *int; o BoxPlotOptions) ui.Element`

BoxPlot draws quartile boxes and whiskers per group.

### `Bubble(label string; points []Point; at *int; o BubbleOptions) ui.Element`

Bubble 按 Size 摆放圆点。

### `Bullet(label string; value float64; target float64; o BulletOptions) ui.Element`

Bullet sets a bar against a target and ranges.

### `Bump(label string; labels []string; series []Series; at *int; o BumpOptions) ui.Element`

Bump draws ranks over labels; at picks series.

### `Candles(label string; candles []Candle; at *int; o CandlesOptions) ui.Element`

Candles draws bodies from open to close on wicks.

### `ChartCard(title string; value string; delta float64; o ChartCardOptions; content func()) ui.Element`

ChartCard frames a chart under a title, value and change.

### `Choropleth(label string; regions []GeoRegion; at *int; o ChoroplethOptions) ui.Element`

Choropleth 按值由低到高填充区域，Web Mercator 拟合多边形。

### `Combo(label string; labels []string; bars Series; line Series; at *int; o ComboOptions) ui.Element`

Combo 左柱右线。

### `Crosshair(label string; labels []string; series []Series; at *int; o CrosshairOptions) ui.Element`

Crosshair crosses the hovered point, reading values.

### `Dendrogram(label string; leaves []string; joins []Join; at *int; o DendrogramOptions) ui.Element`

Dendrogram draws cluster joins; at picks a leaf.

### `Donut(label string; names []string; vs []float64; at *int; o DonutOptions) ui.Element`

Donut is a ring with the total in its center.

### `DotPlot(label string; labels []string; vs []float64; at *int; o DotPlotOptions) ui.Element`

DotPlot sets a dot per category, first on top.

### `Dumbbell(label string; labels []string; from Series; to Series; at *int; o DumbbellOptions) ui.Element`

Dumbbell 每类用两点连线，第一点在上。

### `ErrorBars(label string; labels []string; vs []float64; errs []float64; at *int; o ErrorBarsOptions) ui.Element`

ErrorBars draws points with whiskers of plus or minus errs.

### `Funnel(label string; names []string; vs []float64; at *int; o FunnelOptions) ui.Element`

Funnel 按值收窄阶段，并保留各自比率。

### `Gantt(label string; tasks []Task; at *int; o GanttOptions) ui.Element`

Gantt 按时间画任务条，首条在上。

### `GaugeChart(label string; value float64; lo float64; hi float64; o GaugeChartOptions) ui.Element`

GaugeChart is a half arc with bands and a needle.

### `GroupedBars(label string; labels []string; series []Series; at *int; o GroupedBarsOptions) ui.Element`

GroupedBars 每个标签并排摆放各系列的柱。

### `HBars(label string; labels []string; vs []float64; at *int; o HBarsOptions) ui.Element`

HBars draws horizontal bars, the first on top.

### `Heatmap(label string; rows []string; cols []string; vs [][]float64; at *int; o HeatmapOptions) ui.Element`

Heatmap 按值为格着色；at 行优先计数。

### `Histogram(label string; vs []float64; at *int; o HistogramOptions) ui.Element`

Histogram 把值计入等宽 bin。

### `Line(label string; labels []string; series []Series; at *int; o LineOptions) ui.Element`

Line 在坐标轴上画折线系列。

### `Lollipop(label string; labels []string; vs []float64; at *int; o LollipopOptions) ui.Element`

Lollipop 每标签画茎到圆点。

### `Marimekko(label string; cols []string; series []Series; at *int; o MarimekkoOptions) ui.Element`

Marimekko 列宽为合计，内堆份额。

### `NetworkGraph(label string; nodes []string; edges []Edge; at *int; o NetworkGraphOptions) ui.Element`

NetworkGraph 环节点；节点可拖。

### `OHLC(label string; candles []Candle; at *int; o OHLCOptions) ui.Element`

OHLC 在区间线上标 open/close。

### `Parallel(label string; axes []string; rows []Series; at *int; o ParallelOptions) ui.Element`

Parallel 各行自有刻度横轴绘制。

### `Pictogram(label string; names []string; vs []float64; glyph string; at *int; o PictogramOptions) ui.Element`

Pictogram 每名填充一行图标。

### `Pie(label string; names []string; vs []float64; at *int; o PieOptions) ui.Element`

Pie 分圆；选中扇区抬起。

### `PolarArea(label string; names []string; vs []float64; at *int; o PolarAreaOptions) ui.Element`

PolarArea 按值定等角扇形大小。

### `Population(label string; groups []string; left Series; right Series; at *int; o PopulationOptions) ui.Element`

Population 每组背靠背双柱。

### `Radar(label string; spokes []string; series []Series; at *int; o RadarOptions) ui.Element`

Radar 在辐条上画系列；at 选辐条。

### `RadialBars(label string; names []string; vs []float64; at *int; o RadialBarsOptions) ui.Element`

RadialBars 画同心弧，首系列在最外。

### `RangeBand(label string; labels []string; mid []float64; lo []float64; hi []float64; at *int; o RangeBandOptions) ui.Element`

RangeBand 在 lo–hi 带内画线。

### `Rings(label string; names []string; vs []float64; at *int; o RingsOptions) ui.Element`

Rings 画进度环；vs 为 0..1。

### `Sankey(label string; nodes []string; flows []Flow; at *int; o SankeyOptions) ui.Element`

Sankey 按流量宽连节点。

### `Scatter(label string; points []Point; at *int; o ScatterOptions) ui.Element`

Scatter 在双轴上放点。

### `Slope(label string; names []string; from Series; to Series; at *int; o SlopeOptions) ui.Element`

Slope 连接每名在两列间的值。

### `SparkBars(label string; vs []float64; o SparkBarsOptions) ui.Element`

SparkBars 是无轴微型柱图。

### `Sparkline(label string; vs []float64; o SparklineOptions) ui.Element`

Sparkline 是无轴微型折线。

### `Spline(label string; labels []string; series []Series; at *int; o SplineOptions) ui.Element`

Spline 用平滑曲线过各点。

### `StackedArea(label string; labels []string; series []Series; at *int; o StackedAreaOptions) ui.Element`

StackedArea 填充系列层层相叠。

### `StackedBars(label string; labels []string; series []Series; at *int; o StackedBarsOptions) ui.Element`

StackedBars 每标签堆叠各系列柱。

### `StepLine(label string; labels []string; series []Series; at *int; o StepLineOptions) ui.Element`

StepLine 阶梯绘制系列。

### `Stream(label string; labels []string; series []Series; at *int; o StreamOptions) ui.Element`

Stream 沿中线堆叠面积。

### `Streaming(label string; vs []float64; o StreamingOptions) ui.Element`

Streaming 随新值到达左滚折线。vs 作快照读取；

### `Sunburst(label string; roots []Node; at *int; o SunburstOptions) ui.Element`

Sunburst 环套份额；at 按序索引节点。

### `Threshold(label string; labels []string; vs []float64; limit float64; at *int; o ThresholdOptions) ui.Element`

Threshold 画线；超限点变 danger。

### `ToggleLegend(label string; labels []string; series []Series; hidden *[]bool; at *int; o ToggleLegendOptions) ui.Element`

ToggleLegend 画线；图例按 hidden 藏系列。

### `TreeDiagram(label string; roots []Node; at *int; o TreeDiagramOptions) ui.Element`

TreeDiagram 用方框连节点；at 索引节点。

### `Treemap(label string; roots []Node; at *int; o TreemapOptions) ui.Element`

Treemap 按值嵌套矩形；at 索引节点。

### `Venn(label string; sets []string; counts []float64; at *int; o VennOptions) ui.Element`

Venn 用区域计数重叠 2 或 3 集合。

### `Violin(label string; groups []Group; at *int; o ViolinOptions) ui.Element`

Violin 镜像各组密度曲线。

### `Waffle(label string; names []string; vs []float64; at *int; o WaffleOptions) ui.Element`

Waffle 按占比填满 10×10 格。

### `Waterfall(label string; labels []string; deltas []float64; at *int; o WaterfallOptions) ui.Element`

Waterfall 阶梯起落至合计。

### `WeekdayBars(label string; weeks []Series; at *int; o WeekdayBarsOptions) ui.Element`

WeekdayBars 每周各 weekday 并排画柱。

### `YearHeat(label string; start time.Time; counts []float64; at *int; o YearHeatOptions) ui.Element`

YearHeat 从 start 起逐日着色单元格。

### `ZoomChart(label string; labels []string; series []Series; from *int; to *int; o ZoomChartOptions) ui.Element`

ZoomChart 显示 from..to；brush 选取区间。

## 类型

### `type AnnotatedOptions { LineOptions }`

### `type AreaOptions { LineOptions }`

### `type BarsOptions { LineOptions }`

### `type BoxPlotOptions { Height float32 (Height 为图表高度；零则用默认。); Format string (Format 打印数值；空则用 "%g"。); Tip string (Tip words a group: name, median, lower, upper quartile.) }`

### `type BubbleOptions { LineOptions }`

### `type BulletOptions { Bands []float64 (Bands are rising range tops behind the bar.); Format, Target string (Format prints values; Target names the mark.) }`

### `type BumpOptions { Height float32 (Height 为图表高度；零则用默认。); Tip string (Tip words a point: series, rank, label.) }`

### `type Candle { Label string; Open, High, Low, Close float64 }`

### `type CandlesOptions { Height float32 (Height 为图表高度；零则用默认。); Format string (Format 打印数值；空则用 "%g"。); Tip string (Tip words a candle: label, open, high, low, close.) }`

### `type ChartCardOptions { Delta string (Delta prints the change; "%+.1f%%" when empty.); Down bool (Down marks a fall as good, as for costs.) }`

### `type ChoroplethOptions { Height float32 (Height 为地图高度；零则用默认。); Format string (Format 打印区域值；空则用 "%g"。) }`

### `type ComboOptions { Height float32 (Height 为图表高度；零则用默认。); Format, Line string (Format prints bars, Line the line; "%g" default.) }`

### `type CrosshairOptions { LineOptions }`

### `type DendrogramOptions { Height float32 (Height 为图表高度；零则用默认。) }`

### `type DonutOptions { Size float32; Format, Total string (Format prints values; Total names the sum.) }`

### `type DotPlotOptions { LineOptions }`

### `type DumbbellOptions { LineOptions }`

### `type Edge { From, To int }`

### `type ErrorBarsOptions { Height float32 (Height 为图表高度；零则用默认。); Format string (Format 打印数值；空则用 "%g"。); Tip string (Tip words a point: label, value, error.) }`

### `type Flow { From, To int; Value float64 }`

### `type FunnelOptions { Format, Rate string (Format prints a value; Rate takes a stage's percent kept.) }`

### `type GanttOptions { Height float32 (Height 为图表高度；零则用默认。); Date string (Date 为 Go layout；默认 "Jan 2"。) }`

### `type GaugeChartOptions { Bands []float64 (Bands are rising band tops: green, amber, red.); Size float32; Format string (Format prints the value; "%g" when empty.) }`

### `type GeoPoint { Lon, Lat float64 }`

### `type GeoRegion { ID, Label string; Value float64; Polygons []Polygon }`

### `type Group { Name string; Values []float64 }`

### `type GroupedBarsOptions { LineOptions }`

### `type HBarsOptions { LineOptions }`

### `type HeatmapOptions { LineOptions }`

### `type HistogramOptions { Bins int (Bins is the bar count; zero gives 10.); Height float32; Format string (Format prints a bin edge; "%g" when empty.) }`

### `type Join { A, B int; Height float64 }`

### `type LineOptions { Height float32 (Height 为图表高度；零则用默认。); Format string (Format 打印数值；空则用 "%g"。) }`

### `type LollipopOptions { LineOptions }`

### `type MarimekkoOptions { LineOptions }`

### `type NetworkGraphOptions { Height float32 (Height 为图表高度；零则用默认。) }`

### `type Node { Name string; Value float64; Children []Node }`

### `type Note { At, Series int; Text string }`

### `type OHLCOptions { CandlesOptions }`

### `type ParallelOptions { LineOptions }`

### `type PictogramOptions { Per float64 (Per is one icon's value; zero gives 1.); Format string (Format 打印数值；空则用 "%g"。) }`

### `type PieOptions { Size float32 (Size is the pie's width; zero gives the default.); Format string (Format 打印数值；空则用 "%g"。) }`

### `type Point { Name string; X, Y, Size float64 }`

### `type PolarAreaOptions { PieOptions }`

### `type Polygon { Rings [][]GeoPoint }`

### `type PopulationOptions { LineOptions }`

### `type RadarOptions { PieOptions }`

### `type RadialBarsOptions { PieOptions }`

### `type RangeBandOptions { Height float32 (Height 为图表高度；零则用默认。); Format string (Format 打印数值；空则用 "%g"。); Tip string (Tip words a point: label, value, low, high.) }`

### `type RingsOptions { PieOptions }`

### `type SankeyOptions { LineOptions }`

### `type ScatterOptions { LineOptions }`

### `type Series { Name string; Values []float64 }`

### `type SlopeOptions { LineOptions }`

### `type SparkBarsOptions { SparklineOptions }`

### `type SparklineOptions { Width, Height float32 (Width and Height; zero gives the defaults.); Format string (Format prints a hovered value; "%g" when empty.) }`

### `type SplineOptions { LineOptions }`

### `type StackedAreaOptions { LineOptions }`

### `type StackedBarsOptions { LineOptions }`

### `type StepLineOptions { LineOptions }`

### `type StreamOptions { LineOptions }`

### `type StreamingOptions { Window int (Window 为可见点数；零则 30。); Height float32 (Height 为图表高度；零则用默认。); Format string (Format 打印数值；空则用 "%g"。) }`

### `type SunburstOptions { PieOptions }`

### `type Task { Name string; Start, End time.Time }`

### `type ThresholdOptions { Height float32 (Height 为图表高度；零则用默认。); Format string (Format 打印数值；空则用 "%g"。); Limit string (Limit words the limit line; it takes the value.) }`

### `type ToggleLegendOptions { LineOptions }`

### `type TreeDiagramOptions { Height float32 (Height 为图表高度；零则用默认。) }`

### `type TreemapOptions { LineOptions }`

### `type VennOptions { Size float32 (Size is the chart's width; zero gives the default.); Format string (Format 打印计数；空则用 "%g"。); Join string (Join joins set names; " & " default.) }`

### `type ViolinOptions { Height float32 (Height 为图表高度；零则用默认。); Format string (Format 打印数值；空则用 "%g"。); Tip string (Tip words a group: name, median, count.) }`

### `type WaffleOptions { PieOptions }`

### `type WaterfallOptions { Height float32; Format, Total string (Format prints a value; Total names the last bar.) }`

### `type WeekdayBarsOptions { Height float32 (Height 为图表高度；零则用默认。); Format string (Format 打印数值；空则用 "%g"。); Days [7]string (Days names Monday to Sunday; English when empty.) }`

### `type YearHeatOptions { Cell float32 (Cell is a day's side; zero gives the default.); Format string (Format 打印计数；空则用 "%g"。); Date string (Date 为 Go layout；默认 "Jan 2"。) }`

### `type ZoomChartOptions { Height float32 (Height 为图表高度；零则用默认。); Format string (Format 打印数值；空则用 "%g"。); Brush string (Brush names the range strip for assistive technology.) }`

