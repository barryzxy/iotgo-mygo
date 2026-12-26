# notes

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 函数

### `AddColumnAfter(body string; offset int) BlockEdit, bool`

AddColumnAfter 在光标那一列右边添一列空列，光标落在表头那一格：新列先有名字再有数，

### `AddRowAfter(body string; offset int) BlockEdit, bool`

AddRowAfter 在光标那一行下面添一行空格子，光标落在新行的第一格——接着 Tab 就能一路填

### `AppSources(l Library) []string`

AppSources 列出库里出现过的来源，按名字排序（筛选条上那一串不能每次重画换一个顺序）。

### `AppTagOf(tags []string) string`

AppTagOf 取一篇的来源。没有来源是常态（人从文件管理器里丢进来的那一篇没有 app

### `AssetsDirRel(l Layout; title string; id string) string`

AssetsDirRel 是一篇附件夹在库根下的相对路径。与 .md 同名平级（foo.md → foo_assets/），

### `Backlinks(l Library; id string) []Backlink`

Backlinks 扫全库，列出引用了 id 那一篇的那些篇。

### `BlockAt(blocks []Block; line int) Block, bool`

BlockAt 找包含第 line 行的那一块。找不到（空行上）返回 false：手柄该不出，而不是

### `BlockSpan(body string; b Block) int`

BlockSpan 返回那一块的字节区间，end 不含行尾换行。给 editor 的 Select：块菜单里

### `Blocks(body string) []Block`

Blocks 把正文切成顶层块：空行断开，标题行也断开且只占自己那一行。围栏没闭合时那一路跑到

### `BrokenLinks(l Library; idx LinkIndex) []BrokenLink`

BrokenLinks 列出全库所有解析不到目标的引用（含歧义的那些：多个同名同样算「不知道

### `BuildLinks(l Library) LinkIndex`

BuildLinks 从库里现算索引。每次 Load 与每次写正文之后重建一遍——几千篇也就几毫秒，

### `CanConvert(kind BlockKind) bool`

CanConvert 说这一种能不能被「变成」。表格与分隔线只能新插入，不能从一段文字变出来：

### `CellAfter(body string; offset int; dir int) TableCell, bool`

CellAfter 是 Tab 的那一跳：dir 为 +1 去下一格，-1 回上一格。光标在格子里、在竖线上还是在

### `Cells(body string; first int; last int) []TableCell`

Cells 把那张表切成格子，供 Tab 在格间跳。对齐那一行不算格子；表里夹着的一行不像表格的

### `CollapseOutline(list []OutlineBranch; collapsed map[string]bool) []OutlineBranch`

CollapseOutline 去掉被折叠的那些节的子孙。折叠的那一节自己留下——三角画在它那一行，

### `ConvertBlock(body string; b Block; kind BlockKind; level int; caret int) string, int`

ConvertBlock 把第 b 那一块变成 kind（标题时 level 是几级），返回新正文与挪好的光标。

### `CopyFolderInto(l Library; root string; app string; sourceDir string; docs []FolderDoc; truncated bool; now time.Time) Library, ImportFolderResult, error`

CopyFolderInto copies docs into the shared library under a new top-level folder

### `CopyNoteAssetsBeside(libRoot string; noteExternal string; sourceMD string) error`

CopyNoteAssetsBeside 在笔记落盘之后，把源笔记的图片复制到它的库外路径旁边。

### `Decode(raw []byte) Library, error`

Decode 读一条 JSON。坏数据在这里就报出去，绝不当「空库」吞掉：一个人有 200 篇

### `DecodeMissingTitle(text string) string, bool`

DecodeMissingTitle 解回来；解不动（链接不是我们写的那一版）返回 false。

### `DefaultPDFFormat() PDFFormat`

DefaultPDFFormat returns A4 portrait with 18 mm margins and 11 pt type.

### `DeleteBlock(blocks []Block; body string; b Block) BlockEdit, bool`

DeleteBlock 去掉这一块，连带它那一个空行分隔：只删文字会把两个空行留在那里，删几次

### `DeleteNotes(l Library; ids []string) Library`

DeleteNotes 摘掉点名的那几篇，不动文件夹。换层与重排一律走 tree.go 的 MoveNote：

### `DescendantFolders(l Library; id string) []string`

DescendantFolders 是一个文件夹的全部子孙 ID（不含自身），带防环。

### `DiskPartitions(root string) []string`

