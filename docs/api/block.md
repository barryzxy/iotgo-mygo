# block

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `DeployPipeline(stages []Stage; selected *int; o DeployPipelineOptions) ui.Element`

DeployPipeline 是一条部署流水线：顶上一步一条连接线，底下一行一段，

### `LatencyTable(rows []ServiceLatency; selected *string; o LatencyTableOptions) ui.Element`

LatencyTable 是一张服务延迟表：每行内嵌一条 sparkline、两个分位数、

### `ReleaseGate(checks []GateCheck; decided *bool; o ReleaseGateOptions) ui.Element`

ReleaseGate 是一屏发布前检查：三态清单、一句汇总、一个只有清干净才按得动的

### `ReviewPanel(files []ReviewFile; picked *string; comments *[]ReviewComment; draft *string; o ReviewPanelOptions) ui.Element`

ReviewPanel 是一屏代码评审：左一栏改动文件，右一份差异，底下一条评论线程，

### `StatusPage(services []ServiceUptime; at *time.Time; o StatusPageOptions) ui.Element`

StatusPage 是一屏服务状态：一句总览、一张服务网格、每个服务一条 uptime、

### `TeamDirectory(people []Person; query *string; picked *string; o TeamDirectoryOptions) ui.Element`

TeamDirectory 是一份成员名录：一句搜索加一排角色筛选，底下是一格一格的头像卡。

## 类型

### `type DeployPipelineOptions { Title string; Total string (Total 跟在合计用时后面，吃一个时长。); States [4]string (States 依次是 Pending、Running、Done、Failed。); Envs [4]string (Envs 依次是 Development、Preview、Staging、Production。) }`

### `type GateCheck { Name string; Detail string; State GateState }`

### `type GateState { uint8 }`

### `type LatencyTableOptions { Title string; Slow float64 (Slow 是 p95 的告警线：越过它的行才挂 Degraded 那枚徽章。零则不判。); Columns [6]string (Columns 依次是服务、区域、趋势、p50、p95、状态那六列的标题。); Degraded string (Degraded 是告警徽章上的那句。); OnTime string (OnTime 是未越线那一行的平实读数。); Unit string (Unit 跟在毫秒数后面。) }`

### `type Person { Name string; Role string; Detail string; Status display.PresenceStatus }`

### `type ReleaseGateOptions { Title string; Ship string; Copy string; AllClear string (AllClear 是一个阻断项都没有时那句结论。); Blocked string (Blocked 说还剩几项挡着，吃一个数字。); Warned string (Warned 说还剩几项值得看一眼，吃一个数字。); Released string (Released 是宿主已经按下发布之后的结论。); States [3]string (States 依次给 Passed、Warned、Blocked 三态命名。) }`

### `type ReviewComment { project.Comment }`

### `type ReviewFile { Name string; Group string; Old string; New string; Added int; Deleted int }`

### `type ReviewPanelOptions { Title string; Files string; Author string; Approve string (Approve 与 Changes 是页眉那两个动作的名字。); Changes string; Approved string (Approved 与 Requested 是按下动作后落进草稿的那句。); Requested string; Comments string (Comments、Placeholder、Send 是评论线程那三句。); Placeholder string; Send string; Empty string (Empty 是线程一条都没有时那句。); Diff code.DiffTextOptions (Diff 透给正文：分栏与否、要不要复用那份 DiffState 都在里面。) }`

### `type ServiceLatency { Name string; Region string; P50 float64; P95 float64; Spark []float64 }`

### `type ServiceUptime { Name string; Detail string; Status dashboard.Status; Days []dashboard.UptimeDay; Notes []string }`

### `type Stage { Name string; Env devtools.Stage; State devtools.StepState; Run time.Duration; Note string }`

### `type StatusPageOptions { Title string; Services string; Events string; AllUp string; Impact string; Updated string; States [3]string }`

### `type TeamDirectoryOptions { Title string; Search string (Search 是搜索框的提示语，兼作它的无障碍名。); Empty string (Empty 是一个人都没剩下时那句。); Roles *[]string (Roles 是宿主存下的已勾选角色；nil 就没筛选项，这块不收。); Presence [4]string (Presence 依次给 Offline、Online、Away、Busy 四态说话。) }`

## 常量

### `GateBlocked `

GateBlocked 没清掉就不该按发布。

### `GatePassed GateState`

GatePassed 这一项已经清了。零值同义，跟 dashboard.Up、devtools.StepPending 一个口径。

### `GateWarned `

GateWarned 可以放行，但得有人知道。

