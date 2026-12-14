# overlay

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `ActionSheet(title string; actions []MenuItem; chosen *int; open *bool; o ActionSheetOptions) ui.Element`

ActionSheet 从底部拉起一页动作列表，末尾带 Cancel。

### `AlertDialog(title string; message string; open *bool; o AlertDialogOptions) ui.Element`

AlertDialog 把标题与消息显示在一排动作按钮之上，就像 AppKit 的告警。

### `AnchorMenu(trigger ui.Element; label string; list []MenuItem; chosen *int; open *bool) ui.Element`

AnchorMenu 在调用方自己构建的那颗触发钮下面打开一份菜单列表。

### `BottomSheet(title string; open *bool; snap *int; o BottomSheetOptions; content func()) ui.Element`

BottomSheet 是一扇在窗口内的面板，能在几档吸附高度之间拖动，也能一路拖到关闭。

### `BusyVeil(busy *ui.Signal[bool]; message string; content func()) ui.Element`

BusyVeil 在忙碌期间用一颗转圈和一条消息盖住内容。

### `CalloutPopover(anchor ui.Element; open *bool; tone feedback.Tone; title string; text string) ui.Element`

CalloutPopover 是一顶描着语气色的弹出层。

### `Coachmark(anchor ui.Element; title string; text string; open *bool; o CoachmarkOptions) ui.Element`

Coachmark 在一颗脉动的锚点旁放一条提示。

### `CommandPalette(label string; commands []MenuItem; chosen *int; open *bool; o CommandPaletteOptions) ui.Element`

CommandPalette 由 Cmd+K 打开，并随敲入的字过滤命令。

### `ConfirmDialog(title string; text string; open *bool; o ConfirmDialogOptions) ui.Element`

ConfirmDialog 拿标题、正文、Cancel 与 Confirm 去请用户定夺。

### `ConfirmPopover(anchor ui.Element; open *bool; o ConfirmPopoverOptions) ui.Element`

ConfirmPopover 请用户确认；yes 报的就是那一下 Yes。

### `ContextMenu(label string; target ui.Element; list []MenuItem; chosen *int; open *bool) ui.Element`

ContextMenu 在 target 被右键处打开一份成样式菜单。

### `DangerDialog(title string; text string; open *bool; o DangerDialogOptions) ui.Element`

DangerDialog 用告警色去确认一个破坏性动作。

### `Drawer(title string; open *bool; o DrawerOptions; content func()) ui.Element`

Drawer 是一块从尾边滑进来的侧面板。

### `DropOverlay(files *[]string; o DropOverlayOptions; content func()) ui.Element`

DropOverlay 在文件拖到上面时遮住内容。

### `EmojiPicker(label string; groups []EmojiGroup; chosen *string; o EmojiPickerOptions) ui.Element`

EmojiPicker 是一张按分组排布、可搜索的表情网格。

### `FeedbackWidget(text *string; open *bool; o FeedbackWidgetOptions) ui.Element`

FeedbackWidget 是一颗圆钮，点开一张表单。

### `FloatingDialog(title string; open *bool; at *ui.Point; o FloatingDialogOptions; content func()) ui.Element`

FloatingDialog 是一张带标题的卡片，指针可以把它拖到整页的任何地方。

### `FloatingPanel(title string; at *ui.Point; o FloatingPanelOptions; content func()) ui.Element`

FloatingPanel 可以在任何地方拖动，并在界内弹回来。

### `FullscreenModal(title string; open *bool; o FullscreenModalOptions; content func()) ui.Element`

FullscreenModal 铺满整个窗口并往上滑入。

### `HoverCard(label string; anchor ui.Element; content func()) ui.Element`

HoverCard 在鼠标停在锚点或卡片上时显示一张卡片。

### `InfoPopover(label string; text string; open *bool) ui.Element`

InfoPopover 是一颗 "i" 按钮，点开一段短文本。

### `Inspector(title string; props []Prop; open *bool; o InspectorOptions) ui.Element`

Inspector 是一面属性面板，从右侧滑入。

### `Lightbox(label string; images []*ui.Bitmap; captions []string; at *int; open *bool; o LightboxOptions) ui.Element`

Lightbox 在深色背景上带着左右箭头显示图片。

### `LockOverlay(title string; locked *bool; o LockOverlayOptions; content func()) ui.Element`

LockOverlay 在解锁之前把内容蒙在一块锁定面板下并模糊掉。

### `MentionMenu(label string; field ui.Element; query func() string; people []string; chosen *int; open *bool; o MentionMenuOptions) ui.Element`

MentionMenu 在调用方那颗字段下面弹出与查询绑定匹配的人名。

### `Menu(label string; list []MenuItem; chosen *int; open *bool) ui.Element`

Menu 是一颗按钮，点开一份成样式的条目列表。