DiskPartitions 数 notes/ 下面此刻真存在的第一层目录，给摊树当分区名单的补充

### `DropColumn(body string; offset int) BlockEdit, bool`

DropColumn 删掉光标那一列，只剩两列时不删：删完剩一列不叫表，叫一列列表。

### `DropDraft(root string; id string) error`

DropDraft 删掉一篇的草稿。存成功之后与用户明确说「不要这一版」的时候各调一次；

### `DropRow(body string; offset int) BlockEdit, bool`

DropRow 删掉光标那一行。表头那一行删不得：没了它，|---| 那行就悬在半空，GitHub 与

### `DuplicateBlock(blocks []Block; body string; b Block) BlockEdit, bool`

DuplicateBlock 在这一块下面再放一块同样的，光标落在新的那一块上。

### `EditorScrollMax(contentHeight float64; viewportHeight float64) float64`

EditorScrollMax 是编辑那半总共能滚多少：全文高度减去这一格看得见的高度。两个数

### `EncodeAppTag(name string) string`

EncodeAppTag 把「这篇是哪个 app 写的」编成标签。共享库对各 app 平铺可见，而

### `EncodeGroupTag(path string) string`

EncodeGroupTag 把一条斜杠路径编成主机组标签。复用 host 那一套字段编码，因为两边

### `EncodeHostTag(h HostRef) string`

EncodeHostTag 把一台机器编成标签。段数与顺序都定死（ID、Address、User、Label），

### `EncodeMissingTitle(title string) string`

EncodeMissingTitle 把断链的标题编进链接目标。

### `EnsureDirs(root string) error`

EnsureDirs 把库根的骨架立起来（notes/ 要有，.trash/ 到了扔的时候再建）。

### `ExportFilename(title string) string`

ExportFilename 是一篇该写出去的文件名（带 .md）。保存对话框里那一句默认名字走它，

### `ExternalRel(l Layout; title string; id string) string`

ExternalRel 是一篇在库根下的相对路径（斜杠分隔，索引里存的就是这个形状）。

### `Flatten(l Library; opts TreeOptions) []Row`

Flatten 把库摊成屏幕上那一列行。

### `FolderPath(l Library; id string) string, bool`

FolderPath 是一个文件夹的斜杠路径（"服务器/机房"）。ok 为 false 表示它不存在，

### `FolderWithin(l Library; id string; ancestor string) bool`

FolderWithin 判断 id 是不是 ancestor 的子孙（含自身）。空 ancestor 是根，任何

### `GroupChain(path string) []string`

GroupChain 把一条主机所在路径摊成它自己与每一级祖先："机房/A/3 柜" 出

### `GroupWithin(path string; prefix string) bool`

GroupWithin 判断 path 落在 prefix 之下（含自身）。主机组是斜杠路径，所以「在

### `HTMLPage(title string; bodyHTML string) string`

HTMLPage wraps a note body as a standalone HTML document (light/dark aware).

### `HasAppTag(tags []string) bool`

HasAppTag 报告一组标签里是不是已经有一个来源。新建那一路要据此不覆盖已经写上的

### `HasHostLinked(l Library) bool`

HasHostLinked 报告库里有没有任何一篇挂着某台机器。它是「只看这台机器」那一挡该不该

### `HasImageExt(name string) bool`

HasImageExt 说一个文件名字面上像不像那几种图。到底收不收仍以内容为准（SniffImage 读

### `Hash(text string) string`

Hash 是外部能用的那一层文本指纹（磁盘比对与 baseline 都拿它）。

### `HitLines(query string; body string) []int`

HitLines 列出正文里命中查询的那些行，**0 起**。

### `HostKeep(h HostRef) func( Note) bool`

HostKeep 是一篇说的是不是这台机器：它挂的 host 标签里任一条与同一台就算。

### `HostsInGroup(hosts []HostRef; groupPaths func( HostRef) string; prefix string) []HostRef`

HostsInGroup 从机器名单里挑出落在某个分组（含子孙分组）之下的那几台。给「只看

### `ImageExts() []string`

ImageExts 给那份清单的一份拷贝——导出的得是值，否则谁都能往里加一项或抹掉一项。

### `ImageRef(l Layout; title string; id string; data []byte; ext string) string`

ImageRef 算一张图该落的相对引用与库内路径：正文里写的就是 ref（相对 .md：

### `InsertWikiRef(body string; at int; title string) string`

InsertWikiRef 在 at 处插入一条 [[title]] 引用。给斜杠菜单与反向链接面板用：它们要

