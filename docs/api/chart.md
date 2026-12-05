# chart

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Annotated(c *ui.Context, label string; labels []string; series []Series; notes []Note; at *int; o AnnotatedOptions)`

Annotated draws lines with labeled notes on points.

### `Area(c *ui.Context, label string; labels []string; series []Series; at *int; o AreaOptions)`

Area fills under each line series.

### `Bars(c *ui.Context, label string; labels []string; vs []float64; at *int; o BarsOptions)`

Bars draws a vertical bar per label.

### `BoxPlot(c *ui.Context, label string; groups []Group; at *int; o BoxPlotOptions)`

BoxPlot draws quartile boxes and whiskers per group.

### `Bubble(c *ui.Context, label string; points []Point; at *int; o BubbleOptions)`

Bubble places points sized by Size.

### `Bullet(c *ui.Context, label string; value float64; target float64; o BulletOptions)`

Bullet sets a bar against a target and ranges.

### `Bump(c *ui.Context, label string; labels []string; series []Series; at *int; o BumpOptions)`

Bump draws ranks over labels; at picks series.

### `Candles(c *ui.Context, label string; candles []Candle; at *int; o CandlesOptions)`

Candles draws bodies from open to close on wicks.

### `ChartCard(c *ui.Context, title string; value string; delta float64; o ChartCardOptions; content func())`

ChartCard frames a chart under a title, value and change.

### `Choropleth(c *ui.Context, label string; regions []GeoRegion; at *int; o ChoroplethOptions)`

Choropleth fills map regions by value, low to high, on a Web Mercator

### `Combo(c *ui.Context, label string; labels []string; bars Series; line Series; at *int; o ComboOptions)`

Combo draws bars left, a line right.

### `Crosshair(c *ui.Context, label string; labels []string; series []Series; at *int; o CrosshairOptions)`

Crosshair crosses the hovered point, reading values.

### `Dendrogram(c *ui.Context, label string; leaves []string; joins []Join; at *int; o DendrogramOptions)`

Dendrogram draws cluster joins; at picks a leaf.

### `Donut(c *ui.Context, label string; names []string; vs []float64; at *int; o DonutOptions)`

Donut is a ring with the total in its center.

### `DotPlot(c *ui.Context, label string; labels []string; vs []float64; at *int; o DotPlotOptions)`

DotPlot sets a dot per category, first on top.

### `Dumbbell(c *ui.Context, label string; labels []string; from Series; to Series; at *int; o DumbbellOptions)`

Dumbbell joins two dots per category, the first on top.

### `ErrorBars(c *ui.Context, label string; labels []string; vs []float64; errs []float64; at *int; o ErrorBarsOptions)`

ErrorBars draws points with whiskers of plus or minus errs.

### `Funnel(c *ui.Context, label string; names []string; vs []float64; at *int; o FunnelOptions)`

Funnel narrows stages by value, each with its rate kept.

### `Gantt(c *ui.Context, label string; tasks []Task; at *int; o GanttOptions)`

Gantt draws task bars over time, first on top.

### `GaugeChart(c *ui.Context, label string; value float64; lo float64; hi float64; o GaugeChartOptions)`

GaugeChart is a half arc with bands and a needle.

### `GroupedBars(c *ui.Context, label string; labels []string; series []Series; at *int; o GroupedBarsOptions)`

GroupedBars sets each series' bars side by side per label.

### `HBars(c *ui.Context, label string; labels []string; vs []float64; at *int; o HBarsOptions)`

HBars draws horizontal bars, the first on top.

### `Heatmap(c *ui.Context, label string; rows []string; cols []string; vs [][]float64; at *int; o HeatmapOptions)`

Heatmap shades cells by value; at counts row-major.

### `Histogram(c *ui.Context, label string; vs []float64; at *int; o HistogramOptions)`

Histogram counts values into even bins.

### `Line(c *ui.Context, label string; labels []string; series []Series; at *int; o LineOptions)`

Line draws series as lines over axes.

### `Lollipop(c *ui.Context, label string; labels []string; vs []float64; at *int; o LollipopOptions)`

Lollipop draws a stem up to a dot per label.

### `Marimekko(c *ui.Context, label string; cols []string; series []Series; at *int; o MarimekkoOptions)`

Marimekko stacks shares in columns as wide as their totals.

### `NetworkGraph(c *ui.Context, label string; nodes []string; edges []Edge; at *int; o NetworkGraphOptions)`

NetworkGraph rings nodes joined by edges; nodes drag.

### `OHLC(c *ui.Context, label string; candles []Candle; at *int; o OHLCOptions)`

OHLC ticks open and close on range lines.

### `Parallel(c *ui.Context, label string; axes []string; rows []Series; at *int; o ParallelOptions)`

Parallel draws rows across their own scaled axes.

### `Pictogram(c *ui.Context, label string; names []string; vs []float64; glyph string; at *int; o PictogramOptions)`

Pictogram fills a row of icons per name.

### `Pie(c *ui.Context, label string; names []string; vs []float64; at *int; o PieOptions)`

Pie slices a circle; the chosen slice lifts.

### `PolarArea(c *ui.Context, label string; names []string; vs []float64; at *int; o PolarAreaOptions)`

PolarArea sizes equal wedges by value.

### `Population(c *ui.Context, label string; groups []string; left Series; right Series; at *int; o PopulationOptions)`

Population sets two bars back to back per group.

### `Radar(c *ui.Context, label string; spokes []string; series []Series; at *int; o RadarOptions)`

Radar plots series on spokes; at picks a spoke.

### `RadialBars(c *ui.Context, label string; names []string; vs []float64; at *int; o RadialBarsOptions)`

RadialBars draws concentric arcs, the first outermost.

### `RangeBand(c *ui.Context, label string; labels []string; mid []float64; lo []float64; hi []float64; at *int; o RangeBandOptions)`

RangeBand draws a line inside a lo–hi band.

### `Rings(c *ui.Context, label string; names []string; vs []float64; at *int; o RingsOptions)`

Rings draws progress rings; vs run 0 to 1.

### `Sankey(c *ui.Context, label string; nodes []string; flows []Flow; at *int; o SankeyOptions)`

Sankey links nodes by flows as wide as their value.

### `Scatter(c *ui.Context, label string; points []Point; at *int; o ScatterOptions)`

Scatter places points on two axes.

### `Slope(c *ui.Context, label string; names []string; from Series; to Series; at *int; o SlopeOptions)`

Slope joins each name's values across two columns.

### `SparkBars(c *ui.Context, label string; vs []float64; o SparkBarsOptions)`

SparkBars are tiny bars without axes.

### `Sparkline(c *ui.Context, label string; vs []float64; o SparklineOptions)`

Sparkline is a tiny line without axes.

### `Spline(c *ui.Context, label string; labels []string; series []Series; at *int; o SplineOptions)`

Spline draws series as smooth curves through their points.

### `StackedArea(c *ui.Context, label string; labels []string; series []Series; at *int; o StackedAreaOptions)`

StackedArea piles filled series on each other.

### `StackedBars(c *ui.Context, label string; labels []string; series []Series; at *int; o StackedBarsOptions)`

StackedBars piles each series' bar per label.

### `StepLine(c *ui.Context, label string; labels []string; series []Series; at *int; o StepLineOptions)`

StepLine draws series in steps.

### `Stream(c *ui.Context, label string; labels []string; series []Series; at *int; o StreamOptions)`

Stream stacks areas around a center line.

### `Streaming(c *ui.Context, label string; vs []float64; o StreamingOptions)`

Streaming scrolls its line left as values arrive.

### `Sunburst(c *ui.Context, label string; roots []Node; at *int; o SunburstOptions)`

Sunburst rings nested shares; at indexes nodes in order.

### `Threshold(c *ui.Context, label string; labels []string; vs []float64; limit float64; at *int; o ThresholdOptions)`

Threshold draws a line; points past limit turn danger.

### `ToggleLegend(c *ui.Context, label string; labels []string; series []Series; hidden *[]bool; at *int; o ToggleLegendOptions)`

ToggleLegend draws lines whose legend hides series by hidden.

### `TreeDiagram(c *ui.Context, label string; roots []Node; at *int; o TreeDiagramOptions)`

TreeDiagram links nodes as boxes; at indexes nodes.

### `Treemap(c *ui.Context, label string; roots []Node; at *int; o TreemapOptions)`

Treemap nests rectangles by value; at indexes nodes.

### `Venn(c *ui.Context, label string; sets []string; counts []float64; at *int; o VennOptions)`

Venn overlaps 2 or 3 sets with region counts.

### `Violin(c *ui.Context, label string; groups []Group; at *int; o ViolinOptions)`

Violin mirrors each group's density.

### `Waffle(c *ui.Context, label string; names []string; vs []float64; at *int; o WaffleOptions)`

Waffle fills a 10 by 10 grid by share.

### `Waterfall(c *ui.Context, label string; labels []string; deltas []float64; at *int; o WaterfallOptions)`

Waterfall steps up and down to a total.

### `WeekdayBars(c *ui.Context, label string; weeks []Series; at *int; o WeekdayBarsOptions)`

WeekdayBars sets each week's bar side by side per weekday.

### `YearHeat(c *ui.Context, label string; start time.Time; counts []float64; at *int; o YearHeatOptions)`

YearHeat shades a cell per day from start.

### `ZoomChart(c *ui.Context, label string; labels []string; series []Series; from *int; to *int; o ZoomChartOptions)`

ZoomChart shows from to to; a brush picks them.

## 类型

### `type AnnotatedOptions { LineOptions }`

### `type AreaOptions { LineOptions }`

### `type BarsOptions { LineOptions }`

### `type BoxPlotOptions { Height float32 (Height of the chart; zero gives the default.); Format string (Format prints a value; "%g" when empty.); Tip string (Tip words a group: name, median, lower, upper quartile.) }`

### `type BubbleOptions { LineOptions }`

### `type BulletOptions { Bands []float64 (Bands are rising range tops behind the bar.); Format, Target string (Format prints values; Target names the mark.) }`

### `type BumpOptions { Height float32 (Height of the chart; zero gives the default.); Tip string (Tip words a point: series, rank, label.) }`

### `type Candle { Label string; Open, High, Low, Close float64 }`

### `type CandlesOptions { Height float32 (Height of the chart; zero gives the default.); Format string (Format prints a value; "%g" when empty.); Tip string (Tip words a candle: label, open, high, low, close.) }`

### `type ChartCardOptions { Delta string (Delta prints the change; "%+.1f%%" when empty.); Down bool (Down marks a fall as good, as for costs.) }`

### `type ChoroplethOptions { Height float32 (Height of the map; zero gives the default.); Format string (Format prints a region value; "%g" when empty.) }`

### `type ComboOptions { Height float32 (Height of the chart; zero gives the default.); Format, Line string (Format prints bars, Line the line; "%g" default.) }`

### `type CrosshairOptions { LineOptions }`

### `type DendrogramOptions { Height float32 (Height of the chart; zero gives the default.) }`

### `type DonutOptions { Size float32; Format, Total string (Format prints values; Total names the sum.) }`

### `type DotPlotOptions { LineOptions }`

### `type DumbbellOptions { LineOptions }`

### `type Edge { From, To int }`

### `type ErrorBarsOptions { Height float32 (Height of the chart; zero gives the default.); Format string (Format prints a value; "%g" when empty.); Tip string (Tip words a point: label, value, error.) }`

### `type Flow { From, To int; Value float64 }`

### `type FunnelOptions { Format, Rate string (Format prints a value; Rate takes a stage's percent kept.) }`

### `type GanttOptions { Height float32 (Height of the chart; zero gives the default.); Date string (Date is a Go layout; "Jan 2" default.) }`

### `type GaugeChartOptions { Bands []float64 (Bands are rising band tops: green, amber, red.); Size float32; Format string (Format prints the value; "%g" when empty.) }`

### `type GeoPoint { Lon, Lat float64 }`

### `type GeoRegion { ID, Label string; Value float64; Polygons []Polygon }`

### `type Group { Name string; Values []float64 }`

### `type GroupedBarsOptions { LineOptions }`

### `type HBarsOptions { LineOptions }`

### `type HeatmapOptions { LineOptions }`

### `type HistogramOptions { Bins int (Bins is the bar count; zero gives 10.); Height float32; Format string (Format prints a bin edge; "%g" when empty.) }`

### `type Join { A, B int; Height float64 }`

### `type LineOptions { Height float32 (Height of the chart; zero gives the default.); Format string (Format prints a value; "%g" when empty.) }`

### `type LollipopOptions { LineOptions }`

### `type MarimekkoOptions { LineOptions }`

### `type NetworkGraphOptions { Height float32 (Height of the chart; zero gives the default.) }`

### `type Node { Name string; Value float64; Children []Node }`

### `type Note { At, Series int; Text string }`

### `type OHLCOptions { CandlesOptions }`

### `type ParallelOptions { LineOptions }`

### `type PictogramOptions { Per float64 (Per is one icon's value; zero gives 1.); Format string (Format prints a value; "%g" when empty.) }`

### `type PieOptions { Size float32 (Size is the pie's width; zero gives the default.); Format string (Format prints a value; "%g" when empty.) }`

### `type Point { Name string; X, Y, Size float64 }`

### `type PolarAreaOptions { PieOptions }`

### `type Polygon { Rings [][]GeoPoint }`

### `type PopulationOptions { LineOptions }`

### `type RadarOptions { PieOptions }`

### `type RadialBarsOptions { PieOptions }`

### `type RangeBandOptions { Height float32 (Height of the chart; zero gives the default.); Format string (Format prints a value; "%g" when empty.); Tip string (Tip words a point: label, value, low, high.) }`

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

### `type StreamingOptions { Window int (Window is how many values show; zero gives 30.); Height float32 (Height of the chart; zero gives the default.); Format string (Format prints a value; "%g" when empty.) }`

### `type SunburstOptions { PieOptions }`

### `type Task { Name string; Start, End time.Time }`

### `type ThresholdOptions { Height float32 (Height of the chart; zero gives the default.); Format string (Format prints a value; "%g" when empty.); Limit string (Limit words the limit line; it takes the value.) }`

### `type ToggleLegendOptions { LineOptions }`

### `type TreeDiagramOptions { Height float32 (Height of the chart; zero gives the default.) }`

### `type TreemapOptions { LineOptions }`

### `type VennOptions { Size float32 (Size is the chart's width; zero gives the default.); Format string (Format prints a count; "%g" when empty.); Join string (Join joins set names; " & " default.) }`

### `type ViolinOptions { Height float32 (Height of the chart; zero gives the default.); Format string (Format prints a value; "%g" when empty.); Tip string (Tip words a group: name, median, count.) }`

### `type WaffleOptions { PieOptions }`

### `type WaterfallOptions { Height float32; Format, Total string (Format prints a value; Total names the last bar.) }`

### `type WeekdayBarsOptions { Height float32 (Height of the chart; zero gives the default.); Format string (Format prints a value; "%g" when empty.); Days [7]string (Days names Monday to Sunday; English when empty.) }`

### `type YearHeatOptions { Cell float32 (Cell is a day's side; zero gives the default.); Format string (Format prints a count; "%g" when empty.); Date string (Date is a Go layout; "Jan 2" default.) }`

### `type ZoomChartOptions { Height float32 (Height of the chart; zero gives the default.); Format string (Format prints a value; "%g" when empty.); Brush string (Brush names the range strip for assistive technology.) }`