### `MiniPlayer(title string; artist string; playing *bool; progress *float32; o MiniPlayerOptions) ui.Element`

MiniPlayer 是一条带进度的悬浮播放条。

### `Modal(title string; open *bool; o ModalOptions; content func()) ui.Element`

Modal 是一顶带标题的对话框，压在蒙层上缩放着入场。

### `NotificationPanel(label string; groups []NoticeGroup; open *bool; o NotificationPanelOptions) ui.Element`

NotificationPanel 是一颗铃铛，点开按组分好的通知。

### `Paywall(title string; text string; o PaywallOptions; content func()) ui.Element`

Paywall 把内容蒙在一张升级卡片下并模糊掉。

### `PiPBox(label string; corner *int; o PiPBoxOptions; content func()) ui.Element`

PiPBox 会被甩进某个拐角，取 0 到 3。

### `PopoverCard(anchor ui.Element; open *bool; content func()) ui.Element`

PopoverCard 是一张带指示箭的卡片，从它的锚点缩放出来。

### `PreviewPane(label string; key *int; o PreviewPaneOptions; content func()) ui.Element`

PreviewPane 显示选中那一项；内容按号交叉淡入。

### `PromptDialog(title string; value *string; open *bool; o PromptDialogOptions) ui.Element`

PromptDialog 索要一行输入；value 只在提交时才变。

### `QuickView(anchor ui.Element; title string; open *bool; o QuickViewOptions; content func()) ui.Element`

QuickView 是一张预览卡片，从它的锚点往上放大。

### `RenameDialog(title string; name *string; open *bool; o RenameDialogOptions) ui.Element`

RenameDialog 编辑一个名字，选中它的词干。

### `RichTooltip(anchor ui.Element; title string; text string) ui.Element`

RichTooltip 是一条带标题与正文的淡入提示。

### `SelectMenu(label string; options []string; chosen *int; open *bool; o SelectMenuOptions) ui.Element`

SelectMenu 是一颗按钮，点开一份可搜索的选项列表。

### `SessionTimeout(deadline *time.Time; open *bool; o SessionTimeoutOptions) ui.Element`

SessionTimeout 往 deadline 倒计时，归零时自己收下来。期限由宿主拿着，而一次

### `ShareSheet(title string; link string; targets []ShareTarget; chosen *int; open *bool; o ShareSheetOptions) ui.Element`

ShareSheet 递上若干目标与一条可复制的链接。

### `SheetStack(titles []string; depth *int; page func(i int); o SheetStackOptions) ui.Element`

SheetStack 叠住 depth 张 sheet，靠下那些缩放往后退。

### `ShortcutSheet(title string; groups []ShortcutGroup; open *bool; o ShortcutSheetOptions) ui.Element`

ShortcutSheet 在一顶对话框里按分组列出快捷键。

### `SlashMenu(label string; field ui.Element; query func() string; commands []MenuItem; chosen *int; open *bool; o SlashMenuOptions) ui.Element`

SlashMenu 在调用方那颗字段下面弹出带图标的命令。

### `SpotlightSearch(label string; groups []ResultGroup; chosen *[2]int; open *bool; o SpotlightSearchOptions) ui.Element`

SpotlightSearch 是一个居中的大搜索框，结果按分组列出。

### `StepDialog(title string; steps []string; step *int; open *bool; page func(i int); o StepDialogOptions) ui.Element`

StepDialog 逐步翻页；page 构建第 i 步。

### `TopSheet(title string; open *bool; o TopSheetOptions; content func()) ui.Element`

TopSheet 是一块从顶部落下来的面板。

### `Tour(label string; anchors []ui.Element; steps []TourStep; step *int; open *bool; o TourOptions) ui.Element`

Tour 逐个把锚点打亮，每个锚点下面放一张卡片。

### `WhatsNew(title string; features []Feature; page *int; open *bool; o WhatsNewOptions) ui.Element`

WhatsNew 在一顶模态里逐页介绍新功能。

## 类型

### `type ActionSheetOptions { Cancel string }`

### `type AlertDialogOptions { Buttons []string (Buttons 从左到右列出这些动作；留空时就是一颗 "OK"。); Destructive bool (Destructive 把最后一颗按钮按告警色标出来。); OnChosen func(index int) (OnChosen 收到被点那一项的下标，从 0 数起。) }`

### `type BottomSheetOptions { Heights []float32 }`

### `type CoachmarkOptions { GotIt string }`

### `type CommandPaletteOptions { Empty string }`

### `type ConfirmDialogOptions { Cancel, Confirm string; Confirmed func() (Confirmed 在用户点下确认那颗钮时运行，跑在对话框收下来之前。) }`

### `type ConfirmPopoverOptions { Question, Yes, No string; OnYes func() (OnYes 在用户确认时运行，跑在面板收下来之前。1.0 的 OnClick) }`

