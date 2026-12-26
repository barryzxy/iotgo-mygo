# notebook

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 函数

### `New(o Options) *Book`

New 建一本笔记。Options 里那几个函数被复制进 Book，之后宿主改自己那份不影响已建的

## 类型

### `type Book { o Options; noteStore *notes.Store; noteLib notes.Library; noteDrafts map[string]*noteDraft; noteReady bool; noteWarn string; noteSavedAt time.Time; noteWin *Window; noteParts []string; noteLinks notes.LinkIndex; noteBroken []notes.BrokenLink; noteGen uint64; noteRestores map[string]notes.DraftRecord; rev *ui.Signal[int] (rev 是从 Options 抄下来的一格重绘计数。窗口那一整块内容包在 ui.DynamicOn(rev.Get,…)); treeRev *ui.Signal[int] (treeRev 只推左边那一棵。换篇若连树一起 DynamicOn 重装，List 会回到顶上——人刚滑到); menus map[string]*overlay.MenuState (menus 与 scrolls 是按 key 存的两本账。库件要的是指针，而本包的键都是窗口里写死的); scrolls map[string]*ui.ScrollState }`

### `type KV { interface{} }`

### `type Level { uint8 }`

### `type Options { App string (App 是本应用的名字，写进笔记的来源标签（notes 包那一路 {@App:名@}）。); Dir func() string (Dir 是共享库那个目录。每次现问而不是 New 时读一次：宿主可能还没解析出数据); Text func( string) string (Text/Textf 是文案。本包不自带词条表：宿主的 i18n 认得自己那些键，而新增一个); Textf func( string,  ...any) string; Count func( int) string (Count/Ago 是「怎么把一个数、一段时间说成人话」。中文里五位数折成「1.2 万」、); Ago func(t now time.Time) string; Log func(level Level, msg string, kv ...any); KV KV; Refs RefHooks; Host func() notes.HostRef (Host 是「现在说的是哪一台机器」：从台账某一行打开笔记本就给那一台，从菜单、托盘); SeedBody string (SeedBody 是第一次绑定库时要种进去的那一篇「更新说明」的正文。各支应用要种的); EditorLineHeight float32 (EditorLineHeight 是正文那一格的行高倍数。留 0 就用内核默认的 1.5：正文); LoadView func() (View, bool); SaveView func( View) error; Redraw func(); Bump func(); Theme func() *ui.Theme; Rev *ui.Signal[int]; Place func(win *mygo.Window); Dock func(); HasMainWindow func() bool; WindowBG func() string }`

### `type RefHooks { Resolve func(inline parser.Inline) (string, bool) (Resolve 接 markdown 的 Resolve：一个 @提及或 #引用，问它算不算一个可跳的去处。); CodeLink func(code string) (string, bool) (CodeLink 接 markdown 的 CodeLink：`4x40001` 带着区号前缀才算地址，裸一串数字); Open func(dest string) (bool, string) (Open 是那一次点击：handled 表示这一串归这里管，本包不再往下试别的 scheme。); Preview func(dest string) func(tip ui.Element) (Preview 是鼠标停在那种链接上时的小卡。返回 nil 表示这一串不归它管。) }`

### `type View { Percent float32; Expanded []string; Parts []string (Parts 是「已经见过的哪几档分区」。分区那一档的开合与目录同一讲究，认的就是); Query string; Scope string (Scope 是「全部笔记」还是「只看这台机器」（ScopeHost）。它跟着 settings 走而不是); Folder string (Source（「只看哪个 app 写的」）随左栏那个下拉一起撤了：分区那一层把「谁写的」); Selected string; Mode int; NoOutline bool (NoOutline 是「不要右边那一列大纲」。存反了一格是故意的：大纲默认开，而老数据); NoTree bool (NoTree 是「不要左边那一列目录」，与上面那一条同一个讲究：默认看得见。折掉它是为了); Focus bool (Focus 是专注模式：只把光标所在那一块照常画，其余压暗。默认关——它改变的是); FontDelta int (FontDelta 是正文比默认字号大几档（-2..4，一档 1 DIP）：存增量而不是存绝对值，); Width int (Width 是行宽（多少个字符），0 是不限：长行在一扇宽窗口里读不住行，而把它限死); PDFPaper string (PDF 导出页式：纸张、横竖、页边距（毫米）、字号（磅）。空/零走 notes.DefaultPDFFormat。); PDFLandscape bool; PDFMarginMM float64; PDFFontSize float64 }`

