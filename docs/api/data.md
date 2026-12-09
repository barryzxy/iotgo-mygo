# data

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `AccordionList(label string; titles []string; open *int; detail func(i int); o AccordionListOptions) ui.Element`

AccordionList opens one row's detail at a time.

### `AuditTrail(label string; audits []Audit) ui.Element`

AuditTrail lists changes by person; rows stagger in.

### `BulkBar(count *int; actions []Action; chosen *int; o BulkBarOptions) ui.Element`

BulkBar slides up actions while count > 0. The count is the host's,

### `CSVPreview(label string; text *string; header *bool; o CSVPreviewOptions) ui.Element`

CSVPreview tables CSV text; a switch sets the header. The text is the

### `CardList(label string; cards []Card; chosen *int) ui.Element`

CardList stacks cards that lift on hover.

### `CheckTree(label string; nodes []Node; checked *ui.Set[string]) ui.Element`

CheckTree cascades checks; checked holds leaf paths.

### `ColumnMapper(label string; sources []string; fields []string; mapping *[]string; o ColumnMapperOptions) ui.Element`

ColumnMapper maps source columns to fields; "" skips one.

### `ColumnPicker(label string; order *[]string; hidden *ui.Set[string]) ui.Element`

ColumnPicker shows, hides and reorders columns.

### `CompareTable(label string; plans []string; features []Feature; o CompareTableOptions) ui.Element`

CompareTable shows features across plans; checks draw in.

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

EditTable edits cells in place; at is -1, -1 idle.

### `EmptyTable(label string; cols []Column; text string; action string; o EmptyTableOptions) ui.Element`

EmptyTable is a table head over a message and action.

### `ExpandTable(label string; cols []Column; n int; open *ui.Set[int]; cell func(row col int); detail func(row int); o ExpandTableOptions) ui.Element`

ExpandTable 行可弹开明细。

### `ExportMenu(label string; exports []Export; chosen *int; open *bool) ui.Element`

ExportMenu opens formats; choosing one copies its data.

### `Facets(label string; facets []Facet; chosen *ui.Set[string]) ui.Element`

Facets checks options; chosen holds "title/label".

### `Feed(label string; posts *[]Post) ui.Element`

Feed shows cards newest first; new ones slide in.

### `FilterBuilder(label string; fields []string; ops []string; rs *[]Rule; o FilterBuilderOptions) ui.Element`

FilterBuilder edits rules; rows enter and leave.

### `GridTable(label string; cols []ui.TableColumn; n int; cell func(row col int); o GridTableOptions) ui.Element`

GridTable is the data grid: the kernel's ui.Table in the library's frame.

### `GridView(label string; tiles []Tile; chosen *int; o GridViewOptions) ui.Element`

GridView is a ui.GridView of chosen tiles.

### `GroupedList(label string; groups []Group; chosen *[2]int; o GroupedListOptions) ui.Element`

GroupedList pins group titles; chosen is group, item.

### `HeatTable(label string; rows []string; cols []string; values [][]float64; o HeatTableOptions) ui.Element`

HeatTable tints cells by value; tints animate.

### `Inventory(label string; stock []Stock; o InventoryOptions) ui.Element`

Inventory shows SKU rows with stock bars colored by level.

### `JSONTree(label string; value any; open *ui.Set[string]; o JSONTreeOptions) ui.Element`

JSONTree shows decoded JSON colored by type; open holds pointers.

### `KVTable(label string; pairs []Pair; o KVTableOptions) ui.Element`

KVTable lists keys and values to copy.

### `Kanban(label string; lanes *[]Lane) ui.Element`

Kanban drags cards between lanes; Alt+arrows move them.

### `LoadingTable(label string; cols []Column; rows int) ui.Element`

LoadingTable is a table head over sheen rows.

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

RecordView shows one record's fields in sections; it fades in.

### `ReorderList(label string; items *[]string; o ReorderListOptions) ui.Element`

