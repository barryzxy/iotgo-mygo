# display

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `AccentCard(c *ui.Context, content func())`

AccentCard is a card with an accent border growing in.

### `Achievement(c *ui.Context, name string; iconName string; unlocked bool)`

Achievement shows an icon, name and unlock shine.

### `Activity(c *ui.Context, actor string; action string; object string; when string)`

Activity shows actor, action, object and time fading in.

### `Avatar(c *ui.Context, name string; image *ui.Bitmap)`

Avatar is an image or initials in a circle.

### `AvatarGroup(c *ui.Context, names []string; o AvatarGroupOptions)`

AvatarGroup overlaps avatars and spreads them on hover.

### `AvatarStatus(c *ui.Context, name string; image *ui.Bitmap; status PresenceStatus)`

AvatarStatus adds an animated presence dot to an avatar.

### `Badge(c *ui.Context, text string; o BadgeOptions)`

Badge is a small semantic pill popping in.

### `Checklist(c *ui.Context, items []ChecklistItem)`

Checklist fades rows in and grows their checks.

### `Chip(c *ui.Context, label string; avatar *ui.Bitmap)`

Chip is an avatar and text pill lifting on hover.

### `Comparison(c *ui.Context, before float64; after float64)`

Comparison shows before and after values with an arrow.

### `CountBadge(c *ui.Context, count int; content func())`

CountBadge shows a rolling count over a child's corner.

### `CountdownTo(c *ui.Context, target time.Time)`

CountdownTo is days, hours, minutes and seconds to a time.

### `Counter(c *ui.Context, target int)`

Counter is a big number counting toward its target.

### `Delta(c *ui.Context, value float64)`

Delta is a signed change colored up or down.

### `DescriptionList(c *ui.Context, items []KeyValuePair)`

DescriptionList fades in key and value rows with dividers.

### `DotBadge(c *ui.Context, o DotBadgeOptions; content func())`

DotBadge pops a dot over a child's corner.

### `Feature(c *ui.Context, iconName string; title string; text string)`

Feature is an icon box, title and text rising in.

### `Figure(c *ui.Context, image *ui.Bitmap; caption string)`

Figure is an image with a caption fading in.

### `IDCard(c *ui.Context, name string; image *ui.Bitmap; fields []KeyValuePair)`

IDCard pairs an avatar and name with field rows.

### `IconBox(c *ui.Context, name string; o IconBoxOptions)`

IconBox is an icon in a tinted rounded square.

### `IconView(c *ui.Context, name string; o IconViewOptions)`

IconView shows a Lucide icon with swapping content.

### `Indicator(c *ui.Context, color ui.Color)`

Indicator is a colored dot animating to new states.

### `InfoCard(c *ui.Context, title string; body string; footer func())`

InfoCard is a card with title, body and footer slots.

### `KPI(c *ui.Context, label string; value float64; delta float64)`

KPI pairs a big number with a sliding trend arrow.

### `KeyValue(c *ui.Context, key string; value string)`

KeyValue is one key and value pair; value cross-fades.

### `Legend(c *ui.Context, items []LegendItem)`

Legend fades in swatches with labels.

### `Level(c *ui.Context, level int; progress float64; o LevelOptions)`

Level pairs a level number with a progress bar.

### `ListItem(c *ui.Context, title string; subtitle string; o ListItemOptions; trailing func())`

ListItem is an icon, text and trailing slot row.

### `LiveClock(c *ui.Context, )`

LiveClock is the current time with seconds ticking.

### `Locale(c *ui.Context, label string)`

Locale is a language pill cross-fading on change.

### `Logo(c *ui.Context, mark string; wordmark string)`

Logo is a mark and wordmark; the mark turns in.

### `MediaCard(c *ui.Context, title string; body string; image *ui.Bitmap)`

MediaCard is a card whose top image zooms on hover.

### `Metric(c *ui.Context, value float64; unit string)`

Metric is a rolling value with a caller's unit.

### `OrSeparator(c *ui.Context, label string)`

OrSeparator puts a label between two growing lines.

### `Persona(c *ui.Context, name string; role string; image *ui.Bitmap)`

Persona is an avatar, name and role fading in.

### `Picture(c *ui.Context, image *ui.Bitmap; o PictureOptions)`

Picture is a rounded fading image with Fit.

### `Placeholder(c *ui.Context, label string; w float32; h float32)`

Placeholder is a dashed box whose dash color animates.

### `Presence(c *ui.Context, status PresenceStatus; label string)`

Presence is a status dot and caller's label.

### `Price(c *ui.Context, current float64; old float64; currency string)`

Price shows a current price and an old struck price.

### `RemovableTag(c *ui.Context, text string; visible *bool)`

RemovableTag is a tag whose cross collapses it out.

### `Ribbon(c *ui.Context, label string; content func())`

Ribbon slides a corner label over its content.

### `Score(c *ui.Context, value float64; o ScoreOptions)`

Score draws a number ring to its value.

### `Stars(c *ui.Context, rating float64; o StarsOptions)`

Stars is a read-only rating with halves and staggered fills.

### `Stat(c *ui.Context, label string; value float64)`

Stat is a muted label over a rolling value.

### `StatCard(c *ui.Context, label string; value float64; delta float64)`

StatCard pairs a rolling value with a delta.

### `StatusBadge(c *ui.Context, text string; live bool)`

StatusBadge is a pill with a status dot and text.

### `StepList(c *ui.Context, steps []string; current int)`

StepList shows done, current and next steps read-only.

### `Streak(c *ui.Context, days int)`

Streak is a flickering flame beside a rolling day count.

### `Swatch(c *ui.Context, color ui.Color)`

Swatch is a color sample with its hex value.

### `Tag(c *ui.Context, text string; o TagOptions)`

Tag is a rounded label fading in.

### `Thumbnail(c *ui.Context, image *ui.Bitmap; iconName string)`

Thumbnail is a small image with an icon fallback.

### `Timeline(c *ui.Context, events []string)`

Timeline staggers vertical events with dots and a line.

### `Version(c *ui.Context, version string)`

Version is a version pill cross-fading on change.

### `Watermark(c *ui.Context, text string; content func())`

Watermark tiles faint text over its content.

### `Weather(c *ui.Context, condition WeatherCondition; temperature float64; unit string)`

Weather is a condition icon and temperature.

## 类型

### `type AvatarGroupOptions { Max int (Max is how many avatars show before "+N".) }`

### `type BadgeOptions { Variant BadgeVariant (Variant chooses the badge color.); Icon string (Icon is a kebab icon name before the text.) }`

### `type BadgeVariant { int }`

### `type ChecklistItem { Label string; Done bool }`

### `type DotBadgeOptions { Color ui.Color (Color is the dot color; zero is Accent.) }`

### `type IconBoxOptions { Color ui.Color (Color tints the box and icon; zero is Accent.) }`

### `type IconViewOptions { Size float32 (Size is the icon's edge in DIPs; zero is 16.) }`

### `type KeyValuePair { Key, Value string }`

### `type LegendItem { Label string; Color ui.Color }`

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

