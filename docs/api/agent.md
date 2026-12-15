# agent

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `AgentAvatar(name string; image *ui.Bitmap; working func() bool) ui.Element`

AgentAvatar 是一张头像，干活时外圈会脉动。

### `AgentBoard(label string; agents []BoardAgent; o AgentBoardOptions) ui.Element`

AgentBoard 把各个 agent 画成状态列里的卡片；卡片会挪位。

### `AgentHandoff(from string; to string; note string; at time.Time) ui.Element`

AgentHandoff 是两个 agent 之间的一支箭头，带一句备注。

### `AgentStatus(state func() RunState; o AgentStatusOptions) ui.Element`

AgentStatus shows a state dot and text.

### `AgentWelcome(greeting string; prompts []Suggestion; capabilities []Capability; chosen *int; o AgentWelcomeOptions) ui.Element`

AgentWelcome greets with starter prompts and capabilities; rises in.

### `AnswerActions(text string; vote *int; o AnswerActionsOptions) ui.Element`

AnswerActions are copy, retry, like and dislike.

### `Approval(tool string; action string; reason string; decision *Decision; o ApprovalOptions) ui.Element`

Approval asks "allow this action?" with Allow and Deny.

### `Artifact(name string; kind ArtifactKind; meta string; o ArtifactOptions) ui.Element`

Artifact 是一张生成文件的卡片，带打开按钮。

### `Branches(current *int; total int; o BranchesOptions) ui.Element`

Branches switches between answers with a position.

### `Citation(n int; src Source) ui.Element`

Citation 是一枚带编号的 chip，点开就是出处。

### `ContextFiles(label string; files *[]ContextFile; o ContextFilesOptions) ui.Element`

ContextFiles shows attached files as chips with remove.

### `ContextMeter(used func() int; limit int; o ContextMeterOptions) ui.Element`

ContextMeter 是一圈已用的上下文；快满时告警。

### `CostMeter(amount float64; budget float64; currency string; o CostMeterOptions) ui.Element`

CostMeter 对着预算显示已花掉多少；数字会滚动。

### `EvalScore(label string; checks []EvalCheck; o EvalScoreOptions) ui.Element`

EvalScore shows scores per check with pass marks.

### `ImageGenerating(prompt string; progress func() float64) ui.Element`

ImageGenerating 是一张带流光与百分比的占位图。

### `Memories(label string; facts *[]Memory; o MemoriesOptions) ui.Element`

Memories 列出记下的事实，每条可删。

### `ModelPicker(label string; models []Model; selected *int) ui.Element`

ModelPicker 列出模型，带速度与花费标签。

### `Plan(label string; steps []PlanStep; o PlanOptions) ui.Element`

Plan shows steps with pending, running and done marks.

### `PromptBox(draft *string; model string; onSend func(text string); o PromptBoxOptions) ui.Element`

PromptBox 是一个大号输入框，带模型选择与附件。

### `PromptHistory(entries []string; at *int; o PromptHistoryOptions) ui.Element`

PromptHistory recalls earlier prompts with Up and Down; cue Tick.

### `PromptLibrary(label string; prompts []SavedPrompt; query *string; chosen *int; o PromptLibraryOptions) ui.Element`

PromptLibrary searches saved prompts; a click selects one.

### `ProposedDiff(path string; diff string; decision *Decision; o ProposedDiffOptions) ui.Element`

ProposedDiff shows a diff with Apply and Reject.

### `RateAnswer(rating *int; reasons []string; reason *int; sent *bool; o RateAnswerOptions) ui.Element`

RateAnswer takes a thumb, then a reason, then sends.

### `Reasoning(body string; open *bool; o ReasoningOptions) ui.Element`

Reasoning 是一块可折叠的思考面板；高度走弹簧。

### `RunTimeline(label string; steps []RunStep; o RunTimelineOptions) ui.Element`

RunTimeline shows steps of a run as growing waterfall bars.

### `SearchSteps(label string; steps []SearchStep) ui.Element`

SearchSteps 列出搜索的几段；正在跑的那段转圈。

### `SlashCommands(label string; commands []Command; query *string; chosen *string; o SlashCommandsOptions) ui.Element`

SlashCommands 列出与「/」开头的输入相匹配的命令。

### `SourceCard(n int; src Source) ui.Element`

SourceCard 显示标题、站点与摘要；悬停时抬起。

### `StopButton(running func() bool; o StopButtonOptions) ui.Element`

StopButton 是一颗方形停止键，运行中会脉动。

### `StreamCode(lang string; code string; done func() bool; o StreamCodeOptions) ui.Element`

StreamCode 是一段随流式一点点填满的代码块。

### `StreamText(text string; done bool) ui.Element`

StreamText shows text token by token with a caret.

