# devtools

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `BuildLog(c *ui.Context, steps []BuildStep; o BuildLogOptions)`

BuildLog shows timed build steps; folds report changes; cue Toggle.

### `CPU(c *ui.Context, cores []float64; o CPUOptions)`

CPU shows each core's load as a bar.

### `Cache(c *ui.Context, s CacheStats; o CacheOptions)`

Cache shows a cache's hit rate and size.

### `Cron(c *ui.Context, jobs []CronJob; o CronOptions)`

Cron lists scheduled jobs counting down to their next run.

### `Deploy(c *ui.Context, d DeployInfo; o DeployOptions)`

Deploy is a deploy card with its steps.

### `Deploys(c *ui.Context, deploys []DeployRecord; rollback *string; o DeploysOptions)`

Deploys lists deploy history with rollback; cue Warning.

### `EnvBadge(c *ui.Context, stage Stage; o EnvBadgeOptions)`

EnvBadge is an environment pill colored by stage.

### `Errors(c *ui.Context, groups []ErrorGroup; selected *string; o ErrorsOptions)`

Errors lists grouped errors with counts; cue Select.

### `Events(c *ui.Context, events []Event; filter *string; o EventsOptions)`

Events is an event stream with a filter; cue Tick.

### `FPS(c *ui.Context, history []float64; o FPSOptions)`

FPS shows the frame rate with its recent history.

### `Flags(c *ui.Context, flags *[]Flag; o FlagsOptions)`

Flags toggles feature flags; cue Toggle.

### `FlameGraph(c *ui.Context, root Frame; selected *string; o FlameGraphOptions)`

FlameGraph stacks frames by width; picks a name; cue Select.

### `Health(c *ui.Context, checks []Check; o HealthOptions)`

Health lists endpoints with their recent checks.

### `Inspector(c *ui.Context, root Node; selected *string; o InspectorOptions)`

Inspector shows an element tree and props; cue Select.

### `LevelFilter(c *ui.Context, on *[4]bool; counts [4]int; o LevelFilterOptions)`

LevelFilter toggles Debug to Error chips with counts; cue Toggle.

### `LogView(c *ui.Context, lines []LogLine; query *string; follow *bool; o LogViewOptions)`

LogView shows leveled logs with search and follow; cue Toggle.

### `Memory(c *ui.Context, samples []float64; limit float64; o MemoryOptions)`

Memory charts heap use over time against a limit.

### `Metrics(c *ui.Context, metrics []Metric; o MetricsOptions)`

Metrics shows metric charts in a grid.

### `Migrations(c *ui.Context, migrations []Migration; o MigrationsOptions)`

Migrations shows applied and pending schema changes.

### `Ping(c *ui.Context, hosts []PingHost; o PingOptions)`

Ping shows recent latency as dots; new samples pop in.

### `Pods(c *ui.Context, pods []Pod; o PodsOptions)`

Pods lists containers with status and load.

### `Query(c *ui.Context, sql *string; o QueryOptions)`

Query edits SQL; blank SQL never runs; cue Tap.

### `QueryResult(c *ui.Context, columns []string; rows [][]string; elapsed time.Duration; o QueryResultOptions)`

QueryResult is a result grid with count and time.

### `Queues(c *ui.Context, queues []Queue; o QueuesOptions)`

Queues lists job queues with their depth.

### `RateLimit(c *ui.Context, used int64; limit int64; reset time.Time; o RateLimitOptions)`

RateLimit shows requests against a limit; zero reset hides it.

### `RequestDetail(c *ui.Context, req RequestInfo; tab *int; o RequestDetailOptions)`

RequestDetail shows headers and body tabs; cue Select.

### `Requests(c *ui.Context, requests []Request; selected *string; o RequestsOptions)`

Requests lists requests with method, status and time; cue Select.

### `Schema(c *ui.Context, table string; columns []Column; o SchemaOptions)`

Schema shows a table's columns and types.

### `Secrets(c *ui.Context, secrets []Secret; o SecretsOptions)`

Secrets lists masked secrets; reveal reports a change; cue Toggle.

### `ServiceMap(c *ui.Context, services []Service; calls []Call; selected *string; o ServiceMapOptions)`

ServiceMap draws services by call depth; picks one; cue Select.

### `SpanDetail(c *ui.Context, span Span; attrs []Attr; o SpanDetailOptions)`

SpanDetail shows a span's timing and attributes.

### `StateTree(c *ui.Context, root StateNode; o StateTreeOptions)`

StateTree shows app state; changed values flash; cue Toggle.

### `Tables(c *ui.Context, tables []Table; selected *string; o TablesOptions)`

Tables lists database tables with rows and size; cue Select.

### `Traces(c *ui.Context, spans []Span; selected *string; o TracesOptions)`

Traces is a span waterfall that picks spans; cue Select.

### `Webhooks(c *ui.Context, deliveries []Delivery; retry *string; o WebhooksOptions)`

Webhooks lists deliveries; Retry sets retry; cue Send.

## 类型

### `type Attr { Key, Value string }`

### `type BuildLogOptions { Title, Running, Passed, Failed string }`

### `type BuildStep { Name string; State StepState; Duration time.Duration; Lines []string }`

### `type CPUOptions { Title, Core, Average string }`

### `type CacheOptions { Title, HitRate, Hits, Misses, Keys, Evictions, Of, Idle string }`

