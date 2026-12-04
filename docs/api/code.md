# code

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Annotated(c *ui.Context, lang string; code string; notes []Note)`

Annotated shows code with numbered notes beside its lines.

### `AnsiText(c *ui.Context, label string; text string; o AnsiTextOptions)`

AnsiText draws captured ANSI text with its colors.

### `Base64Tool(c *ui.Context, label string; text *string; encode *bool; o Base64ToolOptions)`

Base64Tool encodes or decodes between two panes; cue Tick.

### `Blame(c *ui.Context, label string; lines []BlameLine; o BlameOptions)`

Blame shows code beside who changed each line and when.

### `BranchPicker(c *ui.Context, label string; branches []Branch; current *int; query *string; o BranchPickerOptions)`

BranchPicker lists branches to search and pick; cue Select.

### `Breadcrumb(c *ui.Context, label string; parts []string; at *int)`

Breadcrumb is a folder, file and symbol path; cue Tap.

### `CallStack(c *ui.Context, label string; list []StackFrame; current *int)`

CallStack shows frames with the current one marked.

### `Checks(c *ui.Context, label string; checks []Check; o ChecksOptions)`

Checks lists CI checks with spinners, results and run times.

### `CodeBlock(c *ui.Context, lang string; code string; o CodeBlockOptions)`

CodeBlock is numbered, highlighted code with a language and copy.

### `CodeEditor(c *ui.Context, st *editor.State; o CodeEditorOptions)`

CodeEditor is MyGo's code editor between file and status bars.

### `CodeTabs(c *ui.Context, files []CodeFile; current *int)`

CodeTabs shows files as tabs over numbered code.

### `CommandLine(c *ui.Context, label string; history []Command; draft *string; onRun func(cmd string); o CommandLineOptions)`

CommandLine is a prompt input with history and output rows.

### `Commit(c *ui.Context, hash string; message string; author string; at time.Time; o CommitOptions)`

Commit is an author, message, age and hash; cue Pop.

### `CommitGraph(c *ui.Context, label string; commits []GraphCommit)`

CommitGraph draws lanes, merges and dots beside commits.

### `Console(c *ui.Context, label string; entries []LogEntry; filter *int; o ConsoleOptions)`

Console shows log rows filtered by level; cue Toggle.

### `DebugBar(c *ui.Context, running bool; o DebugBarOptions)`

DebugBar has a status pill and five debugger actions.

### `DiffView(c *ui.Context, st *editor.DiffState; split *bool; o DiffViewOptions)`

DiffView is MyGo's diff viewer under a file bar.

### `Env(c *ui.Context, label string; vars []EnvVar; shown *bool; o EnvOptions)`

Env shows KEY=value rows, values masked until shown; cue Toggle.

### `ErrorOverlay(c *ui.Context, title string; detail string; open *bool; o ErrorOverlayOptions; content func())`

ErrorOverlay slides a compile error panel down over dimmed content.

### `FileHeader(c *ui.Context, filePath string; lang string; o FileHeaderOptions)`

FileHeader is a path, language and actions bar.

### `Gutter(c *ui.Context, lang string; code string; breakpoints *[]int; o GutterOptions)`

Gutter shows code whose line numbers toggle breakpoints.

### `HashTool(c *ui.Context, label string; text *string; o HashToolOptions)`

HashTool shows the SHA-256 of text in blocks; digests cross-fade.

### `JSONFormat(c *ui.Context, label string; text *string; o JSONFormatOptions)`

JSONFormat formats or minifies JSON; cue Success, Error.

### `KeyTable(c *ui.Context, label string; groups []KeyGroup)`

KeyTable lists keyboard shortcuts as key caps by group.

### `Language(c *ui.Context, label string; shares []LangShare)`

Language is a bar of language shares whose segments grow.

### `LineHighlight(c *ui.Context, lang string; code string; marked []int)`

LineHighlight shows numbered code with marked lines that pulse once.

### `Minimap(c *ui.Context, label string; lang string; code string; visible int; at *int; o MinimapOptions)`

Minimap draws a file's tokens small under a viewport box.

### `Outline(c *ui.Context, label string; symbols []Symbol; selected *int; o OutlineOptions)`

Outline lists a file's symbols in sections by kind.

### `PackageCard(c *ui.Context, p Package; o PackageCardOptions)`

PackageCard shows a package, stats and install copy; cue Pop.

### `Playground(c *ui.Context, label string; st *editor.State; output *string; onRun func(code string); o PlaygroundOptions)`

Playground is an editor, Run and output; cue Tap.

### `Problems(c *ui.Context, label string; problems []Problem; selected *int; o ProblemsOptions)`

Problems lists errors and warnings by file under their tallies.

### `PullRequest(c *ui.Context, pr PR; o PullRequestOptions)`

PullRequest is a title, status, branches, checks and reviewers card.

### `REPL(c *ui.Context, label string; history *[]REPLLine; draft *string; o REPLOptions)`

REPL evaluates arithmetic in a terminal with history; cue Send.

### `RegexTester(c *ui.Context, label string; pattern *string; text *string; o RegexTesterOptions)`

RegexTester marks and lists a pattern's matches in a text.

### `Snippet(c *ui.Context, title string; lang string; code string; o SnippetOptions)`

Snippet is short code with a title and copy.

### `StackTrace(c *ui.Context, message string; list []StackFrame; open *bool; o StackTraceOptions)`

StackTrace shows an error over frames; open shows library frames.

### `SymbolSearch(c *ui.Context, label string; symbols []Symbol; query *string; chosen *int; o SymbolSearchOptions)`

SymbolSearch filters symbols as typed, marking the match; cue Select.

### `Terminal(c *ui.Context, label string; lines []string; o TerminalOptions)`

Terminal shows output under a title bar and blinking prompt.

### `UnixTime(c *ui.Context, label string; epoch *int64; o UnixTimeOptions)`

UnixTime converts between an epoch and a date; cue Tick.

### `Variables(c *ui.Context, label string; vars []Variable)`

Variables is a titled tree of names, values and types.

### `Watches(c *ui.Context, label string; watches *[]Watch; o WatchesOptions)`

Watches shows expressions and values; add and remove.

## 类型

### `type AnsiTextOptions { Height float32 (Height caps the view; zero shows all lines.); Font string (Font family; monospace by default.); Size float32 (Size is the line font size.); Palette *ansi.Palette (Palette recolors the 256 indexes.); Background, Foreground ui.Color (Background and Foreground are the canvas and ink.) }`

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

