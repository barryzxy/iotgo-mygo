# overlay

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `ActionSheet(title string; actions []MenuItem; chosen *int; open *bool; o ActionSheetOptions) ui.Element`

ActionSheet 是bottom list of actions with Cancel。

### `AlertDialog(title string; message string; open *bool; o AlertDialogOptions) ui.Element`

AlertDialog 显示a title and message over action buttons, like。

### `AnchorMenu(trigger ui.Element; label string; list []MenuItem; chosen *int; open *bool) ui.Element`

AnchorMenu 打开a menu list under a trigger the caller built。

### `BottomSheet(title string; open *bool; snap *int; o BottomSheetOptions; content func()) ui.Element`

BottomSheet 是in-window panel dragged between snap heights, or down to。

### `BusyVeil(busy *ui.Signal[bool]; message string; content func()) ui.Element`

BusyVeil covers 内容 with a 转圈 and 消息 while 忙碌。

### `CalloutPopover(anchor ui.Element; open *bool; tone feedback.Tone; title string; text string) ui.Element`

CalloutPopover 是popover edged in a tone。

### `Coachmark(anchor ui.Element; title string; text string; open *bool; o CoachmarkOptions) ui.Element`

Coachmark 是one tip at a pulsing anchor。

### `CommandPalette(label string; commands []MenuItem; chosen *int; open *bool; o CommandPaletteOptions) ui.Element`

CommandPalette 打开on Cmd+K and filters commands as typed。

### `ConfirmDialog(title string; text string; open *bool; o ConfirmDialogOptions) ui.Element`

ConfirmDialog 请求with a title, text, Cancel and Confirm。

### `ConfirmPopover(anchor ui.Element; open *bool; o ConfirmPopoverOptions) ui.Element`

ConfirmPopover 请求to confirm; yes reports Yes。

### `ContextMenu(label string; target ui.Element; list []MenuItem; chosen *int; open *bool) ui.Element`

ContextMenu 打开a styled menu where target is right-clicked。

### `DangerDialog(title string; text string; open *bool; o DangerDialogOptions) ui.Element`

DangerDialog 确认a destructive action in the danger color。

### `Drawer(title string; open *bool; o DrawerOptions; content func()) ui.Element`

Drawer 是side panel sliding in from the end。

### `DropOverlay(files *[]string; o DropOverlayOptions; content func()) ui.Element`

DropOverlay 遮住content while files drag over it。

### `EmojiPicker(label string; groups []EmojiGroup; chosen *string; o EmojiPickerOptions) ui.Element`

EmojiPicker 是searchable grid of emoji by group。

### `FeedbackWidget(text *string; open *bool; o FeedbackWidgetOptions) ui.Element`

FeedbackWidget 是round button opening a form。

### `FloatingDialog(title string; open *bool; at *ui.Point; o FloatingDialogOptions; content func()) ui.Element`

FloatingDialog 是titled card the pointer can drag anywhere over the page。

### `FloatingPanel(title string; at *ui.Point; o FloatingPanelOptions; content func()) ui.Element`

FloatingPanel 拖动anywhere and springs back inside。

### `FullscreenModal(title string; open *bool; o FullscreenModalOptions; content func()) ui.Element`

FullscreenModal 填充the window and slides up。

### `HoverCard(label string; anchor ui.Element; content func()) ui.Element`

HoverCard 显示a card while anchor or card is hovered。

### `InfoPopover(label string; text string; open *bool) ui.Element`

InfoPopover 是"i" button opening a short text。

### `Inspector(title string; props []Prop; open *bool; o InspectorOptions) ui.Element`

Inspector 是right panel of properties; it slides in。

### `Lightbox(label string; images []*ui.Bitmap; captions []string; at *int; open *bool; o LightboxOptions) ui.Element`

Lightbox 显示images over a dark backdrop with arrows。

### `LockOverlay(title string; locked *bool; o LockOverlayOptions; content func()) ui.Element`

LockOverlay 模糊content under a locked panel until unlocked。

### `MentionMenu(label string; field ui.Element; query func() string; people []string; chosen *int; open *bool; o MentionMenuOptions) ui.Element`

MentionMenu 弹出people matching the query binding under the caller's field。

### `Menu(label string; list []MenuItem; chosen *int; open *bool) ui.Element`

Menu 是button opening a styled list of items。