ReorderList rows drag, or move by Alt+arrows.

### `Results(label string; query string; results []Result; chosen *int; o ResultsOptions) ui.Element`

Results lists results with query words marked.

### `RowActions(label string; actions []Action; chosen *int; open *bool) ui.Element`

RowActions is a "…" button opening actions.

### `SelectTable(label string; cols []Column; n int; chosen *ui.Set[int]; cell func(row col int); o SelectTableOptions) ui.Element`

SelectTable 是带行勾选的表。

### `Spreadsheet(label string; cells [][]string; at *[2]int) ui.Element`

Spreadsheet is a grid of cells; Enter edits.

### `StatList(label string; stats []Stat) ui.Element`

StatList shows label and value rows; values roll.

### `SwipeList(label string; items *[]string; archived *[]string) ui.Element`

SwipeList rows swipe right to archive, left to delete.

### `Table(label string; cols []Column; n int; sort *ui.SortOrder; cell func(row col int); o TableOptions) ui.Element`

Table 表头可排序；行序由调用方按 sort 重排。

### `TableFooter(total int; page *int; size *int; o TableFooterOptions) ui.Element`

TableFooter picks page size and pages from 0.

### `TableToolbar(label string; query *string; d *Density; o TableToolbarOptions) ui.Element`

TableToolbar holds search, filters, columns and density.

### `TagCloud(label string; tags []Tag; chosen *int) ui.Element`

TagCloud sizes words by weight.

### `TimelineList(label string; moments []Moment) ui.Element`

TimelineList lays dated rows on a line; they stagger in.

### `TotalsRow(label string; cols []Column; sums []int64; o TotalsRowOptions) ui.Element`

TotalsRow is a footer of column sums; digits roll.

### `Tree(label string; items []Item; open *ui.Set[string]; chosen *string; o TreeOptions) ui.Element`

Tree is a folder tree that scrolls: rows flatten depth-first, a folder's

### `TreeTable(label string; cols []Column; rows []TreeRow; open *ui.Set[string]; o TreeTableOptions) ui.Element`

TreeTable is an outline table; paths join with "/".

### `VersionList(label string; versions []Version; current *int; o VersionListOptions) ui.Element`

VersionList lists versions; restoring makes one current.

### `VirtualList(label string; n int; chosen *ui.Signal[int]; row func(i int, r ui.ListRow); o VirtualListOptions) ui.Element`

VirtualList builds rows in view. chosen may be nil, and the signal

## 类型

### `type AccordionListOptions { AllowCollapse *bool (AllowCollapse lets a click close the open row. nil defaults to true;) }`

### `type Action { Label, Icon string }`

### `type Audit { Who, What, When string }`

### `type BulkBarOptions { Selected, Clear string (Selected takes the count.); Chose func(i int) (Chose reports the action the user picked, by its index.); Cleared func() (Cleared reports the user dropping the selection. The bar zeroes the) }`

### `type CSVPreviewOptions { Header, Column, Empty string (Header names the switch; Column takes the number.); Height float32 (Height scrolls the rows within it; zero shows them all.) }`

### `type Card { Title, Text, Icon string }`

### `type Change { uint8 }`

### `type Column { Title string; Width float32; End bool (End 把单元格靠尾对齐。); ID string (ID 是排序键；空则用 Title（与 GridTable 的列 ID 心智对齐）。); Sortable *bool (Sortable 为 false 时该列不可点排序；sort 非空时默认 true。) }`

### `type ColumnMapperOptions { Skip string (Skip names leaving a column unmapped.); Map string (Map names a column's menu; it takes the column.) }`

### `type CompareTableOptions { Yes, No string (Yes and No name the marks.) }`

### `type Density { uint8 }`

### `type DensitySwitchOptions { Names [3]string (Names label compact, default and roomy.) }`

### `type DiffItem { Change Change; Text string }`

### `type DiffListOptions { Added, Removed, Edited string (Added, Removed and Edited name the marks.) }`

