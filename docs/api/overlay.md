# overlay

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `ActionSheet(c *ui.Context, title string; actions []MenuItem; chosen *int; open *bool; o ActionSheetOptions)`

ActionSheet is a bottom list of actions with Cancel.

### `AlertDialog(c *ui.Context, title string; message string; open *bool; o AlertDialogOptions)`

AlertDialog shows a title and message over action buttons, like

### `AnchorMenu(c *ui.Context, trigger ui.Element; label string; list []MenuItem; chosen *int; open *bool)`

AnchorMenu opens a menu list under a trigger the caller built.

```go
trigger := button.Button(c, "Device", button.ButtonOptions{Variant: button.ButtonQuiet})
menu := []overlay.MenuItem{{Label: "Export", Icon: "download"}, {Label: "Wipe", Icon: "trash", Disabled: true}}
overlay.AnchorMenu(c, trigger, "Device", menu, &a.picked, &a.open)
```

### `BottomSheet(c *ui.Context, title string; open *bool; snap *int; o BottomSheetOptions; content func())`

BottomSheet is dragged between snap heights, or down to close.

### `BusyVeil(c *ui.Context, busy bool; message string; content func())`

BusyVeil covers content with a spinner and message while busy.

### `CalloutPopover(c *ui.Context, anchor ui.Element; open *bool; tone feedback.Tone; title string; text string)`

CalloutPopover is a popover edged in a tone.

### `Coachmark(c *ui.Context, anchor ui.Element; title string; text string; open *bool; o CoachmarkOptions)`

Coachmark is one tip at a pulsing anchor.

### `CommandPalette(c *ui.Context, label string; commands []MenuItem; chosen *int; open *bool; o CommandPaletteOptions)`

CommandPalette opens on Cmd+K and filters commands as typed.

### `ConfirmDialog(c *ui.Context, title string; text string; open *bool; o ConfirmDialogOptions)`

ConfirmDialog asks with a title, text, Cancel and Confirm.

### `ConfirmPopover(c *ui.Context, anchor ui.Element; open *bool; o ConfirmPopoverOptions)`

ConfirmPopover asks to confirm; yes reports Yes.

### `ContextMenu(c *ui.Context, label string; target ui.Element; list []MenuItem; chosen *int; open *bool)`

ContextMenu opens a styled menu where target is right-clicked.

### `DangerDialog(c *ui.Context, title string; text string; open *bool; o DangerDialogOptions)`

DangerDialog confirms a destructive action in the danger color.

### `Drawer(c *ui.Context, title string; open *bool; o DrawerOptions; content func())`

Drawer is a side panel sliding in from the end.

### `DropOverlay(c *ui.Context, files *[]string; o DropOverlayOptions; content func())`

DropOverlay veils content while files drag over it.

### `EmojiPicker(c *ui.Context, label string; groups []EmojiGroup; chosen *string; o EmojiPickerOptions)`

EmojiPicker is a searchable grid of emoji by group.

### `FeedbackWidget(c *ui.Context, text *string; open *bool; o FeedbackWidgetOptions)`

FeedbackWidget is a round button opening a form.

### `FloatingDialog(c *ui.Context, title string; open *bool; at *ui.Point; o FloatingDialogOptions; content func())`

FloatingDialog is a titled card the pointer can drag anywhere over the page.

### `FloatingPanel(c *ui.Context, title string; at *ui.Point; o FloatingPanelOptions; content func())`

FloatingPanel drags anywhere and springs back inside.

### `FullscreenModal(c *ui.Context, title string; open *bool; o FullscreenModalOptions; content func())`

FullscreenModal fills the window and slides up.

### `HoverCard(c *ui.Context, label string; anchor ui.Element; content func())`

HoverCard shows a card while anchor or card is hovered.

### `InfoPopover(c *ui.Context, label string; text string; open *bool)`

InfoPopover is an "i" button opening a short text.

### `Inspector(c *ui.Context, title string; props []Prop; open *bool; o InspectorOptions)`

Inspector is a right panel of properties; it slides in.

### `Lightbox(c *ui.Context, label string; images []*ui.Bitmap; captions []string; at *int; open *bool; o LightboxOptions)`

Lightbox shows images over a dark backdrop with arrows.

