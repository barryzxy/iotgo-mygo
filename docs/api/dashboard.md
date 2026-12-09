# dashboard

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `ActivityFeed(events []Activity; o ActivityFeedOptions) ui.Element`

ActivityFeed lists recent events; new rows slide in.

### `Anomaly(points []Point; flags []int; o AnomalyOptions) ui.Element`

Anomaly charts a series with flagged points pulsing and listed.

### `Churn(rate float64; points []Point; o ChurnOptions) ui.Element`

Churn shows the rate and trend; a rise reads red.

### `Cohort(rows []CohortRow; o CohortOptions) ui.Element`

Cohort shades a retention grid; hover reads a cell.

### `Conversion(stages []FunnelStage; o ConversionOptions) ui.Element`

Conversion shows a funnel with each step's rate.

### `Devices(shares []DeviceShare; o DevicesOptions) ui.Element`

Devices shows device shares as tiles over one split bar.

### `ErrorRate(rate float64; limit float64; o ErrorRateOptions) ui.Element`

ErrorRate shows errors per minute against a limit line.

### `GoalProgress(goals []Goal; o GoalProgressOptions) ui.Element`

GoalProgress shows goal bars by quarter; met goals turn green.

### `HealthRing(score int; o HealthRingOptions) ui.Element`

HealthRing shows health as a filling ring and a band.

### `Incident(title string; events []IncidentEvent; o IncidentOptions) ui.Element`

Incident shows an incident, its status and timeline.

### `Insights(cards []Insight; o InsightsOptions) ui.Element`

Insights lists generated insight cards, staggered in.

### `KPIGrid(tiles []KPI) ui.Element`

KPIGrid shows KPI tiles in two columns; values roll.

### `Latency(p50 float64; p95 float64; p99 float64; o LatencyOptions) ui.Element`

Latency shows three percentiles on tiles and a scale.

### `Leaders(people []Leader; o LeadersOptions) ui.Element`

Leaders ranks performers by score; the top three wear medals.

### `MRR(current float64; new float64; expansion float64; churn float64; currency string; o MRROptions) ui.Element`

MRR shows recurring revenue split into new, expansion and churn.

### `MetricTile(label string; value string; delta string; points []float64; o MetricTileOptions) ui.Element`

MetricTile shows a value, its delta and a sparkline.

### `NPSWidget(promoters int; passives int; detractors int; o NPSWidgetOptions) ui.Element`

NPSWidget shows the score on a scale over three groups.

### `Queue(waiting int; running int; o QueueOptions) ui.Element`

Queue shows jobs waiting and running over one split bar.

### `RangeBar(start *time.Time; end *time.Time; compare *bool; o RangeBarOptions) ui.Element`

RangeBar steps a range by its length; cue Select.

### `Realtime(count int; o RealtimeOptions) ui.Element`

Realtime shows a live count; digits tick, the dot pulses.

### `Regions(regions []RegionValue; o RegionsOptions) ui.Element`

Regions ranks regions with value bars and shares.

### `ReportExport(format *string; formats []string; exported *bool; o ReportExportOptions) ui.Element`

ReportExport picks a format and exports; cue Success.

### `Revenue(points []Point; currency string; period *string; periods []string; o RevenueOptions) ui.Element`

Revenue charts a period with its total; cue Select.

### `SLA(actual float64; target float64; o SLAOptions) ui.Element`

SLA shows met percent against target and error budget.

### `Scorecard(goals []ScoreGoal; o ScorecardOptions) ui.Element`

Scorecard lists goals with progress and a status per row.

### `ServerLoad(cpu float64; memory float64; o ServerLoadOptions) ui.Element`

ServerLoad shows CPU and memory bars that warm with load.

### `Signups(days []SignupDay; o SignupsOptions) ui.Element`

Signups charts signups by day; hover shows a count.

### `StatusGrid(services []Service; o StatusGridOptions) ui.Element`

StatusGrid shows services as colored cells under an overall state.

### `TopPages(pages []PageView; o TopPagesOptions) ui.Element`

TopPages ranks pages with a views bar behind each row.

### `Traffic(sources []Share; o TrafficOptions) ui.Element`

Traffic shows sources as one split bar and ranked rows.

### `Uptime(days []UptimeDay; o UptimeOptions) ui.Element`

Uptime shows day bars by status; hover names a day.

### `Users(points []Point; o UsersOptions) ui.Element`

Users charts active users as bars; hover shows a day.

### `WelcomeBanner(greeting string; summary string; o WelcomeBannerOptions) ui.Element`

WelcomeBanner shows a greeting with the day's summary and stats.

### `WidgetFrame(title string; o WidgetFrameOptions; content func()) ui.Element`

WidgetFrame frames a widget; menu refresh reloads it; cue Tap.

### `WidgetGrid(titles *[]string; o WidgetGridOptions) ui.Element`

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

