# display

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `AccentCard(content func()) ui.Element`

AccentCard is a card with an accent border growing in.

### `Achievement(name string; iconName string; unlocked func() bool) ui.Element`

Achievement shows an icon, name and unlock shine.

### `Activity(actor string; action string; object string; when string) ui.Element`

Activity shows actor, action, object and time fading in.

### `Avatar(name string; image *ui.Bitmap) ui.Element`

Avatar is an image or initials in a circle.

### `AvatarGroup(names []string; o AvatarGroupOptions) ui.Element`

AvatarGroup overlaps avatars and spreads them on hover.

### `AvatarStatus(name string; image *ui.Bitmap; status PresenceStatus) ui.Element`

AvatarStatus adds an animated presence dot to an avatar.

### `Badge(text string; o BadgeOptions) ui.Element`

Badge is a small semantic pill popping in.

### `Checklist(items []ChecklistItem) ui.Element`

Checklist fades rows in and grows their checks.

### `Chip(label string; avatar *ui.Bitmap) ui.Element`

Chip is an avatar and text pill lifting on hover.

### `Comparison(before func() float64; after func() float64) ui.Element`

Comparison shows before and after values with an arrow.

### `CountBadge(count func() int; content func()) ui.Element`

CountBadge shows a rolling count over a child's corner.

### `CountdownTo(target time.Time) ui.Element`

CountdownTo is days, hours, minutes and seconds to a time.

### `Counter(target func() int) ui.Element`

Counter is a big number counting toward its target.

### `Delta(value func() float64) ui.Element`

Delta is a signed change colored up or down.

### `DescriptionList(items []KeyValuePair) ui.Element`

DescriptionList fades in key and value rows with dividers.

### `DotBadge(o DotBadgeOptions; content func()) ui.Element`

DotBadge pops a dot over a child's corner.

### `Feature(iconName string; title string; text string) ui.Element`

Feature is an icon box, title and text rising in.

### `Figure(image *ui.Bitmap; caption string) ui.Element`

Figure is an image with a caption fading in.

### `IDCard(name string; image *ui.Bitmap; fields []KeyValuePair) ui.Element`

IDCard pairs an avatar and name with field rows.

### `IconBox(name string; o IconBoxOptions) ui.Element`

IconBox is an icon in a tinted rounded square.

### `IconView(name string; o IconViewOptions) ui.Element`

IconView shows a Lucide icon with swapping content.

### `Indicator(color s.Color) ui.Element`

### `InfoCard(title string; body string; footer func()) ui.Element`

InfoCard is a card with title, body and footer slots.

### `KPI(label string; value float64; delta float64) ui.Element`

KPI pairs a big number with a sliding trend arrow.

### `KeyValue(key string; value func() string) ui.Element`

KeyValue is one key and value pair; value cross-fades.

### `Legend(items []LegendItem) ui.Element`

Legend fades in swatches with labels.

### `Level(level int; progress func() float64; o LevelOptions) ui.Element`

Level pairs a level number with a progress bar.

### `ListItem(title string; subtitle string; o ListItemOptions; trailing func()) ui.Element`

ListItem is an icon, text and trailing slot row.

### `LiveClock() ui.Element`

LiveClock is the current time with seconds ticking.

### `Locale(label func() string) ui.Element`

Locale is a language pill cross-fading on change.

### `Logo(mark string; wordmark string) ui.Element`

Logo is a mark and wordmark; the mark turns in.

### `MediaCard(title string; body string; image *ui.Bitmap) ui.Element`

MediaCard is a card whose top image zooms on hover.

### `Metric(value func() float64; unit string) ui.Element`

Metric is a rolling value with a caller's unit.

### `OrSeparator(label string) ui.Element`

OrSeparator puts a label between two growing lines.

### `Persona(name string; role string; image *ui.Bitmap) ui.Element`

Persona is an avatar, name and role fading in.