### `type DiffRow { Change Change; Cells, Before []string }`

### `type DiffTableOptions { Added, Removed, Edited string (Added, Removed and Edited name the marks.) }`

### `type Dir { Name string; Count int; Children []Dir }`

### `type DirTreeOptions { Expand string (Expand names an arrow; it takes the name.) }`

### `type EditTableOptions { Edit string (Edit 无障碍名，带列名与行号。); Height float32 (Height 限制行区高度；零则全部展开。); Fill bool (Fill 吃满父布局并虚拟化；Height 优先。); Density *Density }`

### `type EmptyTableOptions { Icon string (Icon is a Lucide name; "inbox" when empty.); Act func() (Act is what the action asks for, once the button is pressed.) }`

### `type Entry { Title string; Fields []Pair }`

### `type ExpandTableOptions { Expand string (Expand 是箭头无障碍名，带行号。); Height float32 (Height 限制行区高度；零则全部展开。); Fill bool (Fill 吃满父布局并虚拟化；Height 优先。); Density *Density }`

### `type Export { Name, Data string }`

### `type Facet { Title string; Options []FacetOption }`

### `type FacetOption { Label string; Count int }`

### `type Feature { Name string; Has []bool }`

### `type FilterBuilderOptions { Add string; Field, Op, Value, Remove string (Rule part names; each takes the rule number.) }`

### `type GridTableOptions { Empty string (Empty 无行时表头下的文案。); Fill bool (Fill 吃满父布局高度，让行有可滚动盒子。); Density *Density (Density 控制行高；nil 用内核默认（约 8 倍 Spacing）。); Sort *ui.SortOrder (Sort 是表头点击写入的排序，宿主也可自行设置。); Chosen *int (Chosen 是当前行，-1 表示没有。); Picked func(row int) (Picked 在用户选行后回调。); Sorted func() (Sorted 在排序变化后回调。); Submitted func(row int) (Submitted 在 Enter 或双击选中行时回调。) }`

### `type GridViewOptions { Height float32 (Height of the list; zero gives the default.) }`

### `type Group { Title string; Items []string }`

### `type GroupedListOptions { Height float32 (Height of the list; zero gives the default.) }`

### `type HeatTableOptions { Format string (Format prints a value; "%g" when empty.) }`

### `type InventoryOptions { Low float64 (Low turns bars red; zero gives 0.2.); Of string (Of takes the count and capacity.) }`

### `type Item { Key string (Key names the row to the host. Open and chosen hold keys, so it has); Name string (Name is the row text. Unlike Key it may hold anything, slashes and); Folder bool (Folder marks a row that can open. A leaf spares the arrow's slot so); Kids bool (Kids says the folder holds rows the host left out of this frame. A); Count int (Count is the small number after the name: items held, entries found.); ShowCount bool (ShowCount prints it. Folders usually do; leaves say nothing.); Icon string (Icon is a kebab name. Empty picks folder, or file, by kind.); Trailing func() (Trailing draws what the host wants after the name: a badge, a time, a); Children []Item (Children are the rows one level down, in whatever order the host) }`

### `type JSONTreeOptions { Expand string (Expand names an arrow; it takes the key.) }`

### `type KVTableOptions { Copy string (Copy takes the key.) }`

### `type Lane { Title string; Cards []string }`

### `type Level { uint8 }`

### `type LogLine { Level Level; Time, Text string }`

### `type LogListOptions { Height float32 (Height of the list; zero gives the default.); Levels [4]string (Levels name the four levels, debug first.) }`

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

### `type RankListOptions { Format string (Format prints a value; "%g" when empty.) }`

### `type Ranked { Label string; Value float64 }`

### `type Record { Row, Col string; Value float64 }`

### `type ReorderListOptions { Height float32 (Height of the list; zero gives the default.) }`

### `type Result { Title, Snippet string }`

### `type ResultsOptions { Empty string (Empty shows when there are no results.) }`

