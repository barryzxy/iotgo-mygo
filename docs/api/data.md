# data

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `AccordionList(label string; titles []string; open *int; detail func(i int); o AccordionListOptions) ui.Element`

AccordionList 一次只展开一行的明细。

### `AuditTrail(label string; audits []Audit) ui.Element`

AuditTrail 按人列出变更；行错峰入场。

### `BulkBar(count *int; actions []Action; chosen *int; o BulkBarOptions) ui.Element`

BulkBar 在 count>0 时滑出操作；count 归宿主，

### `CSVPreview(label string; text *string; header *bool; o CSVPreviewOptions) ui.Element`

CSVPreview 表格化 CSV；开关定表头。text 归宿主，变更时再读；

### `CardList(label string; cards []Card; chosen *int) ui.Element`

CardList 堆叠卡片，悬停时抬起。

### `CheckTree(label string; nodes []Node; checked *ui.Set[string]) ui.Element`

CheckTree 级联勾选；checked 存叶子路径。

### `ColumnMapper(label string; sources []string; fields []string; mapping *[]string; o ColumnMapperOptions) ui.Element`

ColumnMapper 把源列映射到字段；"" 跳过该列。

### `ColumnPicker(label string; order *[]string; hidden *ui.Set[string]) ui.Element`

ColumnPicker shows, hides and reorders columns.

### `CompareTable(label string; plans []string; features []Feature; o CompareTableOptions) ui.Element`

CompareTable 跨方案对比特性；勾选勾画入场。

### `DataCards(label string; entries []Entry; chosen *int) ui.Element`

DataCards lays records out as cards in a grid.

### `DensitySwitch(label string; d *Density; o DensitySwitchOptions) ui.Element`

DensitySwitch picks compact, default or roomy rows.

### `DiffList(label string; items []DiffItem; o DiffListOptions) ui.Element`

DiffList marks added, removed and changed items.

### `DiffTable(label string; cols []Column; rows []DiffRow; o DiffTableOptions) ui.Element`

DiffTable tints rows by change, striking old values.

### `DirTree(label string; dirs []Dir; open *ui.Set[string]; chosen *string; o DirTreeOptions) ui.Element`

DirTree is a folder tree; paths join with "/". It is a Tree whose rows

### `EditTable(label string; cols []Column; rows [][]string; at *[2]int; o EditTableOptions) ui.Element`

EditTable 就地编辑单元格；at 为 -1,-1 表示空闲。

### `EmptyTable(label string; cols []Column; text string; action string; o EmptyTableOptions) ui.Element`

EmptyTable is a table head over a message and action.

### `ExpandTable(label string; cols []Column; n int; open *ui.Set[int]; cell func(row col int); detail func(row int); o ExpandTableOptions) ui.Element`

ExpandTable rows open a springing detail row.

### `ExportMenu(label string; exports []Export; chosen *int; open *bool) ui.Element`

ExportMenu 展开格式；选定后将 data 复制到剪贴板。

### `Facets(label string; facets []Facet; chosen *ui.Set[string]) ui.Element`

Facets checks options; chosen holds "title/label".

### `Feed(label string; posts *[]Post) ui.Element`

Feed shows cards newest first; new ones slide in.

### `FilterBuilder(label string; fields []string; ops []string; rs *[]Rule; o FilterBuilderOptions) ui.Element`

FilterBuilder edits rules; rows enter and leave.

### `GridTable(label string; cols []ui.TableColumn; n int; cell func(row col int); o GridTableOptions) ui.Element`

GridTable 是数据网格：内核 ui.Table 加库 frame。

### `GridView(label string; tiles []Tile; chosen *int; o GridViewOptions) ui.Element`

GridView is a ui.GridView of chosen tiles.

### `GroupedList(label string; groups []Group; chosen *[2]int; o GroupedListOptions) ui.Element`

GroupedList pins group titles; chosen is group, item.

### `HeatTable(label string; rows []string; cols []string; values [][]float64; o HeatTableOptions) ui.Element`

