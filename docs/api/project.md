# project

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Assignee(people []string; selected *int; o AssigneeOptions) ui.Element`

Assignee selects a person with avatars; cue Select.

### `Backlog(issues *[]Issue; o BacklogOptions) ui.Element`

Backlog orders issues by drag; cue Drop.

### `Board(lanes *[]Lane; o BoardOptions) ui.Element`

Board adds draggable Kanban cards; cue Drop.

### `Burndown(points []BurndownPoint; o BurndownOptions) ui.Element`

Burndown shows remaining against the ideal line.

### `Changes(entries []Change; o ChangesOptions) ui.Element`

Changes shows a task changelog on a rail.

### `Checklist(items *[]ChecklistItem; o ChecklistOptions) ui.Element`

Checklist edits a checklist; cue Toggle, Pop.

### `Comments(comments *[]Comment; draft *string; o CommentsOptions) ui.Element`

Comments shows a thread with composer; cue Send.

### `Dependencies(blockedBy []Link; blocks []Link; opened *string; o DependenciesOptions) ui.Element`

Dependencies shows blocked-by and blocks links; cue Open.

### `DocCard(title string; lastEdit string; o DocCardOptions) ui.Element`

DocCard shows a document with icon and last edit.

### `Epic(title string; children []Task; o EpicOptions) ui.Element`

Epic shows an epic with child progress.

### `Estimate(points *int; o EstimateOptions) ui.Element`

Estimate selects story point chips; cue Select.

### `IssueCard(issue Issue; o IssueCardOptions) ui.Element`

IssueCard shows key, title, type icon, and priority.

### `IssueHeader(issue Issue; status TaskStatus; action *IssueAction; o IssueHeaderOptions) ui.Element`

IssueHeader shows key, title, status, and actions.

### `Labels(labels []string; selected *[]bool) ui.Element`

Labels toggles colored label picker; cue Toggle.

### `Milestone(title string; date string; value float64; o MilestoneOptions) ui.Element`

Milestone shows a diamond with date and progress.

### `MindMap(center string; branches []string; added *int; o MindMapOptions) ui.Element`

MindMap shows nodes branching from a center; cue Pop.

### `OKR(objective string; results []KeyResult; o OKROptions) ui.Element`

OKR shows an objective with key result bars.

### `Priority(level *PriorityLevel; o PriorityOptions) ui.Element`

Priority selects urgent to low; cue Select.

### `ProjectCard(name string; members []string; value float64; o ProjectCardOptions) ui.Element`

ProjectCard shows name, members, and progress.

### `ProjectHeader(name string; tab *string; tabs []string; o ProjectHeaderOptions) ui.Element`

ProjectHeader shows icon, name, and tabs; cue Select.

### `QuickAdd(title *string; due *time.Time; created *bool; o QuickAddOptions) ui.Element`

QuickAdd enters a task with parsed due; cue Pop.

### `Release(version string; items []ReleaseItem; shipped *bool; o ReleaseOptions) ui.Element`

Release shows version notes and ship; cue Success.

### `Retro(columns *[]RetroColumn; o RetroOptions) ui.Element`

Retro shows went-well, improve, and actions columns; cue Pop.

### `Risks(risks []Risk; o RisksOptions) ui.Element`

Risks shows a likelihood by impact grid.

### `Roadmap(quarters []Quarter; o RoadmapOptions) ui.Element`

Roadmap shows quarters with initiatives.

### `SprintHeader(name string; start time.Time; end time.Time; o SprintHeaderOptions) ui.Element`

SprintHeader shows sprint name, dates, and days left.

### `StandUp(people []StandUpPerson; o StandUpOptions) ui.Element`

StandUp shows yesterday, today, and blockers per person.

### `Status(status *TaskStatus; o StatusOptions) ui.Element`

Status selects status with colored dots; cue Select.

### `Subtasks(items *[]Subtask; o SubtasksOptions) ui.Element`

Subtasks shows a checklist with done count bar; cue Toggle.

### `TaskCard(task Task) ui.Element`

TaskCard shows title, labels, assignee, and due; it lifts.

### `TaskRow(task Task; done *bool) ui.Element`

TaskRow checks a task; the title strikes; cue Toggle.

### `TeamLoad(weeks []TeamWeek; o TeamLoadOptions) ui.Element`

TeamLoad shows weeks by person shaded.

### `Templates(templates []Template; selected *int) ui.Element`

Templates shows template cards; cue Select.

### `TimeTracker(running *bool; total *time.Duration; o TimeTrackerOptions) ui.Element`

TimeTracker starts and stops with total; cue Toggle.

### `Timeline(tasks *[]TimelineTask; o TimelineOptions) ui.Element`

Timeline shows Gantt bars by task; drag resizes; cue Tick.

### `Velocity(sprints []Sprint; o VelocityOptions) ui.Element`

Velocity shows points per sprint bars against their average.

### `Vote(cards []string; votes *[]int; o VoteOptions) ui.Element`

Vote adds dot votes on cards; cue Pop.

### `Watchers(people []string; watching *bool; o WatchersOptions) ui.Element`

Watchers toggles watching and shows avatars; cue Toggle.

### `Whiteboard(notes *[]StickyNote) ui.Element`

Whiteboard drags sticky notes on a canvas; cue Drop.

### `Workload(people []WorkloadPerson; o WorkloadOptions) ui.Element`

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

