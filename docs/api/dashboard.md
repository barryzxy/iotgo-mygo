# dashboard

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `ActivityFeed(c *ui.Context, events []Activity; o ActivityFeedOptions)`

ActivityFeed lists recent events; new rows slide in.

### `Anomaly(c *ui.Context, points []Point; flags []int; o AnomalyOptions)`

Anomaly charts a series with flagged points pulsing and listed.

### `Churn(c *ui.Context, rate float64; points []Point; o ChurnOptions)`

Churn shows the rate and trend; a rise reads red.

### `Cohort(c *ui.Context, rows []CohortRow; o CohortOptions)`

Cohort shades a retention grid; hover reads a cell.

### `Conversion(c *ui.Context, stages []FunnelStage; o ConversionOptions)`

Conversion shows a funnel with each step's rate.

### `Devices(c *ui.Context, shares []DeviceShare; o DevicesOptions)`

Devices shows device shares as tiles over one split bar.

### `ErrorRate(c *ui.Context, rate float64; limit float64; o ErrorRateOptions)`

ErrorRate shows errors per minute against a limit line.

### `GoalProgress(c *ui.Context, goals []Goal; o GoalProgressOptions)`

GoalProgress shows goal bars by quarter; met goals turn green.

### `HealthRing(c *ui.Context, score int; o HealthRingOptions)`

HealthRing shows health as a filling ring and a band.

### `Incident(c *ui.Context, title string; events []IncidentEvent; o IncidentOptions)`

Incident shows an incident, its status and timeline.

### `Insights(c *ui.Context, cards []Insight; o InsightsOptions)`

Insights lists generated insight cards, staggered in.

### `KPIGrid(c *ui.Context, tiles []KPI)`

KPIGrid shows KPI tiles in two columns; values roll.

### `Latency(c *ui.Context, p50 float64; p95 float64; p99 float64; o LatencyOptions)`

Latency shows three percentiles on tiles and a scale.

### `Leaders(c *ui.Context, people []Leader; o LeadersOptions)`

Leaders ranks performers by score; the top three wear medals.

### `MRR(c *ui.Context, current float64; new float64; expansion float64; churn float64; currency string; o MRROptions)`

MRR shows recurring revenue split into new, expansion and churn.

### `MetricTile(c *ui.Context, label string; value string; delta string; points []float64; o MetricTileOptions)`

MetricTile shows a value, its delta and a sparkline.

### `NPSWidget(c *ui.Context, promoters int; passives int; detractors int; o NPSWidgetOptions)`

NPSWidget shows the score on a scale over three groups.

### `Queue(c *ui.Context, waiting int; running int; o QueueOptions)`

Queue shows jobs waiting and running over one split bar.

### `RangeBar(c *ui.Context, start *time.Time; end *time.Time; compare *bool; o RangeBarOptions)`

RangeBar steps a range by its length; cue Select.

### `Realtime(c *ui.Context, count int; o RealtimeOptions)`

Realtime shows a live count; digits tick, the dot pulses.

### `Regions(c *ui.Context, regions []RegionValue; o RegionsOptions)`

Regions ranks regions with value bars and shares.

### `ReportExport(c *ui.Context, format *string; formats []string; exported *bool; o ReportExportOptions)`

ReportExport picks a format and exports; cue Success.

### `Revenue(c *ui.Context, points []Point; currency string; period *string; periods []string; o RevenueOptions)`

Revenue charts a period with its total; cue Select.

### `SLA(c *ui.Context, actual float64; target float64; o SLAOptions)`

SLA shows met percent against target and error budget.

### `Scorecard(c *ui.Context, goals []ScoreGoal; o ScorecardOptions)`

Scorecard lists goals with progress and a status per row.

### `ServerLoad(c *ui.Context, cpu float64; memory float64; o ServerLoadOptions)`

ServerLoad shows CPU and memory bars that warm with load.

### `Signups(c *ui.Context, days []SignupDay; o SignupsOptions)`

Signups charts signups by day; hover shows a count.

### `StatusGrid(c *ui.Context, services []Service; o StatusGridOptions)`

StatusGrid shows services as colored cells under an overall state.

### `TopPages(c *ui.Context, pages []PageView; o TopPagesOptions)`

TopPages ranks pages with a views bar behind each row.