HeatTable tints cells by value; a tint is fixed at assembly.

### `Inventory(label string; stock []Stock; o InventoryOptions) ui.Element`

Inventory shows SKU rows with stock bars colored by level.

### `JSONTree(label string; value any; open *ui.Set[string]; o JSONTreeOptions) ui.Element`

JSONTree shows decoded JSON colored by type; open holds pointers.

### `KVTable(label string; pairs []Pair; o KVTableOptions) ui.Element`

KVTable lists keys and values to copy.

### `Kanban(label string; lanes *[]Lane) ui.Element`

Kanban drags cards between lanes; Alt+arrows move them.

### `LoadingTable(label string; cols []Column; rows int) ui.Element`

LoadingTable 是表头加骨架闪烁行的表。

### `LogList(label string; lines *[]LogLine; o LogListOptions) ui.Element`

LogList follows leveled lines; new ones fade in.

### `MasterDetail(label string; items []string; chosen *int; detail func(i int); o MasterDetailOptions) ui.Element`

MasterDetail lists items beside the chosen one's detail.

### `Matrix(label string; rows []string; cols []string; marks *ui.Set[[2]int]; o MatrixOptions) ui.Element`

Matrix marks row and column pairs with checks.

### `Paginated(label string; cols []Column; n int; cell func(row col int); page *int; o PaginatedOptions) ui.Element`

Paginated pages a table from 0; pages cross-fade.

### `PinnedTable(label string; cols []Column; n int; cell func(row col int)) ui.Element`

PinnedTable fixes the first column; the rest scroll sideways.

### `Pivot(label string; records []Record; o PivotOptions) ui.Element`

Pivot sums records by row and column.

### `PropertyGrid(label string; props []Property) ui.Element`

PropertyGrid edits typed properties, one row each.

### `QueryBuilder(label string; fields []string; ops []string; q *Query; o QueryBuilderOptions) ui.Element`

QueryBuilder edits nested AND and OR groups.

### `RankList(label string; items []Ranked; o RankListOptions) ui.Element`

RankList ranks rows with bars by value; bars grow.

### `RecordView(label string; sections []Section) ui.Element`

RecordView 分区展示一条记录的字段；淡入显示。

### `ReorderList(label string; items *[]string; o ReorderListOptions) ui.Element`

ReorderList rows drag, or move by Alt+arrows.

### `Results(label string; query string; results []Result; chosen *int; o ResultsOptions) ui.Element`

Results lists results with query words marked.

### `RowActions(label string; actions []Action; chosen *int; open *bool) ui.Element`

RowActions 是打开操作菜单的「…」按钮。

### `SelectTable(label string; cols []Column; n int; chosen *ui.Set[int]; cell func(row col int); o SelectTableOptions) ui.Element`

SelectTable is a table with row checks.

### `Spreadsheet(label string; cells [][]string; at *[2]int) ui.Element`

Spreadsheet is a grid of cells; Enter edits.

### `StatList(label string; stats []Stat) ui.Element`

StatList shows label and value rows; values roll.

### `SwipeList(label string; items *[]string; archived *[]string) ui.Element`

SwipeList rows swipe right to archive, left to delete.

### `Table(label string; cols []Column; n int; sort *ui.SortOrder; cell func(row col int); o TableOptions) ui.Element`

Table 点表头排序；行序由调用方维护。

### `TableFooter(total int; page *int; size *int; o TableFooterOptions) ui.Element`

TableFooter picks page size and pages from 0.

### `TableToolbar(label string; query *string; d *Density; o TableToolbarOptions) ui.Element`

TableToolbar holds search, filters, columns and density.

### `TagCloud(label string; tags []Tag; chosen *int) ui.Element`

TagCloud sizes words by weight.

### `TimelineList(label string; moments []Moment) ui.Element`

TimelineList 把时间行排在时间轴上；错峰入场。

### `TotalsRow(label string; cols []Column; sums []int64; o TotalsRowOptions) ui.Element`

TotalsRow is a footer of column sums; digits roll.

