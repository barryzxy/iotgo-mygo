# data

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `AccordionList(c *ui.Context, label string; titles []string; open *int; detail func(i int); o AccordionListOptions)`

AccordionList opens one row's detail at a time.

### `AuditTrail(c *ui.Context, label string; audits []Audit)`

AuditTrail lists changes by person; rows stagger in.

### `BulkBar(c *ui.Context, count int; actions []Action; chosen *int; o BulkBarOptions)`

BulkBar slides up actions while count > 0.

### `CSVPreview(c *ui.Context, label string; text string; header *bool; o CSVPreviewOptions)`

CSVPreview tables CSV text; a switch sets the header.

### `CardList(c *ui.Context, label string; cards []Card; chosen *int)`

CardList stacks cards that lift on hover.

### `CheckTree(c *ui.Context, label string; nodes []Node; checked *ui.Selection[string])`

CheckTree cascades checks; checked holds leaf paths.

### `ColumnMapper(c *ui.Context, label string; sources []string; fields []string; mapping *[]string; o ColumnMapperOptions)`

ColumnMapper maps source columns to fields; "" skips one.

### `ColumnPicker(c *ui.Context, label string; order *[]string; hidden *ui.Selection[string])`

ColumnPicker shows, hides and reorders columns.

### `CompareTable(c *ui.Context, label string; plans []string; features []Feature; o CompareTableOptions)`

CompareTable shows features across plans; checks draw in.

### `DataCards(c *ui.Context, label string; entries []Entry; chosen *int)`

DataCards lays records out as cards in a grid.

### `DensitySwitch(c *ui.Context, label string; d *Density; o DensitySwitchOptions)`

DensitySwitch picks compact, default or roomy rows.

### `DiffList(c *ui.Context, label string; items []DiffItem; o DiffListOptions)`

DiffList marks added, removed and changed items.

### `DiffTable(c *ui.Context, label string; cols []Column; rows []DiffRow; o DiffTableOptions)`

DiffTable tints rows by change, striking old values.

### `DirTree(c *ui.Context, label string; dirs []Dir; open *ui.Selection[string]; chosen *string; o DirTreeOptions)`

DirTree is a folder tree; paths join with "/". It is a Tree whose rows

### `EditTable(c *ui.Context, label string; cols []Column; rows [][]string; at *[2]int; o EditTableOptions)`

EditTable edits cells in place; at is -1, -1 idle.

### `EmptyTable(c *ui.Context, label string; cols []Column; text string; action string; o EmptyTableOptions)`

EmptyTable is a table head over a message and action.

### `ExpandTable(c *ui.Context, label string; cols []Column; n int; open *ui.Selection[int]; cell func(row col int); detail func(row int); o ExpandTableOptions)`

ExpandTable rows open a springing detail row.

### `ExportMenu(c *ui.Context, label string; exports []Export; chosen *int; open *bool)`

ExportMenu opens formats; choosing one copies its data.

### `Facets(c *ui.Context, label string; facets []Facet; chosen *ui.Selection[string])`

Facets checks options; chosen holds "title/label".

### `Feed(c *ui.Context, label string; posts []Post)`

Feed shows cards newest first; new ones slide in.

### `FilterBuilder(c *ui.Context, label string; fields []string; ops []string; rs *[]Rule; o FilterBuilderOptions)`

FilterBuilder edits rules; rows enter and leave.

### `GridTable(c *ui.Context, label string; state *ui.ListState; cols []ui.TableColumn; n int; cell func(row col int); o GridTableOptions)`

GridTable is the data grid: the kernel's ui.Table in the library's frame.

### `GridView(c *ui.Context, label string; tiles []Tile; chosen *int; o GridViewOptions)`

GridView is a ui.GridView of chosen tiles.

### `GroupedList(c *ui.Context, label string; groups []Group; chosen *[2]int; o GroupedListOptions)`

GroupedList pins group titles; chosen is group, item.

### `HeatTable(c *ui.Context, label string; rows []string; cols []string; values [][]float64; o HeatTableOptions)`

HeatTable tints cells by value; tints animate.

### `Inventory(c *ui.Context, label string; stock []Stock; o InventoryOptions)`

Inventory shows SKU rows with stock bars colored by level.

### `JSONTree(c *ui.Context, label string; value any; open *ui.Selection[string]; o JSONTreeOptions)`

JSONTree shows decoded JSON colored by type; open holds pointers.

### `KVTable(c *ui.Context, label string; pairs []Pair; o KVTableOptions)`

KVTable lists keys and values to copy.

### `Kanban(c *ui.Context, label string; lanes *[]Lane)`

Kanban drags cards between lanes; Alt+arrows move them.

### `LoadingTable(c *ui.Context, label string; cols []Column; rows int)`

LoadingTable is a table head over sheen rows.

### `LogList(c *ui.Context, label string; lines []LogLine; o LogListOptions)`

LogList follows leveled lines; new ones fade in.