### `type DangerDialogOptions { Cancel, Confirm string; Confirmed func() (Confirmed 在用户点下确认那颗钮时运行，跑在对话框收下来之前。); Closed func() (Closed 在面板落下来时运行，确认与否都跑——它就是那个宿主的清理) }`

### `type DrawerOptions { Close string (Close 是那颗关闭按钮的文案。) }`

### `type DropOverlayOptions { Text string }`

### `type Emoji { Char, Name string }`

### `type EmojiGroup { Title string; Emoji []Emoji }`

### `type EmojiPickerOptions { Empty string }`

### `type Feature { Icon, Title, Text string }`

### `type FeedbackWidgetOptions { Label, Title, Placeholder, Send string; OnSend func(text string) (OnSend 在用户发送时运行，带上字段里存的内容，跑在面板收下来之前。) }`

### `type FloatingDialogOptions { Close string; Width float32; MaxHeight float32 }`

### `type FloatingPanelOptions { Height float32 }`

### `type FullscreenModalOptions { Close string (Close 是那颗关闭按钮的文案。) }`

### `type InspectorOptions { Close string (Close 是那颗关闭按钮的文案。) }`

### `type LightboxOptions { Back, Forth, Close string }`

### `type LockOverlayOptions { Text, Unlock string }`

### `type MentionMenuOptions { Empty string (Empty 在无人匹配时显示。) }`

### `type MenuItem { Label, Icon, Keys, Group string; Disabled bool }`

### `type MenuState { open bool }`

### `type MiniPlayerOptions { Play, Pause string }`

### `type ModalOptions { Close string (Close 是那颗关闭按钮的文案。); Width float32 (Width 是面板的顶宽；给零则按主题的顶宽算。); WidthOf func() float32 (WidthOf 把这一顶宽接成宿主的读数：面板样式跟着它读的信号走，所以拖角缩放); Confirm string (Confirm 给对话框那颗行动按钮标文案。); Danger bool (Danger 用告警色调画那颗按钮。); Confirmed func() (Confirmed 在那颗按钮关掉对话框时运行。); Footer func() (Footer 取代默认的那一排按钮。); KeepOpen bool (KeepOpen 在「点蒙层本该把对话框关掉」时把它留住，一份答案还在敲的表单就要); Closed func() (Closed 在面板落下来时运行，无论它是从哪条路落下来的。把目标与 open 标志并存着) }`

### `type Notice { Title, Text string; Unread bool }`

### `type NoticeGroup { Title string; Notices []Notice }`

### `type NotificationPanelOptions { Empty string (Empty 在一条通知也没有时显示。) }`

### `type PaywallOptions { Upgrade string; OnUpgrade func() (OnUpgrade 在用户拿下升级时运行。1.0 的 OnClick 是一个槽位，) }`

### `type PiPBoxOptions { Height float32 }`

### `type PreviewPaneOptions { Empty string }`

### `type PromptDialogOptions { Label, Cancel, Submit string; Submitted func() (Submitted 在值落进宿主的指针之后运行，只在提交那条路上——); Closed func() (Closed 在面板落下来时运行，提交与否都跑——它也是 RenameDialog 给那种) }`

### `type Prop { Name, Value string }`

### `type QuickViewOptions { Close string (Close 是那颗关闭按钮的文案。) }`

### `type RenameDialogOptions { Label, Cancel, Save string; Submitted func() (Submitted 在草稿落进宿主的 name 之后运行，只在提交那条路上：取消、Escape 与); Closed func() (Closed 在面板落下来时运行，提交与否都跑：把「对话框说的是哪一行」存着的宿主) }`

### `type ResultGroup { Title string; Results []string }`

### `type SelectMenuOptions { Placeholder, Search, Empty string }`

### `type SessionTimeoutOptions { Title, Stay, Leave string; Text string (Text 拿到还剩的秒数。); OnStay, OnLeave func() (OnStay 在用户留下时运行，OnLeave 在用户退出时运行，都跑在面板收下来之前。) }`

### `type ShareSheetOptions { Copy, Copied string }`

### `type ShareTarget { Label, Icon string }`

### `type SheetStackOptions { Close string }`

### `type Shortcut { Label string; Keys []string }`

### `type ShortcutGroup { Title string; Shortcuts []Shortcut }`

### `type ShortcutSheetOptions { Close string (Close 是那颗关闭按钮的文案。) }`

### `type SlashMenuOptions { Empty string (Empty 在无命令匹配时显示。) }`

### `type SpotlightSearchOptions { Empty string }`

### `type StepDialogOptions { Back, Next, Done string; Count string (Count 把当前步与总步数格式化出来。) }`

### `type TopSheetOptions { Close string (Close 是那颗关闭按钮的文案。) }`

### `type TourOptions { Back, Next, Done string }`

### `type TourStep { Title, Text string }`

### `type WhatsNewOptions { Back, Next, Done string }`