### `Picture(image *ui.Bitmap; o PictureOptions) ui.Element`

Picture is a rounded fading image with Fit.

### `Placeholder(label string; w float32; h float32) ui.Element`

Placeholder is a dashed box whose dash color animates.

### `Presence(status func() PresenceStatus; label func() string) ui.Element`

Presence is a status dot and caller's label.

### `Price(current func() float64; old func() float64; currency string) ui.Element`

Price shows a current price and an old struck price.

### `RemovableTag(text string; visible func() bool; onRemove func()) ui.Element`

RemovableTag is a tag whose cross collapses it out.

### `Ribbon(label string; content func()) ui.Element`

Ribbon slides a corner label over its content.

### `Score(value func() float64; o ScoreOptions) ui.Element`

Score draws a number ring to its value.

### `Stars(rating float64; o StarsOptions) ui.Element`

Stars is a read-only rating with halves and staggered fills.

### `Stat(label string; value func() float64) ui.Element`

Stat is a muted label over a rolling value.

### `StatCard(label string; value func() float64; delta float64) ui.Element`

StatCard pairs a rolling value with a delta.

### `StatusBadge(text string; live func() bool) ui.Element`

StatusBadge is a pill with a status dot and text.

### `StepList(steps []string; current int) ui.Element`

StepList shows done, current and next steps read-only.

### `Streak(days func() int) ui.Element`

Streak is a flickering flame beside a rolling day count.

### `Swatch(color s.Color) ui.Element`

Swatch is a color sample with its hex value.

### `Tag(text string; o TagOptions) ui.Element`

Tag is a rounded label fading in.

### `Thumbnail(image *ui.Bitmap; iconName string) ui.Element`

Thumbnail is a small image with an icon fallback.

### `Timeline(events []string) ui.Element`

Timeline staggers vertical events with dots and a line.

### `Version(version func() string) ui.Element`

Version is a version pill cross-fading on change.

### `Watermark(text string; content func()) ui.Element`

Watermark tiles faint text over its content.

### `Weather(condition func() WeatherCondition; temperature func() float64; unit string) ui.Element`

Weather is a condition icon and temperature.

## 类型

### `type AvatarGroupOptions { Max int (Max is how many avatars show before "+N".) }`

### `type BadgeOptions { Variant BadgeVariant (Variant chooses the badge color.); Icon string (Icon is a kebab icon name before the text.) }`

### `type BadgeVariant { int }`

### `type ChecklistItem { Label string; Done bool }`

### `type DotBadgeOptions { Color s.Color (Color is the dot color; zero is Accent.) }`

### `type IconBoxOptions { Color s.Color (Color tints the box and icon; zero is Accent.) }`

### `type IconViewOptions { Size float32 (Size is the icon's edge in DIPs; zero is 16.) }`

### `type KeyValuePair { Key, Value string }`

### `type LegendItem { Label string; Color s.Color }`

### `type LevelOptions { Label string (Label precedes the level number.) }`

### `type ListItemOptions { Icon string (Icon leads the row; Clickable gives it a tap cue.); Clickable bool }`

### `type PictureOptions { Fit ui.Fit (Fit is Contain, Cover or FillBox.) }`

### `type PresenceStatus { int }`

### `type ScoreOptions { Max float64 (Max is the full ring; zero is 100.) }`

### `type StarsOptions { Max int (Max is the rating scale; zero is five.) }`

### `type TagOptions { Icon string (Icon names an optional leading Lucide icon.) }`

### `type WeatherCondition { int }`

## 常量

### `BadgeAccent `

### `BadgeDanger `

### `BadgeNeutral BadgeVariant`

### `BadgeSuccess `

### `BadgeWarning `

### `PresenceAway `

### `PresenceBusy `

### `PresenceOffline PresenceStatus`

### `PresenceOnline `

### `WeatherCloudy `

### `WeatherRainy `

### `WeatherSnowy `

### `WeatherSunny WeatherCondition`

