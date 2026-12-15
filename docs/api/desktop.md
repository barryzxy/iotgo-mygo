# desktop

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `About(app string; o AboutOptions) ui.Element`

About 是一扇应用的「关于」窗口。

### `BatteryItem(level float32; o BatteryItemOptions) ui.Element`

BatteryItem 是菜单栏里的电量格，带着当前电荷。

### `BrightnessHUD(level *ui.Signal[float32]; o BrightnessHUDOptions) ui.Element`

BrightnessHUD shows brightness, fading after a change. level is a signal: the

### `ClockItem(o ClockItemOptions) ui.Element`

ClockItem 是菜单栏里的时钟，每分钟翻一次。

### `ControlCenter(s *Controls; o ControlCenterOptions) ui.Element`

ControlCenter has quick toggles and sliders; cue Toggle.

### `DesktopIcon(name string; mark string; selected *bool; opened *int) ui.Element`

DesktopIcon selects on click; opening bumps opened; cue Open.

### `Dock(apps []DockApp; opened *string) ui.Element`

Dock magnifies under the pointer; clicks report; cue Tap.

### `InspectorPane(sections []InspectorSection) ui.Element`

InspectorPane 是把取值分组折叠起来的面板，开合会上报；提示音是 Toggle。

### `Launcher(apps []LaunchApp; query *string; picked *string; o LauncherOptions) ui.Element`

Launcher 是按查询过滤后的应用网格；提示音是 Select。

### `LockScreen(user string; password *string; check func( string) bool; unlocked *bool; o LockScreenOptions) ui.Element`

LockScreen unlocks when check passes; cue Success.

### `MenuBar(app string; menus []Menu; chosen *string) ui.Element`

MenuBar 是应用的菜单栏；展开会上报；提示音是 Open。

### `NotificationCenter(notes []DesktopNote; o NotificationCenterOptions) ui.Element`

NotificationCenter 按应用列出通知；清空那一下的提示音是 Delete。

### `PermissionPrompt(app string; resource string; access *Access; o PermissionPromptOptions) ui.Element`

PermissionPrompt asks to allow access; cue Tap.

### `Preferences(tabs []PrefTab; picked *int; body func()) ui.Element`

Preferences 是一扇用图标当页签的窗口；提示音是 Select。

### `ProgressWindow(title string; done int; total int; o ProgressWindowOptions) ui.Element`

ProgressWindow 显示一个任务的进度并带取消；提示音是 Tap。

### `SnapLayouts(picked *Snap; o SnapLayoutsOptions) ui.Element`

SnapLayouts 从窗口布局里挑一块区域；提示音是 Select。

### `SourceList(groups []SourceGroup; current *string) ui.Element`

SourceList 是分组后的侧栏列表；提示音是 Select。

### `Spaces(names []string; current *int) ui.Element`

Spaces are workspace dots; the current one widens; cue Select.

### `StatusBar(left []StatusItem; right []StatusItem) ui.Element`

StatusBar 是窗口的状态栏，条目分列左右。

### `TaskManager(procs []Process; o TaskManagerOptions) ui.Element`

TaskManager 按最忙在前列出进程，带 CPU 与内存。

### `TerminalWindow(title string; lines []string; o TerminalWindowOptions) ui.Element`

TerminalWindow 是一扇光标闪烁的终端窗口。

### `TitleTabs(tabs []string; picked *int; o TitleTabsOptions) ui.Element`

TitleTabs are tabs in a title bar; cue Select.

### `TrafficLights(o TrafficLightsOptions) ui.Element`

TrafficLights close, minimize and zoom; cue Tap.

### `TrayMenu(items []TrayItem; chosen *string; o TrayMenuOptions) ui.Element`

TrayMenu 是托盘命令菜单；展开会上报；提示音是 Open。

### `UnifiedToolbar(title string; query *string; o UnifiedToolbarOptions) ui.Element`

UnifiedToolbar has nav, a title and search; cue Tap.

### `UpdatePrompt(app string; version string; notes []string; o UpdatePromptOptions) ui.Element`

UpdatePrompt offers a new version; Install cues Success, Later Tap.

### `VolumeHUD(level *ui.Signal[float32]; o VolumeHUDOptions) ui.Element`

VolumeHUD shows the volume, fading after a change. level is a signal: the

### `WifiItem(networks []Network; current *string; o WifiItemOptions) ui.Element`

WifiItem 是一扇 Wi-Fi 菜单；展开会上报；提示音是 Select。

### `WindowFrame(title string; o WindowFrameOptions; body func()) ui.Element`

WindowFrame 是一扇窗口的壳，标题栏围在正文外。

### `WindowSwitcher(windows []SwitchWindow; current *int; o WindowSwitcherOptions) ui.Element`

WindowSwitcher 是一条 alt-tab 切换条，按下一个轮转；提示音是 Tick。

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

