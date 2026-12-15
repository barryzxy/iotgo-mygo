# display

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `AccentCard(content func()) ui.Element`

AccentCard 是一张带强调色边框、会生长进来的卡片。

### `Achievement(name string; iconName string; unlocked func() bool) ui.Element`

Achievement shows an icon, name and unlock shine.

### `Activity(actor string; action string; object string; when string) ui.Element`

Activity shows actor, action, object and time fading in.

### `Avatar(name string; image *ui.Bitmap) ui.Element`

Avatar 是一个圆形的图片或首字母。

### `AvatarGroup(names []string; o AvatarGroupOptions) ui.Element`

AvatarGroup overlaps avatars and spreads them on hover.

### `AvatarStatus(name string; image *ui.Bitmap; status PresenceStatus) ui.Element`

AvatarStatus adds an animated presence dot to an avatar.

### `Badge(text string; o BadgeOptions) ui.Element`

Badge 是一枚小号的语义胶囊，会弹进来。

### `Checklist(items []ChecklistItem) ui.Element`

Checklist fades rows in and grows their checks.

### `Chip(label string; avatar *ui.Bitmap) ui.Element`

Chip 是一枚带头像与文字的胶囊，悬停时抬起。

### `Comparison(before func() float64; after func() float64) ui.Element`

Comparison shows before and after values with an arrow.

### `CountBadge(count func() int; content func()) ui.Element`

CountBadge shows a rolling count over a child's corner.

### `CountdownTo(target time.Time) ui.Element`

CountdownTo 是距某个时刻还剩的天、时、分、秒。

### `Counter(target func() int) ui.Element`

Counter 是一个大号数字，会数到它的目标值。

### `Delta(value func() float64) ui.Element`

Delta 是一个带符号的增减，按涨跌染色。

### `DescriptionList(items []KeyValuePair) ui.Element`

DescriptionList fades in key and value rows with dividers.

### `DotBadge(o DotBadgeOptions; content func()) ui.Element`

DotBadge pops a dot over a child's corner.

### `Feature(iconName string; title string; text string) ui.Element`

Feature 是一格图标盒配标题与说明，会升进来。

### `Figure(image *ui.Bitmap; caption string) ui.Element`

Figure 是一张带图注的图，会淡入。

### `IDCard(name string; image *ui.Bitmap; fields []KeyValuePair) ui.Element`

IDCard pairs an avatar and name with field rows.

### `IconBox(name string; o IconBoxOptions) ui.Element`

IconBox 是一枚图标，放在染色的圆角方格里。

### `IconView(name string; o IconViewOptions) ui.Element`

IconView shows a Lucide icon with swapping content.

### `Indicator(color s.Color) ui.Element`

Indicator 是一颗带颜色的圆点，颜色变化时补间过去。

### `InfoCard(title string; body string; footer func()) ui.Element`

InfoCard 是一张带标题、正文与页脚三个槽的卡片。

### `KPI(label string; value float64; delta float64) ui.Element`

KPI pairs a big number with a sliding trend arrow.

### `KeyValue(key string; value func() string) ui.Element`

KeyValue 是一对键与值；值交叉淡入。

### `Legend(items []LegendItem) ui.Element`

Legend fades in swatches with labels.

### `Level(level int; progress func() float64; o LevelOptions) ui.Element`

Level pairs a level number with a progress bar.

### `ListItem(title string; subtitle string; o ListItemOptions; trailing func()) ui.Element`

ListItem 是一行图标、文字与尾部槽。

### `LiveClock() ui.Element`

LiveClock 是当前时间，秒在走。

### `Locale(label func() string) ui.Element`

Locale 是一枚语言胶囊，换语言时交叉淡入。

### `Logo(mark string; wordmark string) ui.Element`

Logo 是图符加字标；图符会转进来。

### `MediaCard(title string; body string; image *ui.Bitmap) ui.Element`

MediaCard 是一张卡片，顶部的图悬停时放大。

### `Metric(value func() float64; unit string) ui.Element`