### `IsStructuralTag(tag string) bool`

IsStructuralTag 认一条是不是我们编出来的挂接串。只认前缀不算：`{@` 开头的普通

### `LayoutOf(lib Library; currentApp string; n Note) Layout`

LayoutOf 算一篇现在站在（以及下一步该站在）哪一段布局上。凡是派生路径的入口都从

### `LibraryFiles(root string; l Library) []ExportFile`

LibraryFiles 把整本摊成一组带层级路径的文件，顺序与树里看见的一样：同层文件夹在前、

### `LibraryZip(root string; l Library) []byte, error`

LibraryZip 把整本压成 notes.zip 的那一份字节。层级与去重都在 LibraryFiles 里算，

### `LoadDrafts(root string) map[string]DraftRecord, []string`

LoadDrafts 读出库根下那些没存下来的编辑（键是笔记 ID），并报告读坏了或超上限而丢掉

### `MarkdownHTML(md string) string`

MarkdownHTML turns CommonMark-ish Markdown into an HTML fragment (no page shell).

### `Matches(query string; title string; body string; tags []string) bool`

Matches 判断一篇在不在查询结果里。形状照 motty 的 noteMatchesSearch，不是「标题

### `Merge(base Library; ours Library; theirs Library) Library`

Merge 把 ours 相对 base 的改动并到 theirs 上。

### `MigrateGlobalNote(l Library; title string; raw string; now time.Time) Library, bool`

MigrateGlobalNote 把 global_note 那一条原文变成第一篇笔记。跑过的凭据是

### `MigrateProfileNotes(l Library; in []LegacyProfileNote; now time.Time) Library, int`

MigrateProfileNotes 把每主机那一篇旧笔记变成一篇挂了 host 的笔记。空正文的不迁：

### `MountFolderInto(l Library; app string; sourceDir string; docs []FolderDoc; truncated bool; now time.Time) Library, ImportFolderResult, error`