### `MasterDetail(c *ui.Context, label string; items []string; chosen *int; detail func(i int); o MasterDetailOptions)`

MasterDetail lists items beside the chosen one's detail.

### `Matrix(c *ui.Context, label string; rows []string; cols []string; marks *ui.Selection[[2]int]; o MatrixOptions)`

Matrix marks row and column pairs with checks.

### `Paginated(c *ui.Context, label string; cols []Column; n int; cell func(row col int); page *int; o PaginatedOptions)`

Paginated pages a table from 0; pages cross-fade.

### `PinnedTable(c *ui.Context, label string; cols []Column; n int; cell func(row col int))`

PinnedTable fixes the first column; the rest scroll sideways.

### `Pivot(c *ui.Context, label string; records []Record; o PivotOptions)`

Pivot sums records by row and column.

### `PropertyGrid(c *ui.Context, label string; props []Property)`

PropertyGrid edits typed properties, one row each.

### `QueryBuilder(c *ui.Context, label string; fields []string; ops []string; q *Query; o QueryBuilderOptions)`

QueryBuilder edits nested AND and OR groups.

### `RankList(c *ui.Context, label string; items []Ranked; o RankListOptions)`

RankList ranks rows with bars by value; bars grow.

### `RecordView(c *ui.Context, label string; sections []Section)`

RecordView shows one record's fields in sections; it fades in.

### `ReorderList(c *ui.Context, label string; items *[]string; o ReorderListOptions)`

ReorderList rows drag, or move by Alt+arrows.

### `Results(c *ui.Context, label string; query string; results []Result; chosen *int; o ResultsOptions)`

Results lists results with query words marked.

### `RowActions(c *ui.Context, label string; actions []Action; chosen *int; open *bool)`

RowActions is a "…" button opening actions.

### `SelectTable(c *ui.Context, label string; cols []Column; n int; chosen *ui.Selection[int]; cell func(row col int); o SelectTableOptions)`

SelectTable is a table with row checks.

### `Spreadsheet(c *ui.Context, label string; cells [][]string; at *[2]int)`

Spreadsheet is a grid of cells; Enter edits.

### `StatList(c *ui.Context, label string; stats []Stat)`

StatList shows label and value rows; values roll.

### `SwipeList(c *ui.Context, label string; items *[]string; archived *[]string)`

SwipeList rows swipe right to archive, left to delete.

### `Table(c *ui.Context, label string; cols []Column; n int; sort *ui.SortOrder; cell func(row col int); o TableOptions)`

Table sorts on header clicks; caller orders rows.

### `TableFooter(c *ui.Context, total int; page *int; size *int; o TableFooterOptions)`

TableFooter picks page size and pages from 0.

### `TableToolbar(c *ui.Context, label string; query *string; d *Density; o TableToolbarOptions)`

TableToolbar holds search, filters, columns and density.

### `TagCloud(c *ui.Context, label string; tags []Tag; chosen *int)`

TagCloud sizes words by weight.

### `TimelineList(c *ui.Context, label string; moments []Moment)`

TimelineList lays dated rows on a line; they stagger in.

### `TotalsRow(c *ui.Context, label string; cols []Column; sums []int64; o TotalsRowOptions)`

TotalsRow is a footer of column sums; digits roll.

### `Tree(c *ui.Context, label string; items []Item; open *ui.Selection[string]; chosen *string; o TreeOptions)`

Tree is a folder tree that scrolls: rows flatten depth-first, a folder's

### `TreeTable(c *ui.Context, label string; cols []Column; rows []TreeRow; open *ui.Selection[string]; o TreeTableOptions)`

TreeTable is an outline table; paths join with "/".

### `VersionList(c *ui.Context, label string; versions []Version; current *int; o VersionListOptions)`

VersionList lists versions; restoring makes one current.

### `VirtualList(c *ui.Context, label string; n int; chosen *int; row func(i int); o VirtualListOptions)`

VirtualList builds rows in view; chosen may be nil.

## 类型

### `type AccordionListOptions { AllowCollapse *bool (AllowCollapse lets a click close the open row. nil defaults to true;) }`

### `type Action { Label, Icon string }`

### `type Audit { Who, What, When string }`

### `type BulkBarOptions { Selected, Clear string (Selected takes the count.) }`

### `type CSVPreviewOptions { Header, Column, Empty string (Header names the switch; Column takes the number.); Height float32 (Height scrolls the rows within it; zero shows them all.) }`

### `type Card { Title, Text, Icon string }`

### `type Change { uint8 }`

### `type Column { Title string; Width float32; End bool (End aligns cells to the end.) }`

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

### `type EditTableOptions { Edit string (Edit takes the column and row number.); Height float32 (Height scrolls the rows within it; zero shows them all.) }`

### `type EmptyTableOptions { Icon string (Icon is a Lucide name; "inbox" when empty.) }`

### `type Entry { Title string; Fields []Pair }`