### `Tree(label string; items []Item; open *ui.Set[string]; chosen *string; o TreeOptions) ui.Element`

Tree 是可滚动的文件夹树：深度优先扁平化，

### `TreeTable(label string; cols []Column; rows []TreeRow; open *ui.Set[string]; o TreeTableOptions) ui.Element`

TreeTable is an outline table; paths join with "/".

### `VersionList(label string; versions []Version; current *int; o VersionListOptions) ui.Element`

VersionList lists versions; restoring makes one current.

### `VirtualList(label string; n int; chosen *ui.Signal[int]; row func(i int, r ui.ListRow); o VirtualListOptions) ui.Element`

VirtualList 只构建视口内行。chosen 可 nil，signal 持选中行，

## 类型

### `type AccordionListOptions { AllowCollapse *bool (AllowCollapse 允许点击收起已展开行；nil 默认为 true。) }`

### `type Action { Label, Icon string }`

### `type Audit { Who, What, When string }`

### `type BulkBarOptions { Selected, Clear string (Selected 接收 count 的格式化文案。); Chose func(i int) (Chose 在用户选定操作后回调，参数为下标。); Cleared func() (Cleared 在用户清空选中时回调；栏会先清零 count。) }`

### `type CSVPreviewOptions { Header, Column, Empty string (Header 命名表头开关；Column 接收列号。); Height float32 (Height 限制行区高度；零则全部展开。) }`

### `type Card { Title, Text, Icon string }`

### `type Change { uint8 }`

### `type Column { Title string; Width float32; End bool (End 把单元格靠尾对齐。); ID string (ID 是排序键；空则用 Title（与 GridTable 的列 ID 心智对齐）。); Sortable *bool (Sortable 为 false 时该列不可点排序；sort 非空时默认 true。) }`

### `type ColumnMapperOptions { Skip string (Skip 命名未映射列的文案。); Map string (Map 命名列菜单；参数为列名。) }`

### `type CompareTableOptions { Yes, No string (Yes 与 No 命名勾选标记文案。) }`

### `type Density { uint8 }`

### `type DensitySwitchOptions { Names [3]string (Names label compact, default and roomy.) }`

### `type DiffItem { Change Change; Text string }`

### `type DiffListOptions { Added, Removed, Edited string (Added, Removed and Edited name the marks.) }`

### `type DiffRow { Change Change; Cells, Before []string }`

### `type DiffTableOptions { Added, Removed, Edited string (Added, Removed and Edited name the marks.) }`

### `type Dir { Name string; Count int; Children []Dir }`

### `type DirTreeOptions { Expand string (Expand names an arrow; it takes the name.) }`

### `type EditTableOptions { Edit string (Edit 为就地编辑的无障碍文案；带列名与行号。); Height float32 (Height 限制行区高度；零则全部展开。) }`

### `type EmptyTableOptions { Icon string (Icon is a Lucide name; "inbox" when empty.); Act func() (Act is what the action asks for, once the button is pressed.) }`

### `type Entry { Title string; Fields []Pair }`

### `type ExpandTableOptions { Expand string (Expand names an arrow; it takes the row.); Height float32 (Height 限制行区高度；零则全部展开。) }`

### `type Export { Name, Data string }`

### `type Facet { Title string; Options []FacetOption }`

### `type FacetOption { Label string; Count int }`

### `type Feature { Name string; Has []bool }`

### `type FilterBuilderOptions { Add string; Field, Op, Value, Remove string (Rule part names; each takes the rule number.) }`

### `type GridMode { int }`

### `type GridTableOptions { Empty string (Empty 无行时表头下的文案。); Fill bool (Fill 吃满父布局高度，让行有可滚动盒子。); KeepBars bool (KeepBars 让横竖滚动条常驻：内核默认只在指针悬停时显形，); Grid GridMode (Grid 是单元格之间的细线怎么画，零值 GridLines 即画：一张表里总是几列数字，); Sort *ui.SortOrder (Sort 是表头点击写入的排序，宿主也可自行设置。); Columns *ui.Signal[ui.TableLayout] (Columns 存用户拖出来的列序与列宽（内核 ui.TableLayout，按列 ID 记）。); Chosen *int (Chosen 是当前行，-1 表示没有。); Picked func(row int) (Picked 在用户选行后回调。); Sorted func() (Sorted 在排序变化后回调。); Submitted func(row int) (Submitted 在 Enter 或双击选中行时回调。) }`