### `type Window { a *Book; win *mygo.Window; view View; treeOpen *ui.Set[string] (treeOpen 是此刻张着的那几层。库的 Tree 要的就是这一格集合（1.0 的 ui.Set[string]，); treeChosen string (treeChosen 是树上此刻停着的那一行，目录与笔记都算。view.Selected 回答的是「在); treeRows map[string]notes.Row (treeRows 与 treeKeys 是这一帧那两本对账的簿子：键查回行、库 ID 查回键。摊一次); treeKeys map[string]string; md markdown.Options; mdAnchor *ui.Signal[string] (mdAnchor 是预览要滚到的那一锚。markdown.Options.Anchor 从 1.0 起只收取值函数，); mdScroll *ui.ScrollState (双栏那一态的同步滚动：预览那一半的位置由容器读写（ui.ScrollState 那一套），编辑那一半); toolsScroll *ui.ScrollState (toolsScroll 是正文上面那一排自己的位置：格式与命令合成一串之后，窄窗口里那一串比); dropHots map[string]*ui.Signal[bool] (dropHots 是「图片正悬在哪一列」那几格开关（键是那一列的 key）：旧版直接问元素自己); mdFor string; mdEdY float64; mdPvY float64; edit string; editParent string (editParent 只在「新建那一格」里有意义：右键某一层说「在这一层下面新建」时落点就是它，); name string; askNote string (askNote 与 askFolder 是等答句的那两行：一篇、一层。以前删一篇的答句是标题底下那一行); askFolder string; noteEdit string (noteEdit 与 noteName 是改标题那一格：不借用 edit / name，因为树上右键来的篇常常不是); noteName string; editOpen bool (editOpen / askOpen / noteEditOpen / askNoteOpen 是那四扇弹窗开没开。目标与文字仍寄在); askOpen bool; noteEditOpen bool; askNoteOpen bool; openFolderAsk bool (openFolderAsk 是「打开本地文件夹」后问要不要复制到库根的那一扇。); openFolderPath string; openFolderName string; pdfAsk bool (PDF 导出页式对话框。); pdfPaper string; pdfLandscape bool; pdfMarginMM float64; pdfFontSize float64; mindMapOpen bool (mindMapOpen 是思维导图浮层。); quickWin *mygo.Window (quickNote 随手记面板窗口。); quickText string; quickToast string; copyLink string (copyLink 是在菜单里点了「复制为双链」的那一篇。菜单那一格的签名只有 *ui.Menu，拿不到); toast string; missing string (missing 是刚被按下、但库里没有对应笔记的那条双链的标题：点击只能说到「没有」为止，); sizing bool (sizing 是「字号与行宽」那一挡开没开。它是这一次手势而不是怎么看，所以不进 settings：); outlineCollapsed map[string]bool (outlineCollapsed 是大纲树上被收起来的那些节（键是 notes.OutlineBranch.Path），); outlineFor string; outlineChosen string (outlineChosen 记人最后点中的是哪一条（同样是 Path）。编辑那一态的高亮跟着光标走，); blockLine int (块手柄那一排菜单是这一次手势，不进 settings：blockLine 是刚被点的那一行（-1 为没有，); blockOpen *ui.Signal[bool]; slashAsk bool (slashAsk 是「这一帧之前刚打了一个斜杠」那一句话：OnInput 拿到事件时字还没进 buffer，); jumpLine int (jumpLine 是从搜索那一排点了「第 N 行」之后要跳过去的那一行（-1 是没有）：编辑器要); linksSeen uint64 (linksSeen 是上一回挂双链替身时的版本号。每帧重挂一次会拿全文做一次扫描，一篇写了); linksGen uint64 (linksGen 是上一回挂替身时那一本索引的第几版（app.noteGen）。只比版本号会漏掉); blocks []notes.Block (blocks 是这一帧切出来的那些块（refreshText 里算一次，块手柄与专注模式都读它）。它) }`

## 常量

### `KeyGlobalNote `

### `KeyLegacyLibrary `

### `KeySeededRelease `

### `LogDebug Level`

### `LogInfo `

### `LogWarn `

### `ScopeAll `

范围的两种：全部，还是只看这台机器（靠 host 标签筛，判词在 notes.HostKeep，

### `ScopeHost `