### `Suggestions(label string; prompts []Suggestion; draft *string) ui.Element`

Suggestions are prompt chips; a tap fills the box.

### `SystemPrompt(label string; text *string; o SystemPromptOptions) ui.Element`

SystemPrompt 是一个带 token 计数的编辑器。

### `TaskProgress(label string; steps []string; current func() int; o TaskProgressOptions) ui.Element`

TaskProgress shows the current step and a filling bar.

### `Temperature(value *float64; o TemperatureOptions) ui.Element`

Temperature 是一根滑块，从 Precise 一路到 Creative。

### `Thinking(since time.Time; o ThinkingOptions) ui.Element`

Thinking 是一枚会流光的标签，写着已经想了多久。

### `TokenCount(used func() int; limit int; o TokenCountOptions) ui.Element`

TokenCount 显示上限里已用掉多少 token；数字会滚动。

### `ToolCall(name string; args string; state func() StepState; open *bool; o ToolCallOptions) ui.Element`

ToolCall 显示工具名、参数与状态；可以展开。

### `ToolResult(name string; body string; open *bool; o ToolResultOptions) ui.Element`

ToolResult 是一块可折叠的结果正文，带复制。

### `VoiceOrb(level func() float64; o VoiceOrbOptions) ui.Element`

VoiceOrb 是一颗光球，大小跟着音量走。

## 类型

### `type AgentBoardOptions { Status AgentStatusOptions; Empty string }`

### `type AgentStatusOptions { Idle, Working, Blocked, Done string }`

### `type AgentWelcomeOptions { Subtitle string }`

### `type AnswerActionsOptions { Copy, Retry, Like, Dislike string }`

### `type ApprovalOptions { Title, Allow, Deny, Allowed, Denied string }`

### `type ArtifactKind { uint8 }`

### `type ArtifactOptions { Open string }`

### `type BoardAgent { Name, Task string; Status RunState }`

### `type BranchesOptions { Format string; Back, Forth string }`

### `type Capability { Icon, Title, Text string }`

### `type Command { Name, Description, Icon string }`

### `type ContextFile { Name string; Size int64 }`

### `type ContextFilesOptions { Remove, Empty string }`

### `type ContextMeterOptions { Label, Tokens, Warning string }`

### `type CostMeterOptions { Label, Budget, Used string }`

### `type Decision { uint8 }`

### `type EvalCheck { Name string; Score, Pass float64 }`

### `type EvalScoreOptions { Passed string }`

### `type MemoriesOptions { Count, Empty, Remove string }`

### `type Memory { Fact, Saved string }`

### `type Model { Name, Description, Speed, Cost, Provider string }`

### `type PlanOptions { Format string }`

### `type PlanStep { Title, Detail string; State StepState }`

### `type PromptBoxOptions { Placeholder, Attach, Send, Hint string }`

### `type PromptHistoryOptions { Label, Older, Newer, Format string }`

### `type PromptLibraryOptions { Placeholder, Empty string }`

### `type ProposedDiffOptions { Apply, Reject, Applied, Rejected string }`

### `type RateAnswerOptions { Question, Like, Dislike, Send, Thanks string }`

### `type ReasoningOptions { Took time.Duration (Took 是想了多久；传零就只显 Title。); Title, Format string (Title 是那行光秃秃的标题；Format 负责把 Took 措进去。) }`

### `type RunState { uint8 }`

### `type RunStep { Name string; Duration time.Duration; State StepState }`

### `type RunTimelineOptions { Format string }`

### `type SavedPrompt { Title, Body, Tag string }`

### `type SearchStep { Label, Detail string; Count int; State StepState }`

### `type SlashCommandsOptions { Empty string }`

### `type Source { Title, Host, URL, Snippet string }`

### `type StepState { uint8 }`

### `type StopButtonOptions { Label string }`

### `type StreamCodeOptions { Copy string }`

### `type Suggestion { Text, Icon string }`

### `type SystemPromptOptions { Placeholder, Tokens, Hint string }`

### `type TaskProgressOptions { Format, Finished string }`

### `type TemperatureOptions { Label, Precise, Balanced, Creative string }`

### `type ThinkingOptions { Label string; Format string }`

### `type TokenCountOptions { Label, Left, Over string }`

### `type ToolCallOptions { Pending, Running, Done, Failed, Input string }`

### `type ToolResultOptions { Lines, Copy string }`

### `type VoiceOrbOptions { Label string }`

## 常量

### `Allowed `

### `Blocked `

### `Code `

### `Denied `

### `Document ArtifactKind`

### `Done `

### `Idle RunState`

### `Image `

### `Sheet `

### `StepDone `

### `StepFailed `

### `StepPending StepState`

### `StepRunning `

### `Undecided Decision`

### `Web `

### `Working `