### `type GridViewOptions { Height float32 (Height 为列表高度；零则用默认。) }`

### `type Group { Title string; Items []string }`

### `type GroupedListOptions { Height float32 (Height 为列表高度；零则用默认。) }`

### `type HeatTableOptions { Format string (Format 打印数值；空则用 "%g"。) }`

### `type InventoryOptions { Low float64 (Low turns bars red; zero gives 0.2.); Of string (Of takes the count and capacity.) }`

### `type Item { Key string (Key 向宿主命名此行；Open 与 chosen 存 key，须); Name string (Name 是行文案；Unlike Key 可含斜杠与重名，); Folder bool (Folder 标记可展开的行；叶子不占箭头位，); Kids bool (Kids 表示文件夹还有宿主本帧未带的子行。); Count int (Count 是名称后的小数字：条目数或命中数。); ShowCount bool (ShowCount 控制是否显示；文件夹常用，叶子通常关。); Icon string (Icon 为 kebab 图标名；空则按 folder/file 默认。); Trailing func() (Trailing 在名称后绘制宿主附加内容：徽标、时间等。); Children []Item (Children 是下一层行，顺序由宿主决定；) }`

### `type JSONTreeOptions { Expand string (Expand names an arrow; it takes the key.); Search string (Search 是过滤条的文案，同时是它的无障碍名；留空按 "Search this JSON"。); Query *string (Query 是宿主持有的那串查找词：给它就在树上方多一条过滤条，命中连祖先自动摊开。) }`

### `type KVTableOptions { Copy string (Copy takes the key.) }`

### `type Lane { Title string; Cards []string }`

### `type Level { uint8 }`

### `type LogLine { Level Level; Time, Text string }`

### `type LogListOptions { Height float32 (Height 为列表高度；零则用默认。); Levels [4]string (Levels name the four levels, debug first.) }`

### `type MasterDetailOptions { Empty string (Empty shows while nothing is chosen.) }`

### `type MatrixOptions { Mark string (Mark names a check; it takes the row and column.) }`

### `type Moment { Date, Title, Text string }`

### `type Node { Label string; Children []Node }`

### `type PaginatedOptions { Size int (Size is rows per page; zero gives 10.); Prev, Next, Of string (Of takes the page and the page count.) }`

### `type Pair { Key, Value string }`

### `type PivotOptions { Total, Format string (Total heads the sums; Format prints a value.) }`

### `type Post { ID, Title, Text string }`

### `type Property { Name string; Value any; Min, Max, Step float64 (Min, Max and Step bound a number.) }`

### `type Query { Any bool; Rules []Rule; Groups []Query }`

### `type QueryBuilderOptions { All, Any, AddRule, AddGroup, RemoveGroup string; Field, Op, Value, Remove string (Rule part names; each takes the rule number.) }`

### `type RankListOptions { Format string (Format 打印数值；空则用 "%g"。) }`

### `type Ranked { Label string; Value float64 }`

### `type Record { Row, Col string; Value float64 }`

### `type ReorderListOptions { Height float32 (Height 为列表高度；零则用默认。) }`

### `type Result { Title, Snippet string }`

### `type ResultsOptions { Empty string (Empty shows when there are no results.) }`

### `type Rule { Field, Op, Value string }`

### `type Section { Title string; Fields []Pair }`

### `type SelectTableOptions { All, Row string (All names the header check; Row takes the number.); Height float32 (Height 限制行区高度；零则全部展开。) }`

### `type Stat { Label string; Value int64; Unit string }`

### `type Stock { SKU, Name string; Count, Max int }`