### `type Rule { Field, Op, Value string }`

### `type Section { Title string; Fields []Pair }`

### `type SelectTableOptions { All, Row string (All 是表头全选名；Row 带行号。); Height float32 (Height 限制行区高度；零则全部展开。); Fill bool (Fill 吃满父布局并虚拟化；Height 优先。); Density *Density (Density 控制行高；nil 用主题默认。) }`

### `type Stat { Label string; Value int64; Unit string }`

### `type Stock { SKU, Name string; Count, Max int }`

### `type TableFooterOptions { Sizes []int (Sizes offered; nil gives 10, 25, 50.); Rows, Range, Prev, Next string (Range takes first, last and total rows.) }`

### `type TableOptions { Empty string (Empty 无行时的文案。); Height float32 (Height 限制行区高度并滚动；零表示全部展开。); Chosen *int (Chosen 是选中行，-1 表示没有；滚动列表用方向键跟它。); Fill bool (Fill 吃满父布局并虚拟化行；Height 优先。); Density *Density (Density 控制行高；nil 用主题默认行内边距。); Picked func(row int) (Picked 在用户选行后回调。); Sorted func() (Sorted 在表头写入新排序后回调。); Submitted func(row int) (Submitted 在 Enter 或双击选中行时回调。) }`

### `type TableToolbarOptions { Search, Filters, Columns, Density string; Densities [3]string (Densities label compact, default and roomy.); OnFilters, OnColumns func() (OnFilters and OnColumns report the user opening the two menus, which) }`

### `type Tag { Text string; Weight float64 }`

### `type Tile { Label, Icon string }`

### `type TotalsRowOptions { Total string (Total heads the first column.) }`

### `type TreeOptions { Expand string (Expand names the arrow; it takes the name.); Tap func(key string) (Tap hands a folder row's click to the host. A browser wants that); Picked func(key string) (Picked hands the host a leaf row's choice, by click or by key: the); Folded func(key string, open bool) (Folded reports an arrow's turn: the set already changed, and the); Drag func(key string) any (Drag names the value a row carries when the pointer drags it out;); Takes func(key string, v any) bool (Takes says whether a row accepts a value: it gates both the row's); Drop func(key string, v any) (Drop hands the host a value let go over one of its rows. The row); Menu func(key string) func(m *ui.Menu) (Menu returns the context menu of one row, which the secondary click); RowPadding theme.Inset (RowPadding is the row's inset. A tree is denser than a list, so the); RowHeight float32 (RowHeight pins a row; zero lets the content decide.); Height float32 (Height of the whole tree; zero gives the default.); KeepAccent bool (KeepAccent paints the chosen row in the accent whatever holds the); Empty func() (Empty draws the column when there is no row at all. Saying why is the) }`

### `type TreeRow { Cells []string; Children []TreeRow }`

### `type TreeTableOptions { Expand string (Expand 无障碍名，带首格文案。); Height float32 (Height 限制行区高度；零则全部展开。); Fill bool (Fill 吃满父布局并虚拟化；Height 优先。); Density *Density }`

### `type Version { Name, When, Note string }`

### `type VersionListOptions { Restore, Current string (Restore names the button; Current marks the live one.) }`

### `type VirtualListOptions { Height float32 (Height of the list; zero gives the default.); RowPadding theme.Inset (RowPadding overrides the per-row inset (default theme.InsetRow).); KeepAccent bool (KeepAccent paints the chosen row in the accent whatever holds the); DragRows func(rows []int) any (DragRows lets a row be dragged out of the list, as Element.Drag); Picked func(row int) (Picked reports the row the user chose, as the index it stands at) }`

## 常量

### `ChangeAdded `

### `ChangeEdited `

### `ChangeRemoved `

### `ChangeSame Change`

### `DensityCompact `

### `DensityDefault Density`

### `DensityRoomy `

### `LevelDebug Level`

### `LevelError `

### `LevelInfo `

### `LevelWarn `

