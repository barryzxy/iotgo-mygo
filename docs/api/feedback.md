# feedback

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Alert(tone Tone; title string; body string) ui.Element`

Alert is a tinted message box that slides in.

### `AnnouncementBar(messages []string; o AnnouncementBarOptions) ui.Element`

AnnouncementBar slides messages up in turn.

### `Attention(on func() bool; content func()) ui.Element`

Attention pulses a ring around its content while on.

### `Banner(message string; action string; open *ui.Signal[bool]; o BannerOptions) ui.Element`

Banner is a full-width bar that slides down.

### `BarsLoader(label string) ui.Element`

BarsLoader is equalizer bars rising and falling.

### `Battery(label string; level float64; charging bool) ui.Element`

Battery fills to a level; charging pulses a bolt.

### `Beacon(label string; tip string) ui.Element`

Beacon is a pulsing hotspot; a click opens its tip.

### `BlocksLoader(label string) ui.Element`

BlocksLoader is a three by three grid whose cells dip from corner to corner,

### `Busy(busy func() bool; working string; done string) ui.Element`

Busy is a spinner and text fading to done.

### `Callout(tone Tone; title string; content func()) ui.Element`

Callout is a tinted box whose left border grows in.

### `ConnectionStatus(state func() Connection; o ConnectionStatusOptions) ui.Element`

ConnectionStatus is a colored dot and text; reconnecting pulses.

### `DismissibleAlert(tone Tone; title string; body string; open *ui.Signal[bool]; o DismissibleAlertOptions) ui.Element`

DismissibleAlert is a closable alert that collapses out.

### `DotsLoader(label string) ui.Element`

DotsLoader is three dots bouncing in turn.

### `EmptyState(glyph string; title string; text string; action string) ui.Element`

EmptyState is icon, title, text and action rising in.

### `ErrorList(errors []FormError; o ErrorListOptions) ui.Element`

ErrorList lists field errors; a click focuses the field.

### `ErrorState(message string; o ErrorStateOptions) ui.Element`

ErrorState is a shaking error icon, message and Retry.

### `FieldError(message string) ui.Element`

FieldError is error text that shakes in; empty shows nothing.

### `Gauge(label string; value func() float64; lo float64; hi float64; o GaugeOptions) ui.Element`

Gauge is a half circle whose needle springs.

### `Hint(text string) ui.Element`

Hint is muted help text with an info icon.

### `IndeterminateBar(label string) ui.Element`

IndeterminateBar is a segment sliding along a track.

### `InlineMessage(tone Tone; text string) ui.Element`

InlineMessage is tone icon and text fading in.

### `LevelMeter(label string; level func() float64) ui.Element`

LevelMeter is audio-style level bars whose peak falls back.

### `LiveDot(o LiveDotOptions) ui.Element`

LiveDot is a pulsing red dot beside "LIVE".

### `LoadingVeil(loading func() bool; o LoadingVeilOptions; content func()) ui.Element`

LoadingVeil dims its content under a spinner while loading.

### `Maintenance(o MaintenanceOptions) ui.Element`

Maintenance is a rocking tools icon and a message.

### `Meter(label string; value float64; lo float64; hi float64; o MeterOptions) ui.Element`

Meter is a level bar for a reading within lo..hi, coloured by thresholds: it is

### `MorphLoader(label string) ui.Element`

MorphLoader is a solid tile that turns while its corners round from a square

### `NotFound(o NotFoundOptions) ui.Element`

NotFound is a code, message and home action rising in.

### `Notice(glyph string; title string; body string) ui.Element`

Notice is a centered message that scales in.

### `OfflineState(o OfflineStateOptions) ui.Element`

OfflineState is a pulsing offline icon, message and Retry.

### `OrbitLoader(label string) ui.Element`

OrbitLoader is a dot orbiting a ring.

### `PixelLoader(label string) ui.Element`

PixelLoader is a disc of tiny pixels rippling outward from the centre.

### `Progress(label string; value func() float64) ui.Element`

Progress is a bar whose fill eases to the value.

### `ProgressRing(label string; value func() float64; o ProgressRingOptions) ui.Element`

ProgressRing is a circle whose arc draws to the value.

### `PulseLoader(label string) ui.Element`

PulseLoader is a circle sending rings outward.

### `QuotaBar(label string; used func() float64; limit float64; o QuotaBarOptions) ui.Element`

QuotaBar is used of a limit; Warning past 80%.

### `RetryIn(at time.Time; o RetryInOptions) ui.Element`

RetryIn counts down whole seconds, then enables Retry.

### `SaveStatus(saving func() bool; o SaveStatusOptions) ui.Element`

SaveStatus cross-fades a saving spinner to a saved check.

### `SegmentProgress(label string; n int; done func() int) ui.Element`

SegmentProgress is n segments filling in order.

### `ServiceStatus(services []Service; o ServiceStatusOptions) ui.Element`

ServiceStatus is service rows with status dots and uptime.

### `Signal(label string; strength func() int) ui.Element`

Signal is four rising bars, strength 0 to 4.

### `Skeleton() ui.Element`

Skeleton is a placeholder block with a moving sheen.

### `SkeletonCard() ui.Element`

SkeletonCard is a sheen image block, title and lines.

### `SkeletonList(rows int) ui.Element`

SkeletonList is rows of a sheen avatar and two lines.

### `SkeletonText(lines int) ui.Element`

SkeletonText is n sheen lines, the last one shorter.

### `Snackbar(message string; action string; open *ui.Signal[bool]) ui.Element`

Snackbar is a dark action bar that slides up.

### `Spinner(label string; o SpinnerOptions) ui.Element`

Spinner is an arc turning around a faint ring.

### `StepCount(step func() int; total int; o StepCountOptions) ui.Element`

StepCount is "Step 2 of 5" over a filling bar.

### `StorageBar(label string; parts []StoragePart; total float64; o StorageBarOptions) ui.Element`

StorageBar is a usage bar of growing parts, with legend.

### `Strength(label string; score func() int; o StrengthOptions) ui.Element`

Strength is password strength 0 to 4: bars, word.

### `StripedProgress(label string; value func() float64) ui.Element`

StripedProgress is a bar whose fill carries moving stripes.

### `SuccessState(title string; text string; action string) ui.Element`

SuccessState is a drawing check, title and action.

### `SyncStatus(state func() SyncState; o SyncStatusOptions) ui.Element`

SyncStatus is a sync icon and text; syncing spins.

### `TimeLeftBar(label string; ends time.Time; total time.Duration) ui.Element`

TimeLeftBar is a bar draining until ends, total long.

### `ToastCard(tone Tone; title string; body string; o ToastCardOptions) ui.Element`

ToastCard is one toast: icon, title, body, action and close.

### `Toaster(o ToasterOptions) ui.Element`

Toaster styles window toasts; Type picks info, success, warning, error.

### `UndoToast(message string; open *ui.Signal[bool]; o UndoToastOptions) ui.Element`

UndoToast is a toast with Undo and a countdown ring.

### `UnlockToast(title string; text string; open *ui.Signal[bool]) ui.Element`

UnlockToast is an achievement toast with a shine passing once.

### `UploadProgress(uploads func() []Upload) ui.Element`

UploadProgress is file rows with bars that come and go.

## 类型

### `type AnnouncementBarOptions { Every time.Duration (Every is how long each message shows; 4 s.) }`

### `type BannerOptions { Tone Tone (Tone colors the bar; ToneInfo when zero.); Close string (Close names the close button; "Dismiss" when empty.) }`

### `type Connection { uint8 }`

### `type ConnectionStatusOptions { Online, Reconnecting, Offline string }`

### `type DismissibleAlertOptions { Close string (Close names the close button; "Dismiss" when empty.) }`

### `type ErrorListOptions { Title string (Title heads the list; "Fix these fields" when empty.) }`

### `type ErrorStateOptions { Title string (Title heads it; "Something went wrong" when empty.); Retry string (Retry labels the button; "Retry" when empty.) }`

### `type FormError { Message string; Field ui.Element }`

### `type GaugeOptions { Format string (Format writes the value; "%.0f" when empty.) }`

### `type LiveDotOptions { Text string (Text follows the dot; "LIVE" when empty.) }`

### `type LoadingVeilOptions { Label string (Label names the spinner; "Loading" when empty.); Lines int (Lines shows this many sheen lines instead of a spinner.); Avatar bool (Avatar leads each skeleton row with a round block.); Fill bool (Fill lets the skeleton's and the content's own box take the height the veil) }`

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

### `type StoragePart { Name string; Size float64; Color s.Color }`

### `type StrengthOptions { Words [4]string (Words name scores 1 to 4; Weak to Strong.) }`

### `type SyncState { uint8 }`

### `type SyncStatusOptions { Synced, Syncing, Failed string }`

### `type ToastCardOptions { Action string (Action labels an optional action button.); Close string (Close names the close button; "Close" when empty.) }`

### `type ToastPlacement { uint8 }`

### `type ToasterOptions { Close string (Close names each close button; "Close" when empty.); Placement func() ToastPlacement (Placement is the window edge the stack hugs; nil is bottom right.); Inset float32 (Inset clears a floating header the stack would sit under.) }`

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

