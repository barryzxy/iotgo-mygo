# devtools

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `BuildLog(steps []BuildStep; o BuildLogOptions) ui.Element`

BuildLog shows timed build steps; folds report changes; cue Toggle.

### `CPU(cores []float64; o CPUOptions) ui.Element`

CPU shows each core's load as a bar.

### `Cache(s CacheStats; o CacheOptions) ui.Element`

Cache shows a cache's hit rate and size.

### `Cron(jobs []CronJob; o CronOptions) ui.Element`

Cron lists scheduled jobs counting down to their next run.

### `Deploy(d DeployInfo; o DeployOptions) ui.Element`

Deploy is a deploy card with its steps.

### `Deploys(deploys []DeployRecord; rollback *string; o DeploysOptions) ui.Element`

Deploys lists deploy history with rollback; cue Warning.

### `EnvBadge(stage Stage; o EnvBadgeOptions) ui.Element`

EnvBadge is an environment pill colored by stage.

### `Errors(groups []ErrorGroup; selected *string; o ErrorsOptions) ui.Element`

Errors lists grouped errors with counts; cue Select.

### `Events(events []Event; filter *string; o EventsOptions) ui.Element`

Events is an event stream with a filter; cue Tick.

### `FPS(history []float64; o FPSOptions) ui.Element`

FPS shows the frame rate with its recent history.

### `Flags(flags *[]Flag; o FlagsOptions) ui.Element`

Flags toggles feature flags; cue Toggle.

### `FlameGraph(root Frame; selected *string; o FlameGraphOptions) ui.Element`

FlameGraph stacks frames by width; picks a name; cue Select.

### `Health(checks []Check; o HealthOptions) ui.Element`

Health lists endpoints with their recent checks.

### `Inspector(root Node; selected *string; o InspectorOptions) ui.Element`

Inspector shows an element tree and props; cue Select.

### `LevelFilter(on *[4]bool; counts [4]int; o LevelFilterOptions) ui.Element`

LevelFilter toggles Debug to Error chips with counts; cue Toggle.

### `LogView(lines []LogLine; query *string; follow *bool; o LogViewOptions) ui.Element`

LogView shows leveled logs with search and follow; cue Toggle.

### `Memory(samples []float64; limit float64; o MemoryOptions) ui.Element`

Memory charts heap use over time against a limit.

### `Metrics(metrics []Metric; o MetricsOptions) ui.Element`

Metrics shows metric charts in a grid.

### `Migrations(migrations []Migration; o MigrationsOptions) ui.Element`

Migrations shows applied and pending schema changes.

### `Ping(hosts []PingHost; o PingOptions) ui.Element`

Ping shows recent latency as dots; new samples pop in.

### `Pods(pods []Pod; o PodsOptions) ui.Element`

Pods lists containers with status and load.

### `Query(sql *string; o QueryOptions) ui.Element`

Query edits SQL; blank SQL never runs; cue Tap.

### `QueryResult(columns []string; rows [][]string; elapsed time.Duration; o QueryResultOptions) ui.Element`

QueryResult is a result grid with count and time.

### `Queues(queues []Queue; o QueuesOptions) ui.Element`

Queues lists job queues with their depth.

### `RateLimit(used int64; limit int64; reset time.Time; o RateLimitOptions) ui.Element`

RateLimit shows requests against a limit; zero reset hides it.

### `RequestDetail(req RequestInfo; tab *int; o RequestDetailOptions) ui.Element`

RequestDetail shows headers and body tabs; cue Select.

### `Requests(requests []Request; selected *string; o RequestsOptions) ui.Element`

Requests lists requests with method, status and time; cue Select.

### `Schema(table string; columns []Column; o SchemaOptions) ui.Element`

Schema shows a table's columns and types.

### `Secrets(secrets []Secret; o SecretsOptions) ui.Element`

Secrets lists masked secrets; reveal reports a change; cue Toggle.

### `ServiceMap(services []Service; calls []Call; selected *string; o ServiceMapOptions) ui.Element`

ServiceMap draws services by call depth; picks one; cue Select.

### `SpanDetail(span Span; attrs []Attr; o SpanDetailOptions) ui.Element`

SpanDetail shows a span's timing and attributes.

### `StateTree(root StateNode; o StateTreeOptions) ui.Element`

StateTree shows app state as a tree of folding keys; cue Toggle.

### `Tables(tables []Table; selected *string; o TablesOptions) ui.Element`

Tables lists database tables with rows and size; cue Select.

### `Traces(spans []Span; selected *string; o TracesOptions) ui.Element`

Traces is a span waterfall that picks spans; cue Select.

### `Webhooks(deliveries []Delivery; retry *string; o WebhooksOptions) ui.Element`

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