### `MiniPlayer(title string; artist string; playing *bool; progress *float32; o MiniPlayerOptions) ui.Element`

MiniPlayer 是floating play bar with progress。

### `Modal(title string; open *bool; o ModalOptions; content func()) ui.Element`

Modal 是titled dialog scaling in over a dim。

### `NotificationPanel(label string; groups []NoticeGroup; open *bool; o NotificationPanelOptions) ui.Element`

NotificationPanel 是bell opening grouped notices。

### `Paywall(title string; text string; o PaywallOptions; content func()) ui.Element`

Paywall 模糊content under an upgrade card。

### `PiPBox(label string; corner *int; o PiPBoxOptions; content func()) ui.Element`

PiPBox 是thrown to a corner, 0 to 3。

### `PopoverCard(anchor ui.Element; open *bool; content func()) ui.Element`

PopoverCard 是arrowed card scaling from its anchor。

### `PreviewPane(label string; key *int; o PreviewPaneOptions; content func()) ui.Element`

PreviewPane 显示the selected item; content cross-fades by key。

### `PromptDialog(title string; value *string; open *bool; o PromptDialogOptions) ui.Element`

PromptDialog 请求for one line; value changes only on submit。

### `QuickView(anchor ui.Element; title string; open *bool; o QuickViewOptions; content func()) ui.Element`

QuickView 是preview card scaling up over its anchor。

### `RenameDialog(title string; name *string; open *bool; o RenameDialogOptions) ui.Element`

RenameDialog 编辑a name, its stem selected。

### `RichTooltip(anchor ui.Element; title string; text string) ui.Element`

RichTooltip 是fading tooltip with title and text。

### `SelectMenu(label string; options []string; chosen *int; open *bool; o SelectMenuOptions) ui.Element`

SelectMenu 是button opening a searchable list of choices。

### `SessionTimeout(deadline *time.Time; open *bool; o SessionTimeoutOptions) ui.Element`

SessionTimeout counts down to deadline; it closes itself at zero. 宿主。

### `ShareSheet(title string; link string; targets []ShareTarget; chosen *int; open *bool; o ShareSheetOptions) ui.Element`

ShareSheet 提供targets and a link to copy。

### `SheetStack(titles []string; depth *int; page func(i int); o SheetStackOptions) ui.Element`

SheetStack 堆叠depth sheets, lower ones scaled back。

### `ShortcutSheet(title string; groups []ShortcutGroup; open *bool; o ShortcutSheetOptions) ui.Element`

ShortcutSheet 列出shortcuts by group in a dialog。

### `SlashMenu(label string; field ui.Element; query func() string; commands []MenuItem; chosen *int; open *bool; o SlashMenuOptions) ui.Element`

SlashMenu 弹出icon commands under the caller's field。

### `SpotlightSearch(label string; groups []ResultGroup; chosen *[2]int; open *bool; o SpotlightSearchOptions) ui.Element`

SpotlightSearch 是large centered search with grouped results。

### `StepDialog(title string; steps []string; step *int; open *bool; page func(i int); o StepDialogOptions) ui.Element`

StepDialog 分页through steps; page builds step i。

### `TopSheet(title string; open *bool; o TopSheetOptions; content func()) ui.Element`

TopSheet 是panel dropping from the top。

### `Tour(label string; anchors []ui.Element; steps []TourStep; step *int; open *bool; o TourOptions) ui.Element`

说明：Tour spotlights anchors in turn, a card under each。

### `WhatsNew(title string; features []Feature; page *int; open *bool; o WhatsNewOptions) ui.Element`

WhatsNew 分页through new features in a modal。

## 类型

### `type ActionSheetOptions { Cancel string }`

### `type AlertDialogOptions { Buttons []string (Buttons 列出the actions, left to right; "OK" when empty。); Destructive bool (Destructive 标记the last button in the danger color。); OnChosen func(index int) (OnChosen receives the 索引 点按, 0-based。) }`

### `type BottomSheetOptions { Heights []float32 }`

### `type CoachmarkOptions { GotIt string }`

### `type CommandPaletteOptions { Empty string }`

### `type ConfirmDialogOptions { Cancel, Confirm string; Confirmed func() (Confirmed runs as the confirm button is clicked, before 对话框。) }`

### `type ConfirmPopoverOptions { Question, Yes, No string; OnYes func() (OnYes runs as the user confirms, before the panel closes. 1.0 的 OnClick) }`

