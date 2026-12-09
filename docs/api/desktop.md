# desktop

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `About(app string; o AboutOptions) ui.Element`

About is an app's about window.

### `BatteryItem(level float32; o BatteryItemOptions) ui.Element`

BatteryItem is a menu bar battery with its charge.

### `BrightnessHUD(level *ui.Signal[float32]; o BrightnessHUDOptions) ui.Element`

BrightnessHUD shows brightness, fading after a change. level is a signal: the

### `ClockItem(o ClockItemOptions) ui.Element`

ClockItem is a menu bar clock; it turns each minute.

### `ControlCenter(s *Controls; o ControlCenterOptions) ui.Element`

ControlCenter has quick toggles and sliders; cue Toggle.

### `DesktopIcon(name string; mark string; selected *bool; opened *int) ui.Element`

DesktopIcon selects on click; opening bumps opened; cue Open.

### `Dock(apps []DockApp; opened *string) ui.Element`

Dock magnifies under the pointer; clicks report; cue Tap.

### `InspectorPane(sections []InspectorSection) ui.Element`

InspectorPane is folding sections of values; folds report; cue Toggle.

### `Launcher(apps []LaunchApp; query *string; picked *string; o LauncherOptions) ui.Element`

Launcher is an app grid filtered by query; cue Select.

### `LockScreen(user string; password *string; check func( string) bool; unlocked *bool; o LockScreenOptions) ui.Element`

LockScreen unlocks when check passes; cue Success.

### `MenuBar(app string; menus []Menu; chosen *string) ui.Element`

MenuBar is an app menu bar; opening reports; cue Open.

### `NotificationCenter(notes []DesktopNote; o NotificationCenterOptions) ui.Element`

NotificationCenter lists notifications by app; clear cues Delete.

### `PermissionPrompt(app string; resource string; access *Access; o PermissionPromptOptions) ui.Element`

PermissionPrompt asks to allow access; cue Tap.

### `Preferences(tabs []PrefTab; picked *int; body func()) ui.Element`

Preferences is a window of icon tabs; cue Select.

### `ProgressWindow(title string; done int; total int; o ProgressWindowOptions) ui.Element`

ProgressWindow shows a task's progress with a cancel; cue Tap.

### `SnapLayouts(picked *Snap; o SnapLayoutsOptions) ui.Element`

SnapLayouts picks an area of a window layout; cue Select.

### `SourceList(groups []SourceGroup; current *string) ui.Element`

SourceList is a grouped sidebar list; cue Select.

### `Spaces(names []string; current *int) ui.Element`

Spaces are workspace dots; the current one widens; cue Select.

### `StatusBar(left []StatusItem; right []StatusItem) ui.Element`

StatusBar is a window's status bar, items left and right.

### `TaskManager(procs []Process; o TaskManagerOptions) ui.Element`

TaskManager lists processes busiest first, with CPU and memory.

### `TerminalWindow(title string; lines []string; o TerminalWindowOptions) ui.Element`

TerminalWindow is a terminal window with a blinking caret.

### `TitleTabs(tabs []string; picked *int; o TitleTabsOptions) ui.Element`

TitleTabs are tabs in a title bar; cue Select.

### `TrafficLights(o TrafficLightsOptions) ui.Element`

TrafficLights close, minimize and zoom; cue Tap.

### `TrayMenu(items []TrayItem; chosen *string; o TrayMenuOptions) ui.Element`

TrayMenu is a tray command menu; opening reports; cue Open.

### `UnifiedToolbar(title string; query *string; o UnifiedToolbarOptions) ui.Element`

UnifiedToolbar has nav, a title and search; cue Tap.

### `UpdatePrompt(app string; version string; notes []string; o UpdatePromptOptions) ui.Element`

UpdatePrompt offers a new version; Install cues Success, Later Tap.

### `VolumeHUD(level *ui.Signal[float32]; o VolumeHUDOptions) ui.Element`

VolumeHUD shows the volume, fading after a change. level is a signal: the

### `WifiItem(networks []Network; current *string; o WifiItemOptions) ui.Element`

WifiItem is a Wi-Fi menu; opening reports; cue Select.

### `WindowFrame(title string; o WindowFrameOptions; body func()) ui.Element`

WindowFrame is a window with a title bar around body.

### `WindowSwitcher(windows []SwitchWindow; current *int; o WindowSwitcherOptions) ui.Element`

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