### `LockOverlay(c *ui.Context, title string; locked *bool; o LockOverlayOptions; content func())`

LockOverlay blurs content under a locked panel until unlocked.

### `MentionMenu(c *ui.Context, label string; field ui.Element; query string; people []string; chosen *int; open *bool; o MentionMenuOptions)`

MentionMenu pops people matching query under the caller's field.

### `Menu(c *ui.Context, label string; list []MenuItem; chosen *int; open *bool)`

Menu is a button opening a styled list of items.

### `MiniPlayer(c *ui.Context, title string; artist string; playing *bool; progress float32; o MiniPlayerOptions)`

MiniPlayer is a floating play bar with progress.

### `Modal(c *ui.Context, title string; open *bool; o ModalOptions; content func())`

Modal is a titled dialog scaling in over a dim.

### `NotificationPanel(c *ui.Context, label string; groups []NoticeGroup; open *bool; o NotificationPanelOptions)`

NotificationPanel is a bell opening grouped notices.

### `Paywall(c *ui.Context, title string; text string; o PaywallOptions; content func())`

Paywall blurs content under an upgrade card.

### `PiPBox(c *ui.Context, label string; corner *int; o PiPBoxOptions; content func())`

PiPBox is thrown to a corner, 0 to 3.

### `PopoverCard(c *ui.Context, anchor ui.Element; open *bool; content func())`

PopoverCard is an arrowed card scaling from its anchor.

### `PreviewPane(c *ui.Context, label string; key int; o PreviewPaneOptions; content func())`

PreviewPane shows the selected item; content cross-fades by key.

### `PromptDialog(c *ui.Context, title string; value *string; open *bool; o PromptDialogOptions)`

PromptDialog asks for one line; value changes only on submit.

### `QuickView(c *ui.Context, anchor ui.Element; title string; open *bool; o QuickViewOptions; content func())`

QuickView is a preview card scaling up over its anchor.

### `RenameDialog(c *ui.Context, title string; name *string; open *bool; o RenameDialogOptions)`

RenameDialog edits a name, its stem selected.

### `RichTooltip(c *ui.Context, anchor ui.Element; title string; text string)`

RichTooltip is a fading tooltip with title and text.

### `SelectMenu(c *ui.Context, label string; options []string; chosen *int; open *bool; o SelectMenuOptions)`

SelectMenu is a button opening a searchable list of choices.

### `SessionTimeout(c *ui.Context, deadline time.Time; open *bool; o SessionTimeoutOptions)`

SessionTimeout counts down to deadline; it closes itself at zero.

### `ShareSheet(c *ui.Context, title string; link string; targets []ShareTarget; chosen *int; open *bool; o ShareSheetOptions)`

ShareSheet offers targets and a link to copy.

### `SheetStack(c *ui.Context, titles []string; depth *int; page func(i int); o SheetStackOptions)`

SheetStack stacks depth sheets, lower ones scaled back.

### `ShortcutSheet(c *ui.Context, title string; groups []ShortcutGroup; open *bool; o ShortcutSheetOptions)`

ShortcutSheet lists shortcuts by group in a dialog.

### `SlashMenu(c *ui.Context, label string; field ui.Element; query string; commands []MenuItem; chosen *int; open *bool; o SlashMenuOptions)`

SlashMenu pops icon commands under the caller's field.

### `SpotlightSearch(c *ui.Context, label string; groups []ResultGroup; chosen *[2]int; open *bool; o SpotlightSearchOptions)`

SpotlightSearch is a large centered search with grouped results.

### `StepDialog(c *ui.Context, title string; steps []string; step *int; open *bool; page func(i int); o StepDialogOptions)`

StepDialog pages through steps; page builds step i.

### `TopSheet(c *ui.Context, title string; open *bool; o TopSheetOptions; content func())`

TopSheet is a panel dropping from the top.

### `Tour(c *ui.Context, label string; anchors []ui.Element; steps []TourStep; step *int; open *bool; o TourOptions)`

Tour spotlights anchors in turn, a card under each.

### `WhatsNew(c *ui.Context, title string; features []Feature; page *int; open *bool; o WhatsNewOptions)`

WhatsNew pages through new features in a modal.

## 类型

### `type ActionSheetOptions { Cancel string }`

