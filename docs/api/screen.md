# screen

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `AdminDesk(o AdminDeskOptions) ui.Element`

AdminDesk 是一页后台管理台：左边入口与筛选，右边一句摘要、一张表、底下一横分页。

### `MonitorWall(o MonitorWallOptions) ui.Element`

MonitorWall 是一面 SCADA 风大屏：顶栏留品牌与实时计数，下面按行分格，

### `SettingsWindow(cat *string; cats []form.SettingsCategory; dirty func() bool; o SettingsWindowOptions) ui.Element`

SettingsWindow 是一扇设置窗里的那一整页：顶上保存与放弃那一横（必要时再加一横

## 类型

### `type AdminDeskOptions { Title string; Summary string (Summary 是标题下面那句，条数由宿主按筛选后的结果填。); Nav string (Nav 是侧栏那一列的无障碍名。); Sections []DeskSection; Section *int (Section 是宿主当前站在哪个入口上（下标）。); Search *string (Search 与 Filters 是工具条那两只宿主指针：搜索词与已选筛选项。); SearchHint string; Filters *[]form.Filter; Facets []form.Facet; Clear string; Table string (Table 是表的无障碍名；Columns、Rows、Cell 与 data.Table 同一个形状。); Columns []data.Column; Rows int; Cell func(row col int); Sort *ui.SortOrder; Chosen *int; Picked func(row int); Empty string; Page *int (Page 与 Pages 是分页那两颗：页码指针（从 1 数）与总页数。); Pages int; PageWord string (PageWord 给 Pagination 命名一颗页面（含一个 %d），Footer 是右下角那句条数。); Footer string }`

### `type DeskSection { Key string; Label string; Icon string }`

### `type MonitorWallOptions { Title string; Brand string (Brand 是顶栏左边的品牌位。); Live *int (Live 是顶栏那颗实时计数：宿主自己往里写，页每帧现问，nil 就不画。); Alive string (Alive 与 Note 是那颗计数的名字与下面那句注。); Note string; Empty string (Empty 是一格都没有时的文案。); Columns int; Cell float32; Body float32; Panels []WallPanel }`

### `type SettingsWindowOptions { Title string; Message string (Message、Discard、Save 是脏条那一横的文案；宿主递 T() 就换过来。); Discard string; Save string; Apply func() (Apply 是按下 Save 时叫的那只手，Revert 是 Discard 那只（递进 DirtyBar 的 Options，); Revert func(); Hint string (Hint 是顶横左端那句说明（可空）。标题不在这里重复：form.SettingsPage 已经把); Actions func() (Actions 是顶横末端的插槽，宿主想再摆一颗按钮就递一只手进来（可空）。) }`

### `type WallPanel { Title string; Cols int (Cols 是这一格占几列，0 按一格算；超过整排列数就夹到整排。); Draw func() }`

