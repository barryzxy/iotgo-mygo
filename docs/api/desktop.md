# desktop

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `About(c *ui.Context, app string; o AboutOptions)`

About is an app's about window.

### `BatteryItem(c *ui.Context, level float32; o BatteryItemOptions)`

BatteryItem is a menu bar battery with its charge.

### `BrightnessHUD(c *ui.Context, level float32; o BrightnessHUDOptions)`

BrightnessHUD shows brightness, fading after a change.

### `ClockItem(c *ui.Context, o ClockItemOptions)`

ClockItem is a menu bar clock; it turns each minute.

### `ControlCenter(c *ui.Context, s *Controls; o ControlCenterOptions)`

ControlCenter has quick toggles and sliders; cue Toggle.

### `DesktopIcon(c *ui.Context, name string; mark string; selected *bool; opened *int)`

DesktopIcon selects on click; opening bumps opened; cue Open.

### `Dock(c *ui.Context, apps []DockApp; opened *string)`

Dock magnifies under the pointer; clicks report; cue Tap.

### `InspectorPane(c *ui.Context, sections []InspectorSection)`

InspectorPane is folding sections of values; folds report; cue Toggle.

### `Launcher(c *ui.Context, apps []LaunchApp; query *string; picked *string; o LauncherOptions)`

Launcher is an app grid filtered by query; cue Select.

### `LockScreen(c *ui.Context, user string; password *string; check func( string) bool; unlocked *bool; o LockScreenOptions)`

LockScreen unlocks when check passes; cue Success.

### `MenuBar(c *ui.Context, app string; menus []Menu; chosen *string)`

MenuBar is an app menu bar; opening reports; cue Open.

### `NotificationCenter(c *ui.Context, notes []DesktopNote; o NotificationCenterOptions)`

NotificationCenter lists notifications by app; clear cues Delete.

### `PermissionPrompt(c *ui.Context, app string; resource string; access *Access; o PermissionPromptOptions)`

PermissionPrompt asks to allow access; cue Tap.

### `Preferences(c *ui.Context, tabs []PrefTab; picked *int; body func())`

Preferences is a window of icon tabs; cue Select.

### `ProgressWindow(c *ui.Context, title string; done int; total int; o ProgressWindowOptions)`

ProgressWindow shows a task's progress with a cancel; cue Tap.

### `SnapLayouts(c *ui.Context, picked *Snap; o SnapLayoutsOptions)`

SnapLayouts picks an area of a window layout; cue Select.

### `SourceList(c *ui.Context, groups []SourceGroup; current *string)`

SourceList is a grouped sidebar list; cue Select.

### `Spaces(c *ui.Context, names []string; current *int)`

Spaces are workspace dots; the current one widens; cue Select.

### `StatusBar(c *ui.Context, left []StatusItem; right []StatusItem)`

StatusBar is a window's status bar, items left and right.

### `TaskManager(c *ui.Context, procs []Process; o TaskManagerOptions)`

TaskManager lists processes busiest first, with CPU and memory.

### `TerminalWindow(c *ui.Context, title string; lines []string; o TerminalWindowOptions)`

TerminalWindow is a terminal window with a blinking caret.

### `TitleTabs(c *ui.Context, tabs []string; picked *int; o TitleTabsOptions)`

TitleTabs are tabs in a title bar; cue Select.

### `TrafficLights(c *ui.Context, o TrafficLightsOptions)`

TrafficLights close, minimize and zoom; cue Tap.

### `TrayMenu(c *ui.Context, items []TrayItem; chosen *string; o TrayMenuOptions)`

TrayMenu is a tray command menu; opening reports; cue Open.

### `UnifiedToolbar(c *ui.Context, title string; query *string; o UnifiedToolbarOptions)`

UnifiedToolbar has nav, a title and search; cue Tap.

### `UpdatePrompt(c *ui.Context, app string; version string; notes []string; o UpdatePromptOptions)`

UpdatePrompt offers a new version; Install cues Success, Later Tap.

### `VolumeHUD(c *ui.Context, level float32; o VolumeHUDOptions)`

VolumeHUD shows the volume, fading after a change.

### `WifiItem(c *ui.Context, networks []Network; current *string; o WifiItemOptions)`

WifiItem is a Wi-Fi menu; opening reports; cue Select.

### `WindowFrame(c *ui.Context, title string; o WindowFrameOptions; body func())`

WindowFrame is a window with a title bar around body.

### `WindowSwitcher(c *ui.Context, windows []SwitchWindow; current *int; o WindowSwitcherOptions)`

WindowSwitcher is an alt-tab strip; next cycles; cue Tick.

## 类型

### `type AboutOptions { Icon, Version, Format, Copyright, Credits string }`

### `type Access { int }`

### `type BatteryItemOptions { Charging bool; Percent string }`

### `type BrightnessHUDOptions { Label string }`

### `type ClockItemOptions { Format string }`

### `type ControlCenterOptions { Toggles [4]string; Volume, Brightness, On, Off string }`

### `type Controls { Wifi, Bluetooth, Focus, Dark bool; Volume, Brightness float64 }`

### `type DesktopNote { ID, App, Icon, Title, Text string; Time time.Time }`

### `type DockApp { Name, Icon string; Running bool; Badge int }`

### `type InspectorRow { Label, Value string }`

### `type InspectorSection { Title string; Rows []InspectorRow }`

### `type LaunchApp { Name, Icon, Category string }`

### `type LauncherOptions { Placeholder, Empty string }`

### `type LockScreenOptions { Photo *ui.Bitmap; Clock, Date, Password, Unlock, Wrong string; Welcome string }`

### `type Menu { Title string; Items []MenuItem }`

### `type MenuItem { Label, Shortcut string }`

### `type Network { Name string; Bars int; Secure bool }`

### `type NotificationCenterOptions { Title, Clear, Empty, Time string }`

### `type PermissionPromptOptions { Icon, Title, Text, Allow, Deny, Allowed, Denied string }`

### `type PrefTab { Name, Icon string }`

### `type Process { Name, Icon string; CPU float64; Memory int64 }`

### `type ProgressWindowOptions { Detail, Count, Cancel, Done, Icon string }`

### `type Snap { Layout, Zone int }`

### `type SnapLayoutsOptions { Zone string }`

### `type SourceGroup { Title string; Items []SourceItem }`

### `type SourceItem { Name, Icon string; Count int }`

### `type StatusItem { Icon, Text string; Tone int }`

### `type SwitchWindow { App, Title, Icon string }`

### `type TaskManagerOptions { Title, CPU string }`

### `type TerminalWindowOptions { Prompt string }`

### `type TitleTabsOptions { New string }`

### `type TrafficLightsOptions { Close, Minimize, Zoom string }`

### `type TrayItem { Label, Icon, Shortcut string }`

### `type TrayMenuOptions { Label, Icon string }`

### `type UnifiedToolbarOptions { Subtitle, Placeholder, Back, Forward string }`

### `type UpdatePromptOptions { Icon, Title, Version, Install, Later string }`

### `type VolumeHUDOptions { Muted bool; Label string }`

### `type WifiItemOptions { Label, Title, Empty string }`

### `type WindowFrameOptions { Inactive bool }`

### `type WindowSwitcherOptions { Next string }`

## 常量

### `Allowed `

### `Denied `

### `Undecided Access`

