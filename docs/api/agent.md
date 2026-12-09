# agent

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `AgentAvatar(name string; image *ui.Bitmap; working func() bool) ui.Element`

AgentAvatar is an avatar whose ring pulses while working.

### `AgentBoard(label string; agents []BoardAgent; o AgentBoardOptions) ui.Element`

AgentBoard shows agents as cards in status columns; cards move.

### `AgentHandoff(from string; to string; note string; at time.Time) ui.Element`

AgentHandoff is an arrow between two agents with a note.

### `AgentStatus(state func() RunState; o AgentStatusOptions) ui.Element`

AgentStatus shows a state dot and text.

### `AgentWelcome(greeting string; prompts []Suggestion; capabilities []Capability; chosen *int; o AgentWelcomeOptions) ui.Element`

AgentWelcome greets with starter prompts and capabilities; rises in.

### `AnswerActions(text string; vote *int; o AnswerActionsOptions) ui.Element`

AnswerActions are copy, retry, like and dislike.

### `Approval(tool string; action string; reason string; decision *Decision; o ApprovalOptions) ui.Element`

Approval asks "allow this action?" with Allow and Deny.

### `Artifact(name string; kind ArtifactKind; meta string; o ArtifactOptions) ui.Element`

Artifact is a card of a generated file with open.

### `Branches(current *int; total int; o BranchesOptions) ui.Element`

Branches switches between answers with a position.

### `Citation(n int; src Source) ui.Element`

Citation is a numbered chip opening a source.

### `ContextFiles(label string; files *[]ContextFile; o ContextFilesOptions) ui.Element`

ContextFiles shows attached files as chips with remove.

### `ContextMeter(used func() int; limit int; o ContextMeterOptions) ui.Element`

ContextMeter is a ring of context used; warns near full.

### `CostMeter(amount float64; budget float64; currency string; o CostMeterOptions) ui.Element`

CostMeter shows spend against a budget; digits roll.

### `EvalScore(label string; checks []EvalCheck; o EvalScoreOptions) ui.Element`

EvalScore shows scores per check with pass marks.

### `ImageGenerating(prompt string; progress func() float64) ui.Element`

ImageGenerating is a sheen placeholder with a percent.

### `Memories(label string; facts *[]Memory; o MemoriesOptions) ui.Element`

Memories lists remembered facts with delete.

### `ModelPicker(label string; models []Model; selected *int) ui.Element`

ModelPicker lists models with speed and cost tags.

### `Plan(label string; steps []PlanStep; o PlanOptions) ui.Element`

Plan shows steps with pending, running and done marks.

### `PromptBox(draft *string; model string; onSend func(text string); o PromptBoxOptions) ui.Element`

PromptBox is a large prompt input with model and attach.

### `PromptHistory(entries []string; at *int; o PromptHistoryOptions) ui.Element`

PromptHistory recalls earlier prompts with Up and Down; cue Tick.

### `PromptLibrary(label string; prompts []SavedPrompt; query *string; chosen *int; o PromptLibraryOptions) ui.Element`

PromptLibrary searches saved prompts; a click selects one.

### `ProposedDiff(path string; diff string; decision *Decision; o ProposedDiffOptions) ui.Element`

ProposedDiff shows a diff with Apply and Reject.

### `RateAnswer(rating *int; reasons []string; reason *int; sent *bool; o RateAnswerOptions) ui.Element`

RateAnswer takes a thumb, then a reason, then sends.

### `Reasoning(body string; open *bool; o ReasoningOptions) ui.Element`

Reasoning is a collapsible reasoning panel; height springs.

### `RunTimeline(label string; steps []RunStep; o RunTimelineOptions) ui.Element`

RunTimeline shows steps of a run as growing waterfall bars.

### `SearchSteps(label string; steps []SearchStep) ui.Element`

SearchSteps shows search phases; the running one spins.

### `SlashCommands(label string; commands []Command; query *string; chosen *string; o SlashCommandsOptions) ui.Element`

SlashCommands lists the commands matching a "/" prompt.

### `SourceCard(n int; src Source) ui.Element`

SourceCard shows a title, host and snippet; lifts on hover.

### `StopButton(running func() bool; o StopButtonOptions) ui.Element`

StopButton is a square stop that pulses while running.

### `StreamCode(lang string; code string; done func() bool; o StreamCodeOptions) ui.Element`

StreamCode is a code block filling as it streams.

### `StreamText(text string; done bool) ui.Element`

StreamText shows text token by token with a caret.

### `Suggestions(label string; prompts []Suggestion; draft *string) ui.Element`

Suggestions are prompt chips; a tap fills the box.

### `SystemPrompt(label string; text *string; o SystemPromptOptions) ui.Element`

SystemPrompt is an editor with a token count.

### `TaskProgress(label string; steps []string; current func() int; o TaskProgressOptions) ui.Element`

TaskProgress shows the current step and a filling bar.

### `Temperature(value *float64; o TemperatureOptions) ui.Element`

Temperature is a slider from Precise to Creative.

### `Thinking(since time.Time; o ThinkingOptions) ui.Element`

Thinking is a shimmering label with the elapsed time.

### `TokenCount(used func() int; limit int; o TokenCountOptions) ui.Element`

TokenCount shows tokens used of a limit; digits roll.

### `ToolCall(name string; args string; state func() StepState; open *bool; o ToolCallOptions) ui.Element`

ToolCall shows a tool name, arguments and status; it expands.

### `ToolResult(name string; body string; open *bool; o ToolResultOptions) ui.Element`

ToolResult is a collapsible result body with copy.

### `VoiceOrb(level func() float64; o VoiceOrbOptions) ui.Element`

VoiceOrb is an orb whose size follows a level.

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

### `type ReasoningOptions { Took time.Duration (Took is the thinking time; zero shows Title alone.); Title, Format string (Title is the plain header; Format words it with Took.) }`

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

