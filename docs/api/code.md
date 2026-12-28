# code

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Annotated(lang string; code string; notes []Note) ui.Element`

Annotated shows code with numbered notes beside its lines.

### `AnsiText(label string; text string; o AnsiTextOptions) ui.Element`

AnsiText draws captured ANSI text with its colors.

### `Base64Tool(label string; text *string; encode *bool; o Base64ToolOptions) ui.Element`

Base64Tool encodes or decodes between two panes; cue Tick.

### `Blame(label string; lines []BlameLine; o BlameOptions) ui.Element`

Blame shows code beside who changed each line and when.

### `BranchPicker(label string; branches []Branch; current *int; query *string; o BranchPickerOptions) ui.Element`

BranchPicker lists branches to search and pick; cue Select.

### `Breadcrumb(label string; parts []string; at *int) ui.Element`

Breadcrumb is a folder, file and symbol path; cue Tap.

### `CallStack(label string; list []StackFrame; current *int) ui.Element`

CallStack shows frames with the current one marked.

### `Checks(label string; checks []Check; o ChecksOptions) ui.Element`

Checks lists CI checks with spinners, results and run times.

### `CodeBlock(lang string; code string; o CodeBlockOptions) ui.Element`

CodeBlock is numbered, highlighted code with a language and copy.

### `CodeEditor(st *editor.State; o CodeEditorOptions) ui.Element`

CodeEditor is MyGo's code editor between file and status bars.

### `CodeTabs(files []CodeFile; current *int) ui.Element`

CodeTabs shows files as tabs over numbered code.

### `CommandLine(label string; history []Command; draft *string; onRun func(cmd string); o CommandLineOptions) ui.Element`

CommandLine is a prompt input with history and output rows.

### `Commit(hash string; message string; author string; at time.Time; o CommitOptions) ui.Element`

Commit is an author, message, age and hash; cue Pop.

### `CommitGraph(label string; commits []GraphCommit) ui.Element`

CommitGraph draws lanes, merges and dots beside commits.

### `Console(label string; entries []LogEntry; filter *int; o ConsoleOptions) ui.Element`

Console shows log rows filtered by level; cue Toggle.

### `DebugBar(running bool; o DebugBarOptions) ui.Element`

DebugBar has a status pill and five debugger actions.

### `DiffText(name string; oldText string; newText string; o DiffTextOptions) ui.Element`

DiffText 比较两段文本，宿主不必先备一份编辑器状态：拿到 git diff 的两端、固件配置

```go
code.DiffText("main.go", before, after, code.DiffTextOptions{State: a.st})
```

### `DiffView(st *editor.DiffState; split *bool; o DiffViewOptions) ui.Element`

DiffView is MyGo's diff viewer under a file bar.

### `Env(label string; vars []EnvVar; shown *bool; o EnvOptions) ui.Element`

Env shows KEY=value rows, values masked until shown; cue Toggle.

### `ErrorOverlay(title string; detail string; open *bool; o ErrorOverlayOptions; content func()) ui.Element`

ErrorOverlay slides a compile error panel down over dimmed content.

### `FileHeader(filePath string; lang string; o FileHeaderOptions) ui.Element`

FileHeader is a path, language and actions bar.

### `Gutter(lang string; code string; breakpoints *[]int; o GutterOptions) ui.Element`

Gutter shows code whose line numbers toggle breakpoints.

### `HashTool(label string; text *string; o HashToolOptions) ui.Element`

HashTool shows the SHA-256 of text in blocks; digests cross-fade.

### `JSONFormat(label string; text *string; o JSONFormatOptions) ui.Element`

JSONFormat formats or minifies JSON; cue Success, Error.

### `KeyTable(label string; groups []KeyGroup) ui.Element`

KeyTable lists keyboard shortcuts as key caps by group.

### `Language(label string; shares []LangShare) ui.Element`

Language is a bar of language shares whose segments grow.

### `LineHighlight(lang string; code string; marked []int) ui.Element`

LineHighlight shows numbered code with marked lines that pulse once.

### `Minimap(label string; lang string; code string; visible int; at *int; o MinimapOptions) ui.Element`

Minimap draws a file's tokens small under a viewport box.

### `Outline(label string; symbols []Symbol; selected *int; o OutlineOptions) ui.Element`

Outline lists a file's symbols in sections by kind.

### `PackageCard(p Package; o PackageCardOptions) ui.Element`

PackageCard shows a package, stats and install copy; cue Pop.

### `Playground(label string; st *editor.State; output *string; onRun func(code string); o PlaygroundOptions) ui.Element`

Playground is an editor, Run and output; cue Tap.

### `Problems(label string; problems []Problem; selected *int; o ProblemsOptions) ui.Element`

Problems lists errors and warnings by file under their tallies.

### `PullRequest(pr PR; o PullRequestOptions) ui.Element`

PullRequest is a title, status, branches, checks and reviewers card.

### `REPL(label string; history *[]REPLLine; draft *string; o REPLOptions) ui.Element`

REPL evaluates arithmetic in a terminal with history; cue Send.

### `RegexTester(label string; pattern *string; text *string; o RegexTesterOptions) ui.Element`

RegexTester marks and lists a pattern's matches in a text.

### `Snippet(title string; lang string; code string; o SnippetOptions) ui.Element`

Snippet is short code with a title and copy.

### `StackTrace(message string; list []StackFrame; open *bool; o StackTraceOptions) ui.Element`

StackTrace shows an error over frames; open shows library frames.

### `SymbolSearch(label string; symbols []Symbol; query *string; chosen *int; o SymbolSearchOptions) ui.Element`

SymbolSearch filters symbols as typed, marking the match; cue Select.

### `Terminal(label string; lines []string; o TerminalOptions) ui.Element`

Terminal shows output under a title bar and blinking prompt.

### `UnixTime(label string; epoch *int64; o UnixTimeOptions) ui.Element`

UnixTime converts between an epoch and a date; cue Tick.

### `Variables(label string; vars []Variable) ui.Element`

Variables is a titled tree of names, values and types.

### `Watches(label string; watches *[]Watch; o WatchesOptions) ui.Element`

Watches shows expressions and values; add and remove.

## 类型

### `type AnsiTextOptions { Height float32 (Height caps the view; zero shows all lines.); Font string (Font family; monospace by default.); Size float32 (Size is the line font size.); Palette *ansi.Palette (Palette recolors the 256 indexes.); Background, Foreground style.Color (Background and Foreground are the canvas and ink.) }`

### `type Base64ToolOptions { Encode, Decode, Invalid string; YourText, Base64, Copy string (YourText and Base64 name the two panes.) }`

### `type BlameLine { Author, Text string; At time.Time }`

### `type BlameOptions { Lang string (Lang highlights the code; empty leaves it plain.); FormatAge func(age time.Duration) string }`

### `type Branch { Name string; Ahead, Behind int }`

### `type BranchPickerOptions { Placeholder, Empty, Current string }`

### `type Check { Name string; State CheckState; Duration time.Duration }`

### `type CheckState { uint8 }`

### `type ChecksOptions { Passing, Running string }`

### `type CodeBlockOptions { Title string (Title is a file name shown before the language.); Copy string }`

### `type CodeEditorOptions { Height float32 (Height of the editor; zero gives the default.); Name string (Name is the file shown above; empty hides the bar.); Format, Lines, Edited string (Format words the caret; Lines counts; Edited names the dot.) }`

### `type CodeFile { Name, Lang, Code string }`

### `type Command { Text, Output string }`

### `type CommandLineOptions { Height float32 (Height of the output; zero gives the default.); Prompt string; Placeholder string; Run string }`

### `type CommitOptions { Copy string; Committed string (Committed words the meta line, "%s" taking author then age.); FormatAge func(age time.Duration) string }`

### `type ConsoleOptions { Log, Warn, Error, Empty string }`

### `type DebugBarOptions { Continue, Over, Into, Out, Stop string; Paused, Running string }`

### `type DiffTextOptions { Height float32 (Height 是这一块的高；留空按默认，与 DiffView 同一档。); NoSplit bool (NoSplit 让正文从上下并排（unified）起步而不是左右分栏。存反一格是故意的：); Copy string (Copy 是栏尾那颗复制补丁按钮的文案；留空按 "Copy patch"。); NoCopy bool (NoCopy 不收那颗按钮：补丁另有去处（贴进评论、宿主自己写剪贴板）时用。); Split, Unified string (Split 与 Unified 是切换开关上的两段文案。); State *editor.DiffState (State 是要复用的那份 DiffState。留空就由件自造，于是展开的行与滚到的位置) }`

### `type DiffViewOptions { Height float32 (Height of the viewer; zero gives the default.); Name string (Name is the file compared.); Split, Unified string }`

### `type EnvOptions { Show, Hide, Empty string }`

### `type EnvVar { Key, Value string }`

### `type ErrorOverlayOptions { Close string }`

### `type FileHeaderOptions { Meta string (Meta follows the language, as "128 lines · 4.2 KB".); Copy string }`

### `type GraphCommit { Hash, Message, Author string; Lane int; Parents, Refs []string (Parents are hashes; Refs are its branch and tag names.) }`

### `type GutterOptions { Toggle string }`

### `type HashToolOptions { Text, Copy string }`

### `type JSONFormatOptions { Format, Minify, Valid, Invalid, Text string; FormatError func(err error) string }`

### `type KeyGroup { Name string; Shortcuts []Shortcut }`

### `type LangShare { Name string; Share float64 }`

### `type LogEntry { Level LogLevel; Text, Source string }`

### `type LogLevel { uint8 }`

### `type MinimapOptions { Height float32 (Height of the strip; zero gives the default.) }`

### `type Note { Line int; Text string }`

### `type OutlineOptions { Funcs, Types, Vars, Consts string; Line string (Line words a line, "%d" taking the number.) }`

### `type PR { Number int; Title, Author, Head, Base string; State PRState; Added, Removed int; Checks []Check; Reviewers []string }`

### `type PRState { uint8 }`

### `type Package { Name, Version, Description, License string; Downloads int }`

### `type PackageCardOptions { Copy string; Install string (Install words the command, "%s" taking name then version.); Download string (Download words the count, "%s" taking it compacted.) }`

### `type PlaygroundOptions { Run, Empty, Output string; Height, OutputHeight float32 (Heights of the editor and output; zero gives defaults.) }`

### `type Problem { Severity Severity; File string; Line int; Message string }`

### `type ProblemsOptions { Line string }`

### `type PullRequestOptions { Open, Merged, Closed string; Passing string (Passing words the checks, "%d" taking passed then total.) }`

### `type REPLLine { In, Out string; Err bool }`

### `type REPLOptions { Placeholder, Run string; FormatError func(err error) string; Height float32 (Height caps the history; zero gives the default.) }`

### `type RegexTesterOptions { Pattern, Text, Empty, Invalid string; Matches, At string (Matches words the count; At a match's bounds, "%d" each.); FormatError func(err error) string }`

### `type Severity { uint8 }`

### `type Shortcut { Keys, Action string }`

### `type SnippetOptions { Description string; Copy string }`

### `type StackFrame { Func, File string; Line int; App bool }`

### `type StackTraceOptions { More, Less string }`

### `type Symbol { Kind SymbolKind; Name string; Line int }`

### `type SymbolKind { uint8 }`

### `type SymbolSearchOptions { Placeholder, Empty string; Count string (Count words the tally, "%d" taking shown then total.); Line string (Line words a line, "%d" taking the number.) }`

### `type TerminalOptions { Height float32 (Height of the view; zero gives the default.); Prompt string }`

### `type UnixTimeOptions { Epoch, Date, BadNumber, BadDate, Now string; FormatLong func(t time.Time) string (FormatLong words the date; FormatSince its distance from now.); FormatSince func(now at time.Time) string }`

### `type Variable { Name, Type, Value string; Children []Variable }`

### `type Watch { Expr, Value string }`

### `type WatchesOptions { Placeholder, Add, Remove, Missing, Empty string }`

## 常量

### `CheckFail `

### `CheckPass `

### `CheckPending CheckState`

### `LevelError `

### `LevelLog LogLevel`

### `LevelWarn `

### `PRClosed `

### `PRMerged `

### `PROpen PRState`

### `ProbError Severity`

### `ProbWarning `

### `SymConst `

### `SymFunc SymbolKind`

### `SymType `

### `SymVar `