Metric 是一个会滚动的数值，单位由调用方给。

### `OrSeparator(label string) ui.Element`

OrSeparator puts a label between two growing lines.

### `Persona(name string; role string; image *ui.Bitmap) ui.Element`

Persona 是头像、姓名与职务，会淡入。

### `Picture(image *ui.Bitmap; o PictureOptions) ui.Element`

Picture 是一张圆角图片，按 Fit 摆放并淡入。

### `Placeholder(label string; w float32; h float32) ui.Element`

Placeholder 是一个虚线框，虚线的颜色会动。

### `Presence(status func() PresenceStatus; label func() string) ui.Element`

Presence 是一枚状态圆点加调用方给的文字。

### `Price(current func() float64; old func() float64; currency string) ui.Element`

Price shows a current price and an old struck price.

### `RemovableTag(text string; visible func() bool; onRemove func()) ui.Element`

RemovableTag 是一枚标签，点叉号就把它收掉。

### `Ribbon(label string; content func()) ui.Element`

Ribbon slides a corner label over its content.

### `Score(value func() float64; o ScoreOptions) ui.Element`

Score 画一圈数字环，指到它的数值。

### `Stars(rating float64; o StarsOptions) ui.Element`

Stars 是一个只读评分，认半星，逐颗错开填。

### `Stat(label string; value func() float64) ui.Element`

Stat 是一行哑色文字压着一个会滚动的数值。

### `StatCard(label string; value func() float64; delta float64) ui.Element`

StatCard pairs a rolling value with a delta.

### `StatusBadge(text string; live func() bool) ui.Element`

StatusBadge 是一枚带状态圆点与文字的胶囊。

### `StepList(steps []string; current int) ui.Element`

StepList shows done, current and next steps read-only.

### `Streak(days func() int) ui.Element`

Streak 是一簇闪动的火苗，挨着一个会滚动的天数。

### `Swatch(color s.Color) ui.Element`

Swatch 是一块色样，带着它的十六进制值。

### `Tag(text string; o TagOptions) ui.Element`

Tag 是一枚圆角标签，会淡入。

### `Thumbnail(image *ui.Bitmap; iconName string) ui.Element`

Thumbnail 是一张小图，取不到图时退成一枚图标。

### `Timeline(events []string) ui.Element`

Timeline staggers vertical events with dots and a line.

### `Version(version func() string) ui.Element`

Version 是一枚版本胶囊，换版本时交叉淡入。

### `Watermark(text string; content func()) ui.Element`

Watermark tiles faint text over its content.

### `Weather(condition func() WeatherCondition; temperature func() float64; unit string) ui.Element`

Weather 是一枚天气图标加温度。

## 类型

### `type AvatarGroupOptions { Max int (Max 是排到几个头像之后改显示「+N」。) }`

### `type BadgeOptions { Variant BadgeVariant (Variant chooses the badge color.); Icon string (Icon 是文字前那枚图标的 kebab 名。) }`

### `type BadgeVariant { int }`

### `type ChecklistItem { Label string; Done bool }`

### `type DotBadgeOptions { Color s.Color (Color 是圆点的颜色，零值取 Accent。) }`

### `type IconBoxOptions { Color s.Color (Color tints the box and icon; zero is Accent.) }`

### `type IconViewOptions { Size float32 (Size 是图标的边长（DIP），零值取 16。) }`

### `type KeyValuePair { Key, Value string }`

### `type LegendItem { Label string; Color s.Color }`

### `type LevelOptions { Label string (Label precedes the level number.) }`

### `type ListItemOptions { Icon string (Icon leads the row; Clickable gives it a tap cue.); Clickable bool }`

### `type PictureOptions { Fit ui.Fit (Fit 是 Contain、Cover 或 FillBox 三选一。) }`

### `type PresenceStatus { int }`

### `type ScoreOptions { Max float64 (Max 是整环对应的分值，零值取 100。) }`

### `type StarsOptions { Max int (Max 是评分的满档，零值取五。) }`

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