### `type TableFooterOptions { Sizes []int (Sizes offered; nil gives 10, 25, 50.); Rows, Range, Prev, Next string (Range takes first, last and total rows.) }`

### `type TableOptions { Empty string (Empty 无行时的文案。); Height float32 (Height 把行滚进定高；零则全部展开。); Chosen *int (Chosen 是选中行，-1 表示无；滚动表自己管方向键。); Fill bool (Fill 在 Height 为零时吃满父布局并虚拟化行。Height 优先。); Density *Density (Density 控制行内边距；nil 用主题默认。); Picked func(row int) (Picked 报告用户选中的行。); Sorted func() (Sorted 在表头写入新排序后回调。); Submitted func(row int) (Submitted 报告回车或双击选中行。) }`

### `type TableToolbarOptions { Search, Filters, Columns, Density string; Densities [3]string (Densities label compact, default and roomy.); OnFilters, OnColumns func() (OnFilters and OnColumns report the user opening the two menus, which) }`

### `type Tag { Text string; Weight float64 }`

### `type Tile { Label, Icon string }`

### `type TotalsRowOptions { Total string (Total heads the first column.) }`

### `type TreeOptions { Expand string (Expand 命名箭头；参数为名称。); Tap func(key string) (Tap 把文件夹行点击交给宿主；浏览器要打开并记下落点，); Picked func(key string) (Picked 把叶子行的选中交给宿主，点击或按键皆可；); Submitted func(key string) (Submitted 报告回车或双击的叶子行，交其 key：); Folded func(key string, open bool) (Folded 报告箭头与左右键的开合：集合已变；宿主若列出); Drag func(key string) any (Drag 定义行被拖出时携带的值；nil 表示不可拖。); Takes func(key string, v any) bool (Takes 判断行是否接受拖入值；同时门控高亮与 Drop。); Drop func(key string, v any) (Drop 把释放在某行上的值交给宿主；); Menu func(key string) func(m *ui.Menu) (Menu 返回行的上下文菜单；副击在行处打开，); RowPadding theme.Inset (RowPadding 为行内边距；树比列表密，); RowHeight float32 (RowHeight 固定行高；零则由内容决定。); Height float32 (Height 为整棵树高度；零则用默认。); KeepAccent bool (KeepAccent 让选中行保持 accent，无论键盘在谁。); Empty func() (Empty 在无行时绘制列；原因文案归宿主：) }`

### `type TreeRow { Cells []string; Children []TreeRow }`

### `type TreeTableOptions { Expand string (Expand takes the row's first cell.); Height float32 (Height 限制行区高度；零则全部展开。) }`

### `type Version { Name, When, Note string }`

### `type VersionListOptions { Restore, Current string (Restore names the button; Current marks the live one.) }`

### `type VirtualListOptions { Height float32 (Height 为列表高度；零则用默认。); RowPadding theme.Inset (RowPadding 覆盖行内边距（默认 theme.InsetRow）。); KeepAccent bool (KeepAccent 让选中行保持 accent，无论键盘在谁。); DragRows func(rows []int) any (DragRows 让行可拖出列表，类似 Element.Drag 携值；); Picked func(row int) (Picked 报告用户选中行，为本帧下标；); Submitted func(row int) (Submitted 报告回车或双击选中行，为本帧下标；); Keys func(k ui.KeyEvent) bool (Keys 让宿主在列表之前接键盘，返回 true 即这键归宿主、) }`

## 常量

### `ChangeAdded `

### `ChangeEdited `

### `ChangeRemoved `

### `ChangeSame Change`

### `DensityCompact `

### `DensityDefault Density`

### `DensityRoomy `

### `GridLines GridMode`

GridLines 给每个单元格补上右缘与底缘的细线，表头也一并有——线跟外框与

### `GridPlain `

GridPlain 什么都不补，只留内核在表头下画的那条通栏线：行很密、或表只有

### `LevelDebug Level`

### `LevelError `

### `LevelInfo `

### `LevelWarn `