### `type CacheStats { Hits, Misses, Keys, Evictions, Size, Capacity int64; History []float64 }`

### `type Call { From, To, Rate string; Failing bool }`

### `type Check { Endpoint string; State HealthState; Latency time.Duration; History []bool }`

### `type Column { Name, Type, Default, Ref string; Nullable, Primary bool }`

### `type CronJob { Name, Schedule string; Next time.Time; Paused, Failed bool }`

### `type CronOptions { Title, Next, Due, Paused, Failed string }`

### `type Delivery { ID, Event, URL, When string; Status, Attempts int }`

### `type DeployInfo { Commit, Message, Author, Branch string; Stage Stage; Steps []DeployStep }`

### `type DeployOptions { Running, Ready, Failed, Queued string; Stages [4]string }`

### `type DeployRecord { ID, Version, Commit, Author, When string; Current, Failed bool }`

### `type DeployStep { Name string; State StepState; Duration time.Duration }`

### `type DeploysOptions { Title, Current, Failed, Rollback, Label string }`

### `type EnvBadgeOptions { Stages [4]string }`

### `type ErrorGroup { ID, Type, Message, Last string; Count, Users int64; Trend []float64; Resolved bool }`

### `type ErrorsOptions { Title, Label, Event, Events, User, Users, Resolved, Empty string }`

### `type Event { ID, Time, Name, Detail string }`

### `type EventsOptions { Title, Filter, Empty string }`

### `type FPSOptions { Unit, Low string; Target float64 }`

### `type Flag { Key, Description string; On bool; Rollout int }`

### `type FlagsOptions { Title, Count, Rollout string }`

### `type FlameGraphOptions { Title, Samples, Share string }`

### `type Frame { Name string; Value int64; Children []Frame }`

### `type Header { Name, Value string }`

### `type HealthOptions { Title, Healthy, Count, Passed string; States [3]string }`

### `type HealthState { int }`

### `type InspectorOptions { Title, Label, Props, Pick, None string }`

### `type Level { int }`

### `type LevelFilterOptions { Levels [4]string }`

### `type LogLine { ID, Time, Message, Source string; Level Level }`

### `type LogViewOptions { Title, Search, Follow, Empty string; Levels [4]string; Height float32 }`

### `type MemoryOptions { Title, Value, Peak, Limit string }`

### `type Metric { Name, Unit string; Points []float64; Lower bool }`

### `type MetricsOptions { Change string }`

### `type Migration { ID, Name, At string; Applied bool }`

### `type MigrationsOptions { Title, Applied, Pending, Next string }`

### `type Node { ID, Tag string; Props []Attr; Children []Node }`

### `type PingHost { Name string; Seq int; Samples []PingSample }`

### `type PingOptions { Title, Avg, Loss, Down string }`

### `type PingSample { RTT time.Duration; Lost bool }`

### `type Pod { Name, Age string; Status PodStatus; Restarts int; CPU, Memory float64 }`

### `type PodStatus { int }`

### `type PodsOptions { Title, Ready, Restarts, CPU, Memory string; Statuses [4]string }`

### `type QueryOptions { Title, Database, Placeholder, Run, Line, Lines string }`

### `type QueryResultOptions { Title, Row, Rows, Empty, Null string; Height float32 }`

### `type Queue { Name string; Depth int64; Workers int; Oldest time.Duration }`

### `type QueuesOptions { Title, Worker, Workers, Oldest, Waiting string; Warn int64 }`

### `type RateLimitOptions { Title, Used, Left, Limited, Resets, Reset string }`

### `type Request { ID, Method, Path string; Status int; Time time.Duration; Size int64 }`

### `type RequestDetailOptions { Headers, Body, NoBody string }`

### `type RequestInfo { Method, URL string; Status int; Time time.Duration; Headers []Header; Body string }`

### `type RequestsOptions { Title, Empty, Label string }`

### `type SchemaOptions { Count, Null, Default string }`

### `type Secret { Name, Value, Updated string }`

### `type SecretsOptions { Title, Reveal, Hide, Empty string }`

### `type Service { Name, Icon string; State HealthState }`

### `type ServiceMapOptions { Title, Hint string; States [3]string }`

### `type Span { ID, Parent, Name, Service string; Start, Duration time.Duration; Error bool }`

### `type SpanDetailOptions { Ok, Failed, Attributes, Empty string }`

### `type Stage { int }`

### `type StateNode { Key, Value string; Children []StateNode }`

### `type StateTreeOptions { Title, Count string }`

### `type StepState { int }`

### `type Table { Name string; Rows, Size int64 }`

### `type TablesOptions { Title, Empty, Row, Rows string }`

### `type TracesOptions { Title string }`

### `type WebhooksOptions { Title, Retry, Again, Attempt, Attempts, Timeout, Failing, Delivered string }`

## 常量

### `HealthDegraded `

### `HealthDown `

### `HealthUp HealthState`

### `LevelDebug Level`

### `LevelError `

### `LevelInfo `

### `LevelWarn `

### `PodFailed `

### `PodPending `

### `PodRunning PodStatus`

### `PodTerminating `

### `StageDevelopment Stage`

### `StagePreview `

### `StageProduction `

### `StageStaging `

### `StepDone `

### `StepFailed `

### `StepPending StepState`

### `StepRunning `

