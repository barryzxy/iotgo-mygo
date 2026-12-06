# feedback

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Alert(c *ui.Context, tone Tone; title string; body string)`

Alert is a tinted message box that slides in.

### `AnnouncementBar(c *ui.Context, messages []string; o AnnouncementBarOptions)`

AnnouncementBar slides messages up in turn; Changed marks rotations.

### `Attention(c *ui.Context, on bool; content func())`

Attention pulses a ring around its content while on.

### `Banner(c *ui.Context, message string; action string; open *bool; o BannerOptions)`

Banner is a full-width bar that slides down.

### `BarsLoader(c *ui.Context, label string)`

BarsLoader is equalizer bars rising and falling.

### `Battery(c *ui.Context, label string; level float64; charging bool)`

Battery fills to a level; charging pulses a bolt.

### `Beacon(c *ui.Context, label string; tip string)`

Beacon is a pulsing hotspot; a click opens its tip.

### `BlocksLoader(c *ui.Context, label string)`

BlocksLoader is a three by three grid whose cells dip from corner to corner,

### `Busy(c *ui.Context, busy bool; working string; done string)`

Busy is a spinner and text fading to done.

### `Callout(c *ui.Context, tone Tone; title string; content func())`

Callout is a tinted box whose left border grows in.

### `ConnectionStatus(c *ui.Context, state Connection; o ConnectionStatusOptions)`

ConnectionStatus is a colored dot and text; reconnecting pulses.

### `DismissibleAlert(c *ui.Context, tone Tone; title string; body string; open *bool; o DismissibleAlertOptions)`

DismissibleAlert is a closable alert that collapses out.

### `DotsLoader(c *ui.Context, label string)`

DotsLoader is three dots bouncing in turn.

### `EmptyState(c *ui.Context, glyph string; title string; text string; action string)`

EmptyState is icon, title, text and action rising in.

### `ErrorList(c *ui.Context, errors []FormError; o ErrorListOptions)`

ErrorList lists field errors; a click focuses the field.

### `ErrorState(c *ui.Context, message string; o ErrorStateOptions)`

ErrorState is a shaking error icon, message and Retry.

### `FieldError(c *ui.Context, message string)`

FieldError is error text that shakes in; empty shows nothing.

### `Gauge(c *ui.Context, label string; value float64; lo float64; hi float64; o GaugeOptions)`

Gauge is a half circle whose needle springs.

### `Hint(c *ui.Context, text string)`

Hint is muted help text with an info icon.

### `IndeterminateBar(c *ui.Context, label string)`

IndeterminateBar is a segment sliding along a track.

### `InlineMessage(c *ui.Context, tone Tone; text string)`

InlineMessage is tone icon and text fading in.

### `LevelMeter(c *ui.Context, label string; level float64)`

LevelMeter is audio-style level bars whose peak falls back.

### `LiveDot(c *ui.Context, o LiveDotOptions)`

LiveDot is a pulsing red dot beside "LIVE".

### `LoadingVeil(c *ui.Context, loading bool; o LoadingVeilOptions; content func())`

LoadingVeil dims its content under a spinner while loading.

### `Maintenance(c *ui.Context, o MaintenanceOptions)`

Maintenance is a rocking tools icon and a message.

### `Meter(c *ui.Context, label string; value float64; lo float64; hi float64; o MeterOptions)`

Meter is a level bar for a reading within lo..hi, coloured by thresholds: it is

### `MorphLoader(c *ui.Context, label string)`

MorphLoader is a solid tile that turns while its corners round from a square

### `NotFound(c *ui.Context, o NotFoundOptions)`

NotFound is a code, message and home action rising in.

### `Notice(c *ui.Context, glyph string; title string; body string)`

Notice is a centered message that scales in.

### `OfflineState(c *ui.Context, o OfflineStateOptions)`

OfflineState is a pulsing offline icon, message and Retry.

### `OrbitLoader(c *ui.Context, label string)`

OrbitLoader is a dot orbiting a ring.

### `PixelLoader(c *ui.Context, label string)`

PixelLoader is a disc of tiny pixels rippling outward from the centre.

### `Progress(c *ui.Context, label string; value float64)`

Progress is a bar whose fill eases to the value.

### `ProgressRing(c *ui.Context, label string; value float64; o ProgressRingOptions)`

ProgressRing is a circle whose arc draws to the value.

### `PulseLoader(c *ui.Context, label string)`

PulseLoader is a circle sending rings outward.

### `QuotaBar(c *ui.Context, label string; used float64; limit float64; o QuotaBarOptions)`

QuotaBar is used of a limit; Warning past 80%.

### `RetryIn(c *ui.Context, at time.Time; o RetryInOptions)`

RetryIn counts down whole seconds, then enables Retry.

### `SaveStatus(c *ui.Context, saving bool; o SaveStatusOptions)`

SaveStatus cross-fades a saving spinner to a saved check.

### `SegmentProgress(c *ui.Context, label string; n int; done int)`

SegmentProgress is n segments filling in order.

### `ServiceStatus(c *ui.Context, services []Service; o ServiceStatusOptions)`

ServiceStatus is service rows with status dots and uptime.

### `Signal(c *ui.Context, label string; strength int)`

Signal is four rising bars, strength 0 to 4.

### `Skeleton(c *ui.Context, )`

Skeleton is a placeholder block with a moving sheen.

### `SkeletonCard(c *ui.Context, )`

SkeletonCard is a sheen image block, title and lines.

### `SkeletonList(c *ui.Context, rows int)`

SkeletonList is rows of a sheen avatar and two lines.

### `SkeletonText(c *ui.Context, lines int)`

SkeletonText is n sheen lines, the last one shorter.

### `Snackbar(c *ui.Context, message string; action string; open *bool)`

Snackbar is a dark action bar that slides up.

### `Spinner(c *ui.Context, label string; o SpinnerOptions)`

Spinner is an arc turning around a faint ring.

### `StepCount(c *ui.Context, step int; total int; o StepCountOptions)`

StepCount is "Step 2 of 5" over a filling bar.

### `StorageBar(c *ui.Context, label string; parts []StoragePart; total float64; o StorageBarOptions)`

StorageBar is a usage bar of growing parts, with legend.

### `Strength(c *ui.Context, label string; score int; o StrengthOptions)`

Strength is password strength 0 to 4: bars, word.

### `StripedProgress(c *ui.Context, label string; value float64)`

StripedProgress is a bar whose fill carries moving stripes.

### `SuccessState(c *ui.Context, title string; text string; action string)`

SuccessState is a drawing check, title and action.

### `SyncStatus(c *ui.Context, state SyncState; o SyncStatusOptions)`

SyncStatus is a sync icon and text; syncing spins.

### `TimeLeftBar(c *ui.Context, label string; ends time.Time; total time.Duration)`

TimeLeftBar is a bar draining until ends, total long.

### `ToastCard(c *ui.Context, tone Tone; title string; body string; o ToastCardOptions)`

ToastCard is one toast: icon, title, body, action and close.

### `Toaster(c *ui.Context, o ToasterOptions)`

Toaster styles window toasts; Type picks info, success, warning, error.

### `UndoToast(c *ui.Context, message string; open *bool; o UndoToastOptions)`

UndoToast is a toast with Undo and a countdown ring.

### `UnlockToast(c *ui.Context, title string; text string; open *bool)`

UnlockToast is an achievement toast with a shine passing once.

### `UploadProgress(c *ui.Context, uploads []Upload)`

UploadProgress is file rows with bars that come and go.

## 类型

### `type AnnouncementBarOptions { Every time.Duration (Every is how long each message shows; 4 s.) }`

### `type BannerOptions { Tone Tone (Tone colors the bar; ToneInfo when zero.); Close string (Close names the close button; "Dismiss" when empty.) }`

### `type Connection { uint8 }`

### `type ConnectionStatusOptions { Online, Reconnecting, Offline string }`

### `type DismissibleAlertOptions { Close string (Close names the close button; "Dismiss" when empty.) }`

### `type ErrorListOptions { Title string (Title heads the list; "Fix these fields" when empty.) }`

### `type ErrorStateOptions { Title string (Title heads it; "Something went wrong" when empty.); Retry string (Retry labels the button; "Retry" when empty.) }`

### `type FormError { Message string; Field *ui.Handle }`

### `type GaugeOptions { Format string (Format writes the value; "%.0f" when empty.) }`

### `type LiveDotOptions { Text string (Text follows the dot; "LIVE" when empty.) }`

### `type LoadingVeilOptions { Label string (Label names the spinner; "Loading" when empty.); Lines int (Lines shows this many sheen lines instead of a spinner.); Avatar bool (Avatar leads each skeleton row with a round block.) }`

### `type MaintenanceOptions { Title, Text string }`

### `type MeterOptions { Warning float64 (Warning is the value from which the bar reads caution; zero leaves it unused.); Critical float64 (Critical is the value from which the bar reads danger; zero leaves it unused.) }`

### `type NotFoundOptions { Code, Title, Text, Home string (Code, Title, Text and Home default to English 404 copy.) }`

### `type OfflineStateOptions { Title, Text, Retry string }`

### `type ProgressRingOptions { Format string (Format writes the percent; "%.0f%%" when empty.) }`

### `type QuotaBarOptions { Format string (Format writes used and limit; "%.0f of %.0f" when empty.) }`

### `type RetryInOptions { Wait string (Wait writes seconds left; "Retry in %d s".); Retry string (Retry labels the enabled button; "Retry" when empty.) }`

### `type SaveStatusOptions { Saving, Saved string }`

### `type Service { Name string; State ServiceState; Uptime float64 }`

### `type ServiceState { uint8 }`

### `type ServiceStatusOptions { States [3]string (States name the three states; English when zero.); Uptime string (Uptime writes the uptime percent; "%.2f%%" when empty.) }`

### `type SpinSize { uint8 }`

### `type SpinnerOptions { Size SpinSize (Size picks small, medium or large; medium when zero.) }`

### `type StepCountOptions { Format string (Format writes step and total; "Step %d of %d".) }`

### `type StorageBarOptions { Format string (Format writes each part's size; "%.0f GB" when empty.) }`

### `type StoragePart { Name string; Size float64; Color ui.Color }`

### `type StrengthOptions { Words [4]string (Words name scores 1 to 4; Weak to Strong.) }`

### `type SyncState { uint8 }`

### `type SyncStatusOptions { Synced, Syncing, Failed string }`

### `type ToastCardOptions { Action string (Action labels an optional action button.); Close string (Close names the close button; "Close" when empty.) }`

### `type ToastPlacement { uint8 }`

### `type ToasterOptions { Close string (Close names each close button; "Close" when empty.); Placement ToastPlacement (Placement is the window edge the stack hugs.); Inset float32 (Inset clears a floating header the stack would sit under.) }`

### `type Tone { uint8 }`

### `type UndoToastOptions { Undo string (Undo labels the button; "Undo" when empty.); Close string (Close names the close button; "Close" when empty.); For time.Duration (For is how long it shows; 5 s when zero.) }`

### `type Upload { Name string; Progress float64 }`

## 常量

### `Degraded `

### `Down `

### `Offline `

### `Online Connection`

### `Operational ServiceState`

### `Reconnecting `

### `SpinLarge `

### `SpinMedium SpinSize`

### `SpinSmall `

### `SyncFailed `

### `Synced SyncState`

### `Syncing `

### `ToastBottom ToastPlacement`

### `ToastLeft `

### `ToastRight `

### `ToastTop `

### `ToneDanger `

### `ToneInfo Tone`

### `ToneSuccess `

### `ToneWarning `