### `type ExpandTableOptions { Expand string (Expand names an arrow; it takes the row.); Height float32 (Height scrolls the rows within it; zero shows them all.) }`

### `type Export { Name, Data string }`

### `type Facet { Title string; Options []FacetOption }`

### `type FacetOption { Label string; Count int }`

### `type Feature { Name string; Has []bool }`

### `type FilterBuilderOptions { Add string; Field, Op, Value, Remove string (Rule part names; each takes the rule number.) }`

### `type GridTableOptions { Empty string (Empty shows under the header while there are no rows.); Fill bool (Fill takes the room the table is offered rather than the height its); Picked func(row int) (Picked reports the row chosen in this frame.); Sorted func() (Sorted reports the header the rows now follow.); Submitted func(row int) (Submitted reports Enter or a double click on the chosen row.) }`

### `type GridViewOptions { Height float32 (Height of the list; zero gives the default.) }`

### `type Group { Title string; Items []string }`

### `type GroupedListOptions { Height float32 (Height of the list; zero gives the default.) }`

### `type HeatTableOptions { Format string (Format prints a value; "%g" when empty.) }`

### `type InventoryOptions { Low float64 (Low turns bars red; zero gives 0.2.); Of string (Of takes the count and capacity.) }`

### `type Item { Key string (Key names the row to the host. Open and chosen hold keys, so it has); Name string (Name is the row text. Unlike Key it may hold anything, slashes and); Folder bool (Folder marks a row that can open. A leaf spares the arrow's slot so); Kids bool (Kids says the folder holds rows the host left out of this frame. A); Count int (Count is the small number after the name: items held, entries found.); ShowCount bool (ShowCount prints it. Folders usually do; leaves say nothing.); Icon string (Icon is a kebab name. Empty picks folder, or file, by kind.); Trailing func(c *ui.Context) (Trailing draws what the host wants after the name: a badge, a time, a); Children []Item (Children are the rows one level down, in whatever order the host) }`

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

### `type SelectTableOptions { All, Row string (All names the header check; Row takes the number.); Height float32 (Height scrolls the rows within it; zero shows them all.) }`

### `type Stat { Label string; Value int64; Unit string }`

### `type Stock { SKU, Name string; Count, Max int }`

### `type TableFooterOptions { Sizes []int (Sizes offered; nil gives 10, 25, 50.); Rows, Range, Prev, Next string (Range takes first, last and total rows.) }`

### `type TableOptions { Empty string (Empty shows while there are no rows.); Height float32 (Height scrolls the rows within it; zero shows them all.); State *ui.ListState (State keeps the choice and the offset outside the frame, e.g. across); Fill bool (Fill virtualizes rows into the room the table is given. Height wins.); Picked func(row int) (Picked reports the row chosen in this frame.); Submitted func(row int) (Submitted reports Enter or a double click on the chosen row.) }`

### `type TableToolbarOptions { Search, Filters, Columns, Density string; Densities [3]string (Densities label compact, default and roomy.) }`

### `type Tag { Text string; Weight float64 }`

### `type Tile { Label, Icon string }`

### `type TotalsRowOptions { Total string (Total heads the first column.) }`

### `type TreeOptions { Expand string (Expand names the arrow; it takes the name.); Tap func(key string) (Tap hands a folder row's click to the host. A browser wants that); Drag func(key string) any (Drag names the value a row carries when the pointer drags it out;); Takes func(key string, v any) bool (Takes says whether a row accepts a value: it gates both the row's); Drop func(key string, v any) (Drop hands the host a value let go over one of its rows. The row); Menu func(key string) func(m *ui.Menu) (Menu returns the context menu of one row, which the secondary click); RowPadding theme.Inset (RowPadding is the row's inset. A tree is denser than a list, so the); RowHeight float32 (RowHeight pins a row; zero lets the content decide.); Height float32 (Height of the whole tree; zero gives the default.); State *ui.ListState (State keeps the scroll, the row identity and the cursor in the host,); KeepAccent bool (KeepAccent paints the chosen row in the accent whatever holds the); Empty func(c *ui.Context) (Empty draws the column when there is no row at all. Saying why is the) }`

### `type TreeRow { Cells []string; Children []TreeRow }`

### `type TreeTableOptions { Expand string (Expand takes the row's first cell.); Height float32 (Height scrolls the rows within it; zero shows them all.) }`

### `type Version { Name, When, Note string }`

### `type VersionListOptions { Restore, Current string (Restore names the button; Current marks the live one.) }`

### `type VirtualListOptions { Height float32 (Height of the list; zero gives the default.); State *ui.ListState (State keeps the list's own scroll, row identity and selection in the); RowPadding theme.Inset (RowPadding overrides the per-row inset (default theme.InsetRow).); KeepAccent bool (KeepAccent paints the chosen row in the accent whatever holds the); DragRows func(rows []int) any (DragRows lets a row be dragged out of the list, as Element.Drag) }`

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

