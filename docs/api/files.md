# files

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `ColumnBrowser(label string; columns [][]string; selected *[]int) ui.Element`

ColumnBrowser 显示 Finder 式的文件夹列，列会滑进来；提示音是 Select。

### `Compress(label string; before int64; after int64; o CompressOptions) ui.Element`

Compress shows sizes before and after compression as two bars.

### `Conflict(label string; mine FileItem; theirs FileItem; choice *ConflictChoice; o ConflictOptions) ui.Element`

Conflict compares two copies, keeping one or both; cue Select.

### `DownloadRow(item FileItem; progress float64; speed int64; opened *bool; o DownloadRowOptions) ui.Element`

DownloadRow 显示进度、速度与剩余时间；提示音是 Success。

### `Dropzone(label string; paths *[]string; o DropzoneOptions) ui.Element`

Dropzone takes dropped file paths; its border wakes; cue Drop.

### `FileCard(item FileItem; action *FileAction; o FileCardOptions) ui.Element`

FileCard 显示一条预览带、详情与菜单；悬停时抬起。

### `FileCrumbs(label string; parts []string; at *int; o FileCrumbsOptions) ui.Element`

FileCrumbs 显示带文件夹菜单的路径面包屑；提示音是 Open。

### `FileGrid(label string; list []FileItem; selected *int; o FileGridOptions) ui.Element`

FileGrid 把文件排成可选中的图标方格；提示音是 Select。

### `FileIcon(name string; o FileIconOptions) ui.Element`

FileIcon 是一格按扩展名挑的图标，换扩展名图标就跟着换。

### `FileList(label string; list []FileItem; selected *int; sort *FileSort; o FileListOptions) ui.Element`

FileList 显示可按列排序的文件行；提示音是 Select。

### `FilePreview(label string; item FileItem; content string; img *ui.Bitmap; o FilePreviewOptions) ui.Element`

FilePreview shows text, an image or details by file type.

### `FileSearch(label string; list []FileItem; query *string; kind *string; selected *int; o FileSearchOptions) ui.Element`

FileSearch filters files by name and type; cue Select.

### `FileTags(label string; tags []string; selected *[]bool) ui.Element`

FileTags toggles colored file tags, checked when on; cue Toggle.

### `FileTypeFilter(label string; types []TypeCount; selected *int) ui.Element`

FileTypeFilter toggles one type chip with its count; cue Toggle.

### `FolderCard(name string; count int; opened *bool; o FolderCardOptions) ui.Element`

FolderCard opens a folder showing its item count; cue Open.

### `ImageFiles(label string; images []ImageFile; selected *int) ui.Element`

ImageFiles 显示带文件名的缩略图，可选中；提示音是 Select。

### `MoveDialog(label string; folders []string; target *int; o MoveDialogOptions) ui.Element`

MoveDialog chooses a target folder from a tree; cue Drop.

### `NewFolder(name *string; o NewFolderOptions) ui.Element`

NewFolder names and submits a new folder; cue Pop.

### `PathBar(label string; parts []string; at *int) ui.Element`

PathBar 显示一条路径上的各级文件夹；提示音是 Tap。

### `Permissions(label string; role *PermissionRole; o PermissionsOptions) ui.Element`

Permissions 让用户挑 owner、editor 或 viewer；提示音是 Select。

### `Properties(item FileItem; path string; kind string; created time.Time; o PropertiesOptions) ui.Element`

Properties shows a file's size, type, dates and path.

### `QuotaWarning(used int64; total int64; upgraded *bool; o QuotaWarningOptions) ui.Element`

QuotaWarning 是存储快满时的横幅，带一颗升级键；提示音是 Warning。

### `RecentFiles(label string; list []FileItem; opened *int; o RecentFilesOptions) ui.Element`

RecentFiles 按打开时间列出文件；提示音是 Tap。

### `RenameRow(name *string) ui.Element`

RenameRow edits a name in place and glows; cue Success.

### `SelectBar(count int; action *SelectAction; o SelectBarOptions) ui.Element`

SelectBar 是一个选中计数加几颗动作键；提示音是 Tap。

### `ShareDialog(label string; people []SharePerson; link string; o ShareDialogOptions) ui.Element`

ShareDialog shows people with their roles and a copyable link.

### `Starred(label string; list []FileItem; starred *[]bool; o StarredOptions) ui.Element`

Starred 列出文件，星标会弹一下；提示音是 Toggle。

### `Storage(label string; parts []StoragePart; total int64; o StorageOptions) ui.Element`

Storage shows usage by type as a growing stacked bar.

### `SyncRow(item FileItem; state SyncState; o SyncRowOptions) ui.Element`

SyncRow shows a file's sync state, spinning while syncing.

### `Thumbs(label string; list []FileItem; zoom *float64; selected *int; o ThumbsOptions) ui.Element`

Thumbs 显示方格，尺寸由缩放滑块定；提示音是 Tick。

### `Trash(label string; items []FileItem; restored *int; o TrashOptions) ui.Element`

