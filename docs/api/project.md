# project

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Assignee(c *ui.Context, people []string; selected *int; o AssigneeOptions)`

Assignee selects a person with avatars; cue Select.

### `Backlog(c *ui.Context, issues *[]Issue; o BacklogOptions)`

Backlog orders issues by drag; cue Drop.

### `Board(c *ui.Context, lanes *[]Lane; o BoardOptions)`

Board adds draggable Kanban cards; cue Drop.

### `Burndown(c *ui.Context, points []BurndownPoint; o BurndownOptions)`

Burndown shows remaining against the ideal line.

### `Changes(c *ui.Context, entries []Change; o ChangesOptions)`

Changes shows a task changelog on a rail.

### `Checklist(c *ui.Context, items *[]ChecklistItem; o ChecklistOptions)`

Checklist edits a checklist; cue Toggle, Pop.

### `Comments(c *ui.Context, comments *[]Comment; draft *string; o CommentsOptions)`

Comments shows a thread with composer; cue Send.

### `Dependencies(c *ui.Context, blockedBy []Link; blocks []Link; opened *string; o DependenciesOptions)`

Dependencies shows blocked-by and blocks links; cue Open.

### `DocCard(c *ui.Context, title string; lastEdit string; o DocCardOptions)`

DocCard shows a document with icon and last edit.

### `Epic(c *ui.Context, title string; children []Task; o EpicOptions)`

Epic shows an epic with child progress.

### `Estimate(c *ui.Context, points *int; o EstimateOptions)`

Estimate selects story point chips; cue Select.

### `IssueCard(c *ui.Context, issue Issue; o IssueCardOptions)`

IssueCard shows key, title, type icon, and priority.

### `IssueHeader(c *ui.Context, issue Issue; status TaskStatus; action *IssueAction; o IssueHeaderOptions)`

IssueHeader shows key, title, status, and actions.

### `Labels(c *ui.Context, labels []string; selected *[]bool)`

Labels toggles colored label picker; cue Toggle.

### `Milestone(c *ui.Context, title string; date string; value float64; o MilestoneOptions)`

Milestone shows a diamond with date and progress.

### `MindMap(c *ui.Context, center string; branches []string; added *int; o MindMapOptions)`

MindMap shows nodes branching from a center; cue Pop.

### `OKR(c *ui.Context, objective string; results []KeyResult; o OKROptions)`

OKR shows an objective with key result bars.

### `Priority(c *ui.Context, level *PriorityLevel; o PriorityOptions)`

Priority selects urgent to low; cue Select.

### `ProjectCard(c *ui.Context, name string; members []string; value float64; o ProjectCardOptions)`

ProjectCard shows name, members, and progress.

### `ProjectHeader(c *ui.Context, name string; tab *string; tabs []string; o ProjectHeaderOptions)`

ProjectHeader shows icon, name, and tabs; cue Select.

### `QuickAdd(c *ui.Context, title *string; due *time.Time; created *bool; o QuickAddOptions)`

QuickAdd enters a task with parsed due; cue Pop.

### `Release(c *ui.Context, version string; items []ReleaseItem; shipped *bool; o ReleaseOptions)`

Release shows version notes and ship; cue Success.

### `Retro(c *ui.Context, columns *[]RetroColumn; o RetroOptions)`

Retro shows went-well, improve, and actions columns; cue Pop.

### `Risks(c *ui.Context, risks []Risk; o RisksOptions)`

Risks shows a likelihood by impact grid.

### `Roadmap(c *ui.Context, quarters []Quarter; o RoadmapOptions)`

Roadmap shows quarters with initiatives.

### `SprintHeader(c *ui.Context, name string; start time.Time; end time.Time; o SprintHeaderOptions)`

SprintHeader shows sprint name, dates, and days left.

### `StandUp(c *ui.Context, people []StandUpPerson; o StandUpOptions)`

StandUp shows yesterday, today, and blockers per person.

### `Status(c *ui.Context, status *TaskStatus; o StatusOptions)`

Status selects status with colored dots; cue Select.

### `Subtasks(c *ui.Context, items *[]Subtask; o SubtasksOptions)`

Subtasks shows a checklist with done count bar; cue Toggle.

### `TaskCard(c *ui.Context, task Task)`

TaskCard shows title, labels, assignee, and due; it lifts.

### `TaskRow(c *ui.Context, task Task; done *bool)`

TaskRow checks a task; the title strikes; cue Toggle.

### `TeamLoad(c *ui.Context, weeks []TeamWeek; o TeamLoadOptions)`

TeamLoad shows weeks by person shaded.

### `Templates(c *ui.Context, templates []Template; selected *int)`

Templates shows template cards; cue Select.

### `TimeTracker(c *ui.Context, running *bool; total *time.Duration; o TimeTrackerOptions)`

TimeTracker starts and stops with total; cue Toggle.

### `Timeline(c *ui.Context, tasks *[]TimelineTask; o TimelineOptions)`

Timeline shows Gantt bars by task; drag resizes; cue Tick.

### `Velocity(c *ui.Context, sprints []Sprint; o VelocityOptions)`

Velocity shows points per sprint bars against their average.

### `Vote(c *ui.Context, cards []string; votes *[]int; o VoteOptions)`

Vote adds dot votes on cards; cue Pop.

### `Watchers(c *ui.Context, people []string; watching *bool; o WatchersOptions)`

Watchers toggles watching and shows avatars; cue Toggle.

### `Whiteboard(c *ui.Context, notes *[]StickyNote)`

Whiteboard drags sticky notes on a canvas; cue Drop.

### `Workload(c *ui.Context, people []WorkloadPerson; o WorkloadOptions)`

Workload shows people with load bars.

## 类型

### `type AssigneeOptions { Title, None string }`

### `type BacklogOptions { Title, Total string }`

### `type BoardOptions { Add, New, Empty string }`

### `type BurndownOptions { Title, Left, Actual, Ideal string }`

### `type BurndownPoint { Day string; Remaining float64; Ideal float64 }`

### `type Change { Who, Text, Time, From, To string }`

### `type ChangesOptions { Title, Empty string }`

### `type ChecklistItem { ID, Title string; Done bool }`

### `type ChecklistOptions { Title, Count, Add, NewItem, Toggle, Empty string }`

### `type Comment { Author, Text, When string }`

### `type CommentsOptions { Title, Placeholder, Send, Author, Empty string }`

### `type DependenciesOptions { Title, BlockedBy, Blocks, None, Open, Clear string }`

### `type DocCardOptions { LastEdit, By, Author, Preview, Icon string }`

### `type EpicOptions { Done, Key string }`

### `type EstimateOptions { Points []int; Label, Unit string }`

### `type Issue { Key, Title, Type, Assignee string; Priority PriorityLevel; Points int }`

### `type IssueAction { uint8 }`

### `type IssueCardOptions { Urgent, High, Medium, Low string }`

### `type IssueHeaderOptions { Edit, Close, Todo, Doing, Done, Urgent, High, Medium, Low string }`

### `type KeyResult { Title string; Current, Target float64 }`

### `type Lane { Title string; Cards []Task }`

### `type Link { Key, Title string; Status TaskStatus }`

### `type MilestoneOptions { Date, Percent, Done string }`

### `type MindMapOptions { Add string }`

### `type OKROptions { Owner, Period, Label string }`

### `type PriorityLevel { uint8 }`

### `type PriorityOptions { Urgent, High, Medium, Low string }`

### `type ProjectCardOptions { Members, One, Icon, Description, Due string }`

### `type ProjectHeaderOptions { Icon, Subtitle string }`

### `type Quarter { Label string; Items []string }`

### `type QuickAddOptions { Placeholder, Add, Due, Added, NoDue, DateFormat string }`

### `type ReleaseItem { Kind ReleaseKind; Text string }`

### `type ReleaseKind { uint8 }`

### `type ReleaseOptions { Ship, Shipped, Draft, Date, Added, Fixed, Changed string }`

### `type RetroColumn { Title string; Cards []string }`

### `type RetroOptions { Add, NewCard string }`

### `type Risk { Title string; Likelihood, Impact int }`

### `type RisksOptions { Title, Likelihood, Impact, Low, Medium, High string }`

### `type RoadmapOptions { Current, Now string }`

### `type Sprint { Name string; Points int }`

### `type SprintHeaderOptions { Left, One, Today, Ended, Day, DateFormat, Goal string }`

### `type StandUpOptions { Yesterday, Today, Blockers, None, Blocked, OnTrack string }`

### `type StandUpPerson { Name, Yesterday, Today, Blockers string }`

### `type StatusOptions { Todo, Doing, Done string }`

### `type StickyNote { ID, Text string; X, Y float64 }`

### `type Subtask { Title string; Done bool }`

### `type SubtasksOptions { Title, Count string }`

### `type Task { ID, Title, Assignee, Due string; Labels []string; Done bool }`

### `type TaskStatus { uint8 }`

### `type TeamLoadOptions { Title, Week string; Weeks []string }`

### `type TeamWeek { Person string; Loads []float64 }`

### `type Template { Title, Description, Icon string }`

### `type TimeTrackerOptions { Start, Stop, Task, Running, Paused string }`

### `type TimelineOptions { Ticks []string }`

### `type TimelineTask { Title string; Start, End float64 }`

### `type VelocityOptions { Title, Average string }`

### `type VoteOptions { Title, Vote, Total, One, Top string }`

### `type WatchersOptions { Watch, Watching, You, One, Many, None string }`

### `type WorkloadOptions { Title, Over, Balanced string }`

### `type WorkloadPerson { Name, Role string; Load float64 }`

## 常量

### `Doing `

### `Done `

### `High `

### `IssueClose `

### `IssueEdit `

### `IssueNone IssueAction`

### `Low `

### `Medium `

### `ReleaseAdded ReleaseKind`

### `ReleaseChanged `

### `ReleaseFixed `

### `Todo TaskStatus`

### `Urgent PriorityLevel`