### `Traffic(c *ui.Context, sources []Share; o TrafficOptions)`

Traffic shows sources as one split bar and ranked rows.

### `Uptime(c *ui.Context, days []UptimeDay; o UptimeOptions)`

Uptime shows day bars by status; hover names a day.

### `Users(c *ui.Context, points []Point; o UsersOptions)`

Users charts active users as bars; hover shows a day.

### `WelcomeBanner(c *ui.Context, greeting string; summary string; o WelcomeBannerOptions)`

WelcomeBanner shows a greeting with the day's summary and stats.

### `WidgetFrame(c *ui.Context, title string; o WidgetFrameOptions; content func())`

WidgetFrame frames a widget; menu refresh reloads it; cue Tap.

### `WidgetGrid(c *ui.Context, titles *[]string; o WidgetGridOptions)`

WidgetGrid lays widgets in two columns, dragged; cue Drop.

## 类型

### `type Activity { ID, Actor, Text, Time, Icon string }`

### `type ActivityFeedOptions { Title, Empty string }`

### `type AnomalyOptions { Title, Flagged string }`

### `type BannerStat { Label, Value string }`

### `type ChurnOptions { Title, Change, Note string }`

### `type CohortOptions { Title, Period, Users string }`

### `type CohortRow { Label string; Size int; Values []float64 }`

### `type ConversionOptions { Title, Overall string }`

### `type DeviceShare { Kind, Icon string; Share float64 }`

### `type DevicesOptions { Title string }`

### `type ErrorRateOptions { Title, Rate, Limit, Over, Within string; History []float64 }`

### `type FunnelStage { Label string; Count int }`

### `type Goal { Quarter string; Current float64; Target float64 }`

### `type GoalProgressOptions { Title, Of, Met string }`

### `type HealthRingOptions { Label, Good, Fair, Poor, Note string }`

### `type IncidentEvent { Stage, Text, Time string }`

### `type IncidentOptions { Timeline, Meta, Ongoing, Fixed string; Resolved bool }`

### `type Insight { Title, Body, Icon, Metric string }`

### `type InsightsOptions { Title, Empty string }`

### `type KPI { Label, Value, Delta, Icon string; Points []float64 }`

### `type LatencyOptions { Title, P50, P95, P99 string }`

### `type Leader { Name, Detail string; Score int }`

### `type LeadersOptions { Title string }`

### `type MRROptions { Title, New, Expansion, Churn, Net string }`

### `type MetricTileOptions { Icon, Note string }`

### `type NPSWidgetOptions { Title, Score, Promoters, Passives, Detractors string }`

### `type PageView { Path string; Views int }`

### `type Point { Label string; Value float64 }`

### `type QueueOptions { Title, Waiting, Running string }`

### `type RangeBarOptions { Compare, Previous, Next, Format, Day, Days string }`

### `type RealtimeOptions { Label, Note string; History []int }`

### `type RegionValue { Name, Code string; Value float64 }`

### `type RegionsOptions { Title, Total string }`

### `type ReportExportOptions { Title, Export, Done string }`

### `type RevenueOptions { Title string }`

### `type SLAOptions { Title, Actual, Target, Met, Missed, Budget string }`

### `type ScoreGoal { Label string; Current, Target float64 }`

### `type ScorecardOptions { Title, Met, Behind, Count, Of string }`

### `type ServerLoadOptions { Title, CPU, Memory, Host string }`

### `type Service { Name, Detail string; Status Status }`

### `type Share { Name, Icon string; Share float64 }`

### `type SignupDay { Label string; Count int }`

### `type SignupsOptions { Title, Total string }`

### `type Status { uint8 }`

### `type StatusGridOptions { Title, AllUp, Issue, Issues string; States [3]string }`

### `type TopPagesOptions { Title, Views string }`

### `type TrafficOptions { Title string }`

### `type UptimeDay { Label string; Status Status }`

### `type UptimeOptions { Title, Uptime string; States [3]string }`

### `type UsersOptions { Title string }`

### `type WelcomeBannerOptions { Icon string; Stats []BannerStat }`

### `type WidgetFrameOptions { Menu, Refresh, Icon, Note string }`

### `type WidgetGridOptions { Hint string }`

## 常量

### `Degraded `

### `Down `

### `Up Status`