Trash 列出待还原的已删条目；提示音是 Success。

### `UploadButtonRow(action *UploadAction; o UploadButtonRowOptions) ui.Element`

UploadButtonRow 是一颗 Upload 加一个 New 菜单；提示音是 Open。

### `UploadList(label string; uploads *[]UploadItem; o UploadListOptions) ui.Element`

UploadList 显示上传进度条并带取消；提示音是 Close。

### `Versions(label string; versions []VersionItem; restored *int; o VersionsOptions) ui.Element`

Versions 在一条轨道上显示文件的各个版本；提示音是 Success。

### `ZipList(label string; entries []ZipEntry; opened *int; o ZipListOptions) ui.Element`

ZipList 列出归档条目，点开某一条看它的大小；提示音是 Toggle。

## 类型

### `type CompressOptions { Smaller, Larger, Before, After string }`

### `type ConflictChoice { uint8 }`

### `type ConflictOptions { Yours, Theirs, Mine, KeepTheirs, Both string; FormatDate func(t time.Time) string }`

### `type DownloadRowOptions { Open, Of, Done string; Left string (Left words the time to go, "%s" taking FormatLeft.); FormatLeft func(seconds float64) string }`

### `type DropzoneOptions { Prompt, Detail string; One, Many string (One and Many word the dropped count, "%d" taking it.); Height float32 }`

### `type FileAction { uint8 }`

### `type FileCardOptions { Menu, Open, Rename, Delete string; FormatDate func(t time.Time) string }`

### `type FileCrumbsOptions { Open string }`

### `type FileGridOptions { Folder string }`

### `type FileIconOptions { Size float32 (Size 是方格的边长，零值取默认。) }`

### `type FileItem { Name string; Size int64; Modified time.Time; Dir bool; Path string (Path 是装着它的文件夹，在有路径可展示时给出。) }`

### `type FileListOptions { Name, Size, Date string; FormatDate func(t time.Time) string }`

### `type FilePreviewOptions { Height float32; Empty, FileType, Folder, Modified string (FileType words a type, "%s" taking the extension.); FormatDate func(t time.Time) string }`

### `type FileSearchOptions { Placeholder, Empty, All string }`

### `type FileSort { uint8 }`

### `type FolderCardOptions { Item, Items string }`

### `type ImageFile { Item FileItem; Image *ui.Bitmap }`

### `type MoveDialogOptions { Title, Move string; To string (To words the chosen target, "%s" taking its path.) }`

### `type NewFolderOptions { Label, Placeholder, Create, Invalid string }`

### `type PermissionRole { uint8 }`

### `type PermissionsOptions { Viewer, Editor, Owner string; ViewerNote, EditorNote, OwnerNote string }`

### `type PropertiesOptions { Size, Type, Modified, Created, Path, Bytes string; FormatDate func(t time.Time) string }`

### `type QuotaWarningOptions { Format, Title, Of, Upgrade, Upgraded string (Format words fullness, "%.0f" taking the percent.) }`

### `type RecentFilesOptions { FormatDate func(t time.Time) string }`

### `type SelectAction { uint8 }`

### `type SelectBarOptions { Format, Download, Delete, Clear string }`

### `type ShareDialogOptions { Title, Copy, Anyone string }`

### `type SharePerson { Name, Email, Role string }`

### `type StarredOptions { Star, Unstar string }`

### `type StorageOptions { Of, Free string }`

### `type StoragePart { Name string; Bytes int64 }`

### `type SyncRowOptions { Done, Working, Failed string }`

### `type SyncState { uint8 }`

### `type ThumbsOptions { Zoom string }`

### `type TrashOptions { Restore, Empty, Note, Deleted string; FormatDate func(t time.Time) string }`

### `type TypeCount { Kind string; Sample string (Sample names a file of the kind, choosing the icon.); Count int }`

### `type UploadAction { uint8 }`

### `type UploadButtonRowOptions { Upload, New, Folder, File string }`

### `type UploadItem { Name string; Size int64; Progress float64 }`

### `type UploadListOptions { Cancel, Empty, Of, Done string }`

### `type VersionItem { ID, Author string; Modified time.Time; Size int64; Current bool }`

### `type VersionsOptions { Restore, Current string; FormatDate func(t time.Time) string }`

### `type ZipEntry { Name string; Size, Compressed int64 }`

### `type ZipListOptions { Compressed, Original string }`

## 常量

### `ConflictNone ConflictChoice`

### `Editor `

### `FileActionDelete `

### `FileActionNone FileAction`

### `FileActionOpen `

### `FileActionRename `

### `KeepBoth `

### `KeepMine `

### `KeepTheirs `

### `Owner `

### `SelectClear `

### `SelectDelete `

### `SelectDownload `

### `SelectNone SelectAction`

### `SortDate `

### `SortName FileSort`

### `SortSize `

### `SyncFailed `

### `Synced SyncState`

### `Syncing `

### `UploadFiles `

### `UploadNewFile `

### `UploadNewFolder `

### `UploadNone UploadAction`

### `Viewer PermissionRole`