### `type AlertDialogOptions { Buttons []string (Buttons lists the actions, left to right; "OK" when empty.); Destructive bool (Destructive marks the last button in the danger color.); OnChosen func(index int) (OnChosen receives the index tapped, 0-based.) }`

### `type BottomSheetOptions { Heights []float32 (Heights are snap heights, rising; nil gives two.) }`

### `type CoachmarkOptions { GotIt string (GotIt names the dismiss button.) }`

### `type CommandPaletteOptions { Empty string (Empty shows when no command matches.) }`

### `type ConfirmDialogOptions { Cancel, Confirm string }`

### `type ConfirmPopoverOptions { Question, Yes, No string }`

### `type DangerDialogOptions { Cancel, Confirm string }`

### `type DrawerOptions { Close string (Close names the close button.) }`

### `type DropOverlayOptions { Text string (Text shows on the veil.) }`

### `type Emoji { Char, Name string }`

### `type EmojiGroup { Title string; Emoji []Emoji }`

### `type EmojiPickerOptions { Empty string (Empty shows when search finds nothing.) }`

### `type Feature { Icon, Title, Text string }`

### `type FeedbackWidgetOptions { Label, Title, Placeholder, Send string }`

### `type FloatingDialogOptions { Close string (Close names the close button.); Width float32 (Width is the panel width; the theme's cap when zero.); MaxHeight float32 (MaxHeight caps the body; the theme's when zero.) }`

### `type FloatingPanelOptions { Height float32 (Height is the area's height; zero gives the default.) }`

### `type FullscreenModalOptions { Close string (Close names the close button.) }`

### `type InspectorOptions { Close string (Close names the close button.) }`

### `type LightboxOptions { Back, Forth, Close string }`

### `type LockOverlayOptions { Text, Unlock string }`

### `type MentionMenuOptions { Empty string (Empty shows when no one matches.) }`

### `type MenuItem { Label, Icon, Keys, Group string; Disabled bool }`

### `type MiniPlayerOptions { Play, Pause string }`

### `type ModalOptions { Close string (Close names the close button.); Width float32 (Width is the panel's cap; the theme's when zero.); Confirm string (Confirm labels the dialog's action button.); Danger bool (Danger paints that button in the danger tone.); Confirmed func() (Confirmed runs when that button closes the dialog.); Footer func() (Footer replaces the default button row.); KeepOpen bool (KeepOpen holds the dialog up when a click on the dim would put it) }`

### `type Notice { Title, Text string; Unread bool }`

### `type NoticeGroup { Title string; Notices []Notice }`

### `type NotificationPanelOptions { Empty string (Empty shows when there are no notices.) }`

### `type PaywallOptions { Upgrade string }`

### `type PiPBoxOptions { Height float32 (Height is the area's height; zero gives the default.) }`

### `type PreviewPaneOptions { Empty string (Empty shows while nothing is selected.) }`

### `type PromptDialogOptions { Label, Cancel, Submit string }`

### `type Prop { Name, Value string }`

### `type QuickViewOptions { Close string (Close names the close button.) }`

### `type RenameDialogOptions { Label, Cancel, Save string }`

### `type ResultGroup { Title string; Results []string }`

### `type SelectMenuOptions { Placeholder, Search, Empty string (Placeholder shows while nothing is chosen; Empty when nothing matches.) }`

### `type SessionTimeoutOptions { Title, Stay, Leave string; Text string (Text takes the seconds left.) }`

### `type ShareSheetOptions { Copy, Copied string }`

### `type ShareTarget { Label, Icon string }`

### `type SheetStackOptions { Close string (Close names each sheet's close button.) }`

### `type Shortcut { Label string; Keys []string }`

### `type ShortcutGroup { Title string; Shortcuts []Shortcut }`

### `type ShortcutSheetOptions { Close string (Close names the close button.) }`

### `type SlashMenuOptions { Empty string (Empty shows when no command matches.) }`

### `type SpotlightSearchOptions { Empty string (Empty shows when nothing matches.) }`

### `type StepDialogOptions { Back, Next, Done string; Count string (Count formats the step and total.) }`

### `type TopSheetOptions { Close string (Close names the close button.) }`

### `type TourOptions { Back, Next, Done string }`

### `type TourStep { Title, Text string }`

### `type WhatsNewOptions { Back, Next, Done string }`

