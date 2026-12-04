# agent

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `AgentAvatar(c *ui.Context, name string; image *ui.Bitmap; working bool)`

AgentAvatar is an avatar whose ring pulses while working.

### `AgentBoard(c *ui.Context, label string; agents []BoardAgent; o AgentBoardOptions)`

AgentBoard shows agents as cards in status columns; cards move.

### `AgentHandoff(c *ui.Context, from string; to string; note string; at time.Time)`

AgentHandoff is an arrow between two agents with a note.

### `AgentStatus(c *ui.Context, state RunState; o AgentStatusOptions)`

AgentStatus shows a state dot and text.

### `AgentWelcome(c *ui.Context, greeting string; prompts []Suggestion; capabilities []Capability; chosen *int; o AgentWelcomeOptions)`

AgentWelcome greets with starter prompts and capabilities; rises in.

### `AnswerActions(c *ui.Context, text string; vote *int; o AnswerActionsOptions)`

AnswerActions are copy, retry, like and dislike.

### `Approval(c *ui.Context, tool string; action string; reason string; decision *Decision; o ApprovalOptions)`

Approval asks "allow this action?" with Allow and Deny.

### `Artifact(c *ui.Context, name string; kind ArtifactKind; meta string; o ArtifactOptions)`

Artifact is a card of a generated file with open.

### `Branches(c *ui.Context, current *int; total int; o BranchesOptions)`

Branches switches between answers with a position.

### `Citation(c *ui.Context, n int; src Source)`

Citation is a numbered chip opening a source.

### `ContextFiles(c *ui.Context, label string; files *[]ContextFile; o ContextFilesOptions)`

ContextFiles shows attached files as chips with remove.

### `ContextMeter(c *ui.Context, used int; limit int; o ContextMeterOptions)`

ContextMeter is a ring of context used; warns near full.

### `CostMeter(c *ui.Context, amount float64; budget float64; currency string; o CostMeterOptions)`

CostMeter shows spend against a budget; digits roll.

### `EvalScore(c *ui.Context, label string; checks []EvalCheck; o EvalScoreOptions)`

EvalScore shows scores per check with pass marks.

### `ImageGenerating(c *ui.Context, prompt string; progress float64)`

ImageGenerating is a sheen placeholder with a percent.

### `Memories(c *ui.Context, label string; facts *[]Memory; o MemoriesOptions)`

Memories lists remembered facts with delete.

### `ModelPicker(c *ui.Context, label string; models []Model; selected *int)`

ModelPicker lists models with speed and cost tags.

### `Plan(c *ui.Context, label string; steps []PlanStep; o PlanOptions)`

Plan shows steps with pending, running and done marks.

### `PromptBox(c *ui.Context, draft *string; model string; onSend func(text string); o PromptBoxOptions)`

PromptBox is a large prompt input with model and attach.

### `PromptHistory(c *ui.Context, entries []string; at *int; o PromptHistoryOptions)`

PromptHistory recalls earlier prompts with Up and Down; cue Tick.

### `PromptLibrary(c *ui.Context, label string; prompts []SavedPrompt; query *string; chosen *int; o PromptLibraryOptions)`

PromptLibrary searches saved prompts; a click selects one.

### `ProposedDiff(c *ui.Context, path string; diff string; decision *Decision; o ProposedDiffOptions)`

ProposedDiff shows a diff with Apply and Reject.

### `RateAnswer(c *ui.Context, rating *int; reasons []string; reason *int; sent *bool; o RateAnswerOptions)`

RateAnswer takes a thumb, then a reason, then sends.

### `Reasoning(c *ui.Context, body string; open *bool; o ReasoningOptions)`

Reasoning is a collapsible reasoning panel; height springs.

### `RunTimeline(c *ui.Context, label string; steps []RunStep; o RunTimelineOptions)`

RunTimeline shows steps of a run as growing waterfall bars.

### `SearchSteps(c *ui.Context, label string; steps []SearchStep)`

SearchSteps shows search phases; the running one spins.

### `SlashCommands(c *ui.Context, label string; commands []Command; query string; chosen *string; o SlashCommandsOptions)`

SlashCommands lists the commands matching a "/" prompt.

### `SourceCard(c *ui.Context, n int; src Source)`

SourceCard shows a title, host and snippet; lifts on hover.

### `StopButton(c *ui.Context, running bool; o StopButtonOptions)`

StopButton is a square stop that pulses while running.

### `StreamCode(c *ui.Context, lang string; code string; done bool; o StreamCodeOptions)`

StreamCode is a code block filling as it streams.

### `StreamText(c *ui.Context, text string; done bool)`

StreamText shows text token by token with a caret.

### `Suggestions(c *ui.Context, label string; prompts []Suggestion; draft *string)`

Suggestions are prompt chips; a tap fills the box.

### `SystemPrompt(c *ui.Context, label string; text *string; o SystemPromptOptions)`

SystemPrompt is an editor with a token count.

### `TaskProgress(c *ui.Context, label string; steps []string; current int; o TaskProgressOptions)`

TaskProgress shows the current step and a filling bar.

### `Temperature(c *ui.Context, value *float64; o TemperatureOptions)`

Temperature is a slider from Precise to Creative.

### `Thinking(c *ui.Context, since time.Time; o ThinkingOptions)`

Thinking is a shimmering label with the elapsed time.

### `TokenCount(c *ui.Context, used int; limit int; o TokenCountOptions)`

TokenCount shows tokens used of a limit; digits roll.

### `ToolCall(c *ui.Context, name string; args string; state StepState; open *bool; o ToolCallOptions)`

ToolCall shows a tool name, arguments and status; it expands.

### `ToolResult(c *ui.Context, name string; body string; open *bool; o ToolResultOptions)`

ToolResult is a collapsible result body with copy.

### `VoiceOrb(c *ui.Context, level float64; o VoiceOrbOptions)`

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