### `type DangerDialogOptions { Cancel, Confirm string; Confirmed func() (Confirmed runs as the confirm button is clicked, before 对话框。); Closed func() (Closed runs when 面板 came down, confirmed or not — the cleanup。) }`

### `type DrawerOptions { Close string (Close 是 close button 的文案。) }`

### `type DropOverlayOptions { Text string }`

### `type Emoji { Char, Name string }`

### `type EmojiGroup { Title string; Emoji []Emoji }`

### `type EmojiPickerOptions { Empty string }`

### `type Feature { Icon, Title, Text string }`

### `type FeedbackWidgetOptions { Label, Title, Placeholder, Send string; OnSend func(text string) (OnSend runs as the user sends, with what 字段 holds, before the。) }`

### `type FloatingDialogOptions { Close string; Width float32; MaxHeight float32 }`

### `type FloatingPanelOptions { Height float32 }`

### `type FullscreenModalOptions { Close string (Close 是 close button 的文案。) }`

### `type InspectorOptions { Close string (Close 是 close button 的文案。) }`

### `type LightboxOptions { Back, Forth, Close string }`

### `type LockOverlayOptions { Text, Unlock string }`

### `type MentionMenuOptions { Empty string (Empty 显示when no one matches。) }`

### `type MenuItem { Label, Icon, Keys, Group string; Disabled bool }`

### `type MenuState { open bool }`

### `type MiniPlayerOptions { Play, Pause string }`

### `type ModalOptions { Close string (Close 是 close button 的文案。); Width float32 (Width 是the panel's cap；the theme's when zero。); WidthOf func() float32 (WidthOf 把这一顶宽接成宿主的读数：面板样式跟着它读的信号走，所以拖角缩放); Confirm string (Confirm labels 对话框's action button。); Danger bool (Danger 绘制that button in the danger tone。); Confirmed func() (Confirmed 运行when that button closes the dialog。); Footer func() (Footer 替换the default button row。); KeepOpen bool (KeepOpen holds 对话框 up when a click on the dim would put it。); Closed func() (Closed runs when 面板 came down, by any of the ways down. A。) }`

### `type Notice { Title, Text string; Unread bool }`

### `type NoticeGroup { Title string; Notices []Notice }`

### `type NotificationPanelOptions { Empty string (Empty 显示when there are no notices。) }`

### `type PaywallOptions { Upgrade string; OnUpgrade func() (OnUpgrade runs as the user takes the upgrade. 1.0 的 OnClick 是一个槽位，) }`

### `type PiPBoxOptions { Height float32 }`

### `type PreviewPaneOptions { Empty string }`

### `type PromptDialogOptions { Label, Cancel, Submit string; Submitted func() (Submitted runs when the value landed in 宿主's pointer, on the。); Closed func() (Closed runs when 面板 came down, submitted or not — the same。) }`

### `type Prop { Name, Value string }`

### `type QuickViewOptions { Close string (Close 是 close button 的文案。) }`

### `type RenameDialogOptions { Label, Cancel, Save string; Submitted func() (Submitted runs when the draft landed in 宿主's name, on the。); Closed func() (Closed runs when 面板 came down, submitted or not: a host that。) }`

### `type ResultGroup { Title string; Results []string }`

### `type SelectMenuOptions { Placeholder, Search, Empty string }`

### `type SessionTimeoutOptions { Title, Stay, Leave string; Text string (Text takes the 秒 left。); OnStay, OnLeave func() (OnStay runs as the user stays, OnLeave as they sign out, before 面板。) }`

### `type ShareSheetOptions { Copy, Copied string }`

### `type ShareTarget { Label, Icon string }`

### `type SheetStackOptions { Close string }`

### `type Shortcut { Label string; Keys []string }`

### `type ShortcutGroup { Title string; Shortcuts []Shortcut }`

### `type ShortcutSheetOptions { Close string (Close 是 close button 的文案。) }`

### `type SlashMenuOptions { Empty string (Empty 在无命令匹配时显示。) }`

### `type SpotlightSearchOptions { Empty string }`

### `type StepDialogOptions { Back, Next, Done string; Count string (Count 格式化the step and total。) }`

### `type TopSheetOptions { Close string (Close 是 close button 的文案。) }`

### `type TourOptions { Back, Next, Done string }`

### `type TourStep { Title, Text string }`

### `type WhatsNewOptions { Back, Next, Done string }`