MountFolderInto indexes docs as Origin-backed notes (no copy of .md bytes into

### `MoveBlock(blocks []Block; body string; b Block; up bool) BlockEdit, bool`

MoveBlock 把第 b 那一块与紧挨着它的上（下）一块调换位置，没有那一块时返回 false。

### `MoveFolder(l Library; id string; parent string; beforeID string; filtered bool) Library, bool`

MoveFolder 是同一个插入排序给文件夹那一层走一遍。规则与 MoveNote 一致，只多一条：

### `MoveNote(l Library; id string; folder string; beforeID string; filtered bool) Library, bool`

MoveNote 把一篇挪进 folder 那一层（SameFolder 是留在原层），落在 beforeID 那一条

### `NewFolder(l Library; parent string; name string; now time.Time) Library, Folder`

NewFolder 往库里加一个文件夹。名字为空照样加：重命名是紧跟着的一步，而在新建

### `NewID() string`

NewID 是 16 字节十六进制，与 sshdev.newID 同形。为什么不在那边开一个口子过来用：

### `NewNote(l Library; folder string; now time.Time) Library, Note`

NewNote 往库里加一篇空白笔记，返回新库与那一篇。发号顺序照 motty：先给 ID，再给

### `NewStore(root string; app string) *Store`

NewStore 给一个指向某个共享库目录的空壳。root 为空保持「没有库」那一条静默语义

### `NormalizeTags(tags []string) []string`

NormalizeTags 把一组标签写成规范形：每条先 TrimSpace；普通标签空的与重的丢掉；

### `NoteContent(root string; n Note) string`

NoteContent 是「只导这一篇」要写出去的那一份字节：正文优先从盘上的 External 读，

### `NoteDOCX(title string; md string) []byte, error`

NoteDOCX builds an OOXML .docx for a note. Keeps headings, paragraphs, lists,

### `NoteFileName(title string; id string) string`

NoteFileName 是一篇该占的文件名：洗过的标题 + ID 的短后缀 + .md。后缀让「两个同名

### `NoteHTML(title string; md string) string`

NoteHTML renders a note to a whole HTML page; md is usually NoteContent.

### `NoteMarkdown(title string; body string) string`

NoteMarkdown 是一篇该写出去的字节。标题是单独一格（标题框里那一句），正文里通常没有

### `NotePDF(title string; md string) []byte, error`

NotePDF builds a PDF with DefaultPDFFormat.

### `NotePDFWith(title string; md string; format PDFFormat) []byte, error`

NotePDFWith builds a multi-page PDF using the given page format.

### `Outline(body string) []OutlineItem`

Outline 列出正文里的标题。跳过围栏之内的 #——代码块里那行 `# comment` 是脚本注释，

### `OutlineTree(items []OutlineItem) []OutlineBranch`

OutlineTree 把摊平的大纲折成树。返回的行序仍是文档顺序（跳行要按 Line 二分），只是

### `PDFPaperLabel(paper string) string`

PDFPaperLabel is a stable English key for UI / i18n.

### `PDFPapers() []string`

PDFPapers lists selectable paper keys.

### `ParseAppTag(tag string) string, bool`

ParseAppTag 读回一个来源 app 的名字。空名字认不出：那不是来源，是一段垃圾。

### `ParseGroupTag(tag string) string, bool`

ParseGroupTag 读回一条主机组路径。空路径认不出：根不是一个可以挂接的分组。

### `ParseHostTag(tag string) HostRef, bool`

ParseHostTag 读回一台机器。ID 为空的串认不出：那已经不是一台机器，是一段垃圾。

### `ParseStamp(text string) time.Time, error`

ParseStamp 把 stamp 写回的串读回来；读不回就返回零值，让调用方按「没有时间」处理，

### `ParseWikiRefs(body string) []WikiRef`

ParseWikiRefs 扫出正文里的双链。它跳过三处不该算引用的地方：围栏代码块（``` 或 ~~~

### `PartitionKey(app string) string`

PartitionKey 是分区那一行在树上的身份。@ 开头：库里的 ID 是十六进制串（NewID），

### `PayloadSize(n Note) int, error`

PayloadSize 是一篇正文的字节数。单独列出来，因为「超没超」这条红线得按落盘前的

### `PruneTrash(root string; now time.Time) int, error`

PruneTrash 清掉回收站里过了保留期的那几项（连同附件夹），返回删掉的条数。只在启动

### `ReconcileTags(tags []string; hosts []HostRef; groups []string) []string, int`

ReconcileTags 按现在的机器与分组名单刷新一次标签：认得出的 host 串把三个缓存字段

### `RemoveFolder(l Library; id string; cascade bool; now time.Time) Library`

RemoveFolder 删掉一个文件夹，两档照 motty：

### `RenameFolder(l Library; id string; name string) Library`

RenameFolder 改一个文件夹的名字。空名字当作删除来看由调用方决定，这里只保证

### `RenameNote(l Library; id string; title string; now time.Time) Library`

RenameNote 改标题。空标题允许：那一格让人自己填，屏幕上的占位由 Flatten 负责

### `RenderLinks(body string; idx LinkIndex) string`

RenderLinks 把正文里的双链换成 markdown 链接，只用于喂给 markdown.View。

### `RevisionOf(n Note) string`

RevisionOf 取一篇的版本号。为什么允许为空：旧记录没有这个字段，正文哈希是同一版

### `RewriteLinksForRename(l Library; changedID string; oldTitle string; newTitle string; now time.Time) Library, int`

RewriteLinksForRename 把全库指向 oldTitle 的引用改成 newTitle，返回改了多少篇。

### `RowKey(part string; id string) string`

RowKey 是一行的树身份，摊树与「谁在树上被点开」的两头都用它（展开名单里存的也就是

### `SaveDraft(root string; id string; d DraftRecord) error`

SaveDraft 写一份草稿。同目录临时文件 + rename，与索引同一条原子写法：读到半截的

### `SaveImage(root string; lib Library; currentApp string; title string; id string; data []byte) string, error`

SaveImage 落一张图到这篇旁边的 文件名_assets/，并返回该插进正文的那一句引用。

### `ScanFolderDocs(root string) []FolderDoc, bool, error`

ScanFolderDocs walks root for .md / .markdown files (skips dot dirs and node_modules).

### `ScrollMoved(edBefore float64; edNow float64; pvBefore float64; pvNow float64) ScrollSide`

ScrollMoved 比两半这一帧相对上一帧各动了多少，动过的那一半就是这一帧的驱动者；

### `SetAppSource(l Library; id string; app string; now time.Time) Library`

SetAppSource 给一篇写上来源标签。已经有来源的一句都不改：编辑别人的笔记不把自己

### `SetBody(l Library; id string; body string; now time.Time) Library`

SetBody 换正文，并按 motty 的规矩重发版本号：正文一变就是一个新的 Revision。

### `SetPartition(l Library; id string; part string; now time.Time) Library, bool`

SetPartition 把一篇改放到 notes/ 下面的另一档分区（左栏拖到分区那一行上）。改的是

### `SetPinned(l Library; id string; pinned bool) Library`

SetPinned 钉住或取下。钉住不动 Order：那个序号是同层里的位置，为了一个筛选标志

### `SetTags(l Library; id string; tags []string; now time.Time) Library`

SetTags 换标签，并把结构串与普通标签按前缀分流后去重（NormalizeTags）。为什么

### `SetTitle(l Library; id string; title string; now time.Time) Library`

SetTitle 换标题。

### `Slug(text string) string`

Slug 是标题的锚点串，逐字符抄自 mygo/ui/markdown.Slug。为什么抄而不 import：markdown

### `SniffImage(data []byte) string, error`

SniffImage 按魔数认一张图的格式并给出该用的扩展名。返回 ErrBadImage 的是不收的

### `SnippetBody(text string; meta SnippetMeta; want SnippetWant) string`

SnippetBody 是把一段屏幕文字写成正文：先元信息那几行，再一个围栏把选中的那段包住。

### `SnippetTitle(text string) string`

SnippetTitle 是这篇该叫什么：选中那一段里第一句有字的行，去掉首尾空白，太长就截断

### `SyncScroll(from float64; fromMax float64; toMax float64) float64`

SyncScroll 把一边滚到的位置换成另一边该滚到的位置：from 是那一半已经滚出去的量，

### `TableAt(body string; line int) int, bool`

TableAt 找包含第 line 行的那张表，返回它的首末行号（含两端）。不认第二次表：一次按键

### `TableColumns(body string; offset int) int`

TableColumns 是那张表有几列，给界面决定「删这一列」那颗要不要出现。

### `Terms(query string) []string`

Terms 把查询串拆成要比的那几个词：motty 用 `|` 当「或者」，因为它那一栏只有一个

### `TouchUpdated(l Library; id string; now time.Time) Library`

TouchUpdated 只在别处已经写完正文、补一句「这篇动过」的时刻用：把 Updated 推到

### `ValidPlainTag(tag string) error`

ValidPlainTag 检查一条普通标签：非空、不含逗号（逗号是那一栏的分隔符）、不以

### `Validate(l Library) error`

Validate 检查一个库能不能落盘：每一篇都在额度之内、笔记指的文件夹存在、文件夹的

### `WithDrafts(l Library; drafts func(id string) (string, bool)) Library`

WithDrafts 把编辑器里那几份现值顶到库的快照上，返回一份只为导出用的库。

## 类型

### `type Backlink { FromID string; FromTitle string; Snippet string; Line int }`

### `type Block { Kind BlockKind; First, Last int; HeadingLevel int }`

### `type BlockEdit { Start, End int; Text string; Caret int }`

### `type BlockKind { uint8 }`

### `type BrokenLink { FromID string; FromTitle string; Title string; Line int }`

### `type DraftRecord { Text string; UpdatedAt time.Time; Window string }`

### `type Events { Adopted int; Imported int; Conflicts int; Pruned int; Drafts int; ReadOnly []string; Missing []string; Skipped []string; Stuck []string }`

### `type ExportFile { Path string; Body string }`

### `type Folder { ID string; Name string; Parent string; Order int }`

### `type FolderDoc { AbsPath string; RelPath string; Title string; Body string; Raw string (Raw 是盘上那一版原文，与 Title/Body 同一批字节读出来。挂载靠它算 Baseline：) }`

### `type HostRef { ID string; Address string; User string; Label string }`

### `type ImportFolderResult { FolderID string; NoteIDs []string; Truncated bool; Count int }`

### `type Layout { App string (App 是本 app 的分区段（iotgo-modbus、tmai-iotgo）；空着就不落分区。); Folder string (Folder 是左栏那几层的名字链（"服务器/机房"）；空着是根。) }`

### `type LegacyProfileNote { Host HostRef; Body string }`

### `type Library { Version int; Folders []Folder; Notes []Note }`

### `type LinkIndex { map[string][]string }`

### `type Migration { GlobalTitle string; GlobalBody string; Profiles []LegacyProfileNote; App string (App 是本 app 的名字：迁出来的那几篇要打上来源标签，否则共享库里看不出这句话) }`

### `type Note { ID string; Revision string; Title string; Body string; Folder string; Tags []string; Pinned bool; Order int; Created string; Updated string; External string; Origin string; Baseline string }`

### `type OutlineBranch { Item OutlineItem; Depth int; Path string; Branch bool }`

### `type OutlineItem { Level int; Text string; Line int; Slug string }`

### `type PDFFormat { Paper string; Landscape bool; MarginMM float64; FontSize float64 }`

### `type Row { ID string; Label string; Folder bool; Pinned bool; Depth int; Key string (Key 是这一行在树上的身份。不开分区那一档时它就是 ID；开了以后同一层目录会在); Partition string (Partition 是这一行站在 notes/ 下面那一段分区名，取的就是磁盘上那一段（LayoutOf：); Kids bool (Kids 说这一行下面此刻真有没有东西（同一个分区里）。没展开的文件夹这一帧不带子); Source string (Source 是这一篇来路的那个 app 名（{@App:...} 标签解出来的），空是认不出。); Updated string (Updated 是那一篇最后一次落盘的时间戳原样（UTC RFC3339Nano），空是没写过时间。) }`

### `type ScrollSide { uint8 }`

### `type SnippetLabels { Time string; Place string; Profile string; Note string }`

### `type SnippetMeta { Labels SnippetLabels; Time string; Place string; Profile string; Note string }`

### `type SnippetWant { Time bool; Place bool; Profile bool }`

### `type Store { mu sync.Mutex; root string; app string; lib Library; raw []byte; loaded bool; events Events; drafts map[string]DraftRecord }`

### `type TableCell { Row, Col int; Start, End int }`

### `type TreeOptions { Expanded map[string]bool; Query string; App string (App 是本 app 的名。给了它才在最上面开一档分区（notes/ 下面那几层真目录，见); Parts []string (Parts 是盘上 notes/ 下面已有第一层目录的名单（DiskPartitions 扫出来的，调用方); Keep func( Note) bool (Keep 是范围筛选（「只看这台机器」），nil 是全都要。它不看 Query，两者各管一头。); Draft func(id string) (string, []string, bool) (Draft 返回一篇在编辑器里的那一份；没有草稿时 ok 为 false。) }`

### `type WikiRef { Title string; Label string; Line int; Start int; End int }`

## 常量

### `AssetsSuffix `

AssetsSuffix 是一篇附件夹跟在文件基名后面的那一段：foo.md → foo_assets/。

### `BlockCode `

### `BlockDivider `

### `BlockHeading `

### `BlockList `

### `BlockOrdered `

### `BlockParagraph BlockKind`

### `BlockQuote `

### `BlockTable `

### `BlockTask `

### `DraftsDirName `

DraftsDirName 收「上次没存下来的那一版正文」。它在库根不在 notes/，而且点开头的

### `IndexName `

IndexName 是库根的索引文件名：只存形状（版本、文件夹、笔记挂接），不存正文。

### `LegacyAssetsSuffix `

LegacyAssetsSuffix 是更早一版 liubai 同款（foo.assets/）；仍认、仍跟着改名/回收。

### `MaxBacklinks `

### `MaxExportBase `

### `MaxFolderImport `

### `MaxImageBytes `

### `MaxNotePayload `

MaxNotePayload 是单篇正文的上限。额度从「KV 单条记录包装后的字节」改成「单个

### `MaxSnippetTitle `

### `MissingLinkScheme `

MissingLinkScheme 指向一个找不到目标的名字，后面是 base64（RawURL）编码的标题。

### `NoteLinkScheme `

NoteLinkScheme 指向库里那一篇（后面是 ID，十六进制，不需要转义）。

### `NotesDirName `

NotesDirName 是正文目录的段名，也是 External 的第一段（checkExternalPath 认它）。

### `PDFPaperA4 `

### `PDFPaperA5 `

### `PDFPaperLetter `

### `SameFolder `

### `ScrollSideEditor `

### `ScrollSideNone ScrollSide`

### `ScrollSidePreview `

### `SharedAssetsDirName `

SharedAssetsDirName 是短暂用过的同层共享夹名（assets/）；扫描跳过，搬家时按引用拷。

### `TrashDirName `

TrashDirName 收应用内删除的 .md 与其附件夹：文件是用户的，删除只断引用，

### `TrashRetention `

TrashRetention 是 .trash/ 里那份副本留多久（与 liubai 同为 30 天）。留短了是删

### `UntitledLabel `

### `Version `

Version 是库的结构版本，也是两条一次性迁移的闸门：只有读回 0（没有记录，或旧版

