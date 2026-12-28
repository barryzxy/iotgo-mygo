# choice

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Cascade(label string; items []TreeItem; path *[]string) ui.Element`

Cascade is sliding columns that drill down a tree.

### `Check(label string; checked *bool) ui.Element`

Check is a check box whose mark draws in.

### `CheckCard(title string; body string; checked *bool) ui.Element`

CheckCard is a selectable card with animated border and check.

### `CheckboxGroup(labels []string; selected *[]string; o CheckboxGroupOptions) ui.Element`

CheckboxGroup is checks under a parent that goes mixed.

### `ChipChoice(label string; options []string; selected *string) ui.Element`

ChipChoice is one choice among pill chips.

### `ChoiceMatrix(rows []string; columns []string; selected *[]int) ui.Element`

ChoiceMatrix is radio rows across shared columns; -1 unanswered.

### `ColorChoice(label string; swatches []Swatch; selected *int) ui.Element`

ColorChoice is swatch radios; the chosen one rings.

### `DayToggles(label string; days *[7]bool; o DayTogglesOptions) ui.Element`

DayToggles is weekday letters, each toggled on or off.

### `Dropdown(label string; options []string; selected *string) ui.Element`

Dropdown is a select whose popup scales in.

### `EmojiRating(label string; value *int; o EmojiRatingOptions) ui.Element`

EmojiRating is five faces; the chosen face grows.

### `FilterChips(label string; options []string; selected *[]string) ui.Element`

FilterChips is chips choosing several, with a rolling count.

### `GroupedDropdown(label string; groups []DropdownGroup; selected *string) ui.Element`

GroupedDropdown is a select whose options sit under section titles.

### `IconSegments(label string; items []SegmentItem; selected *int) ui.Element`

IconSegments is icon-only segments named by their labels.

### `IconToggle(label string; offIcon string; onIcon string; on *bool) ui.Element`

IconToggle is a pressable icon that swaps when toggled.

### `ImageChoice(label string; items []ImageItem; selected *int) ui.Element`

ImageChoice is picture tiles; the chosen one rings.

### `Knob(label string; value *float64; lo float64; hi float64; o KnobOptions) ui.Element`

Knob is a dial dragged or keyed; its arc fills.

### `LabeledSwitch(label string; on *bool; o LabeledSwitchOptions) ui.Element`

LabeledSwitch is a switch whose inner text cross-fades.

### `Likert(statement string; value *int; o LikertOptions) ui.Element`

Likert is a disagree to agree scale; -1 is unanswered.

### `Listbox(label string; options []string; selected *string) ui.Element`

Listbox is an inline list choosing one; its highlight slides.

### `LockToggle(label string; unlocked *bool) ui.Element`

LockToggle is a lock whose shackle lifts as it opens.

### `MultiDropdown(label string; options []string; selected *[]string) ui.Element`

MultiDropdown is a select of checks with a count.

### `MuteToggle(label string; muted *bool) ui.Element`

MuteToggle is a speaker that mutes and unmutes.

### `NPS(label string; score *int; o NPSOptions) ui.Element`

NPS is a 0 to 10 scale; -1 is unanswered.

### `Option(label string; value string; selected *ui.Signal[string]) ui.Element`

Option is a radio whose dot scales in.

### `OptionCard(title string; body string; value string; selected *string) ui.Element`

OptionCard is a radio card with an animated border.

### `OptionTiles(label string; tiles []Tile; selected *[]string) ui.Element`

OptionTiles is icon tiles choosing several; checks pop in.

### `PickN(label string; options []string; n int; selected *[]string; o PickNOptions) ui.Element`

PickN is chips limited to n; extra choices shake.

### `PlanChoice(label string; plans []Plan; selected *string) ui.Element`

PlanChoice is plan radio cards with prices.

### `RadioGroup(label string; options []string; selected *string; o RadioGroupOptions) ui.Element`

RadioGroup is radios in a row or column.

### `RangeSlider(label string; low *float64; high *float64; lo float64; hi float64; step float64; o RangeSliderOptions) ui.Element`

RangeSlider is two knobs with rolling values above.

### `Ranking(label string; items *[]string) ui.Element`

Ranking is rows dragged or Alt-arrowed into order.

### `Rating(label string; value *int; o RatingOptions) ui.Element`

Rating is StarRating under MyGo's native name; both stay in sync.

### `SearchDropdown(label string; options []string; selected *string; o SearchDropdownOptions) ui.Element`

SearchDropdown is a select whose popup filters as you type.

### `Segmented(label string; labels []string; selected *int) ui.Element`

Segmented is Segments under MyGo's native name; both stay in sync.

### `Segments(label string; labels []string; selected *int) ui.Element`

Segments is a segmented control whose thumb slides.

### `Select[T comparable](label string; o SelectOptions[T]) ui.Element`

Select picks one item of any comparable value.

### `SizeChoice(label string; sizes []string; unavailable []string; selected *string) ui.Element`

SizeChoice is size boxes; unavailable ones are struck through.

### `Slider(label string; value *float64; lo float64; hi float64; o SliderOptions) ui.Element`

Slider is ValueSlider under MyGo's native name; both stay in sync.

### `SlotPicker(label string; slots []string; taken []string; selected *string) ui.Element`

SlotPicker is time slot chips; taken ones dim.

### `StarRating(label string; value *int; o StarRatingOptions) ui.Element`

StarRating is previewing stars; the chosen star bounces.

### `StepSlider(label string; value *float64; lo float64; hi float64; step float64; o StepSliderOptions) ui.Element`

StepSlider is a stepped slider with tick marks and labels.

### `Stepper(label string; value *float64; lo float64; hi float64; step float64; o StepperOptions) ui.Element`

Stepper is minus and plus around a rolling value.

### `Switch(label string; on *bool) ui.Element`

Switch is a pill toggle whose knob springs.

### `SwitchOnly(label string; on *bool) ui.Element`

SwitchOnly is a bare switch track with an accessibility label but no visible text.

### `Thumbs(label string; value *int; o ThumbsOptions) ui.Element`

Thumbs is votes of -1, 0 or 1; thumbs bounce.

### `ToggleRow(title string; description string; on *bool) ui.Element`

ToggleRow is a setting row with title, description and switch.

### `ToggleSet(label string; items []string; selected *[]string) ui.Element`

ToggleSet is joined toggles choosing several.

### `Transfer(left *[]string; right *[]string; o TransferOptions) ui.Element`

Transfer is two lists whose items fly across when clicked.

### `TreeDropdown(label string; items []TreeItem; selected *string; o TreeDropdownOptions) ui.Element`

TreeDropdown is a select of nested items that expand.

### `TriCheck(label string; state *TriState) ui.Element`

TriCheck is a check whose mark morphs to a dash.

### `ValueSlider(label string; value *float64; lo float64; hi float64; o ValueSliderOptions) ui.Element`

ValueSlider is a slider whose value bubble follows the knob.

### `VerticalSlider(label string; value *float64; lo float64; hi float64; o VerticalSliderOptions) ui.Element`

VerticalSlider is a slider rising from lo at the bottom.

### `VisibilityToggle(label string; visible *bool) ui.Element`

VisibilityToggle is an eye that opens and closes.

### `Wheel(label string; items []string; selected *int) ui.Element`

Wheel is a snapping picker wheel that ticks per row.

### `YesNo(label string; value *int; o YesNoOptions) ui.Element`

YesNo is joined buttons; -1 unanswered, 0 no, 1 yes.

## 类型

### `type CheckboxGroupOptions { AllLabel string }`

### `type DayTogglesOptions { Letters, Names [7]string (Letters show and Names name the days, Sunday first.) }`

### `type DropdownGroup { Title string; Options []string }`

### `type EmojiRatingOptions { Labels [5]string (Labels name the faces; Terrible to Great when zero.) }`

### `type ImageItem { Label string; Image ui.ImageSource }`

### `type KnobOptions { Step float64 (Step is one detent; a hundredth of the range.); Format string (Format writes the value; "%.0f" when empty.) }`

### `type LabeledSwitchOptions { On, Off string (On and Off show inside the track; "On", "Off".) }`

### `type LikertOptions { Labels []string }`

### `type NPSOptions { Low, High string }`

### `type PickNOptions { Refused func() (Refused runs when a choice past n is refused.) }`

### `type Plan { Name, Price, Period, Note string }`

### `type RadioGroupOptions { Row bool }`

### `type RangeSliderOptions { Format string (Format writes both values; "%.0f" when empty.) }`

### `type RatingOptions { StarRatingOptions }`

### `type SearchDropdownOptions { Placeholder string (Placeholder fills the empty filter; "Search" when empty.); Empty string (Empty shows when nothing matches; "No results" when empty.) }`

### `type SegmentItem { Label, Icon string }`

### `type SelectOptions { Items []T (Items are the choices, never repeated.); Text func( T) string (Text names an item; needed beyond strings.); Selected *T (Selected holds the choice.); Width float32 (Width pins the trigger in a growing row.); Search bool (Search filters options as you type.); Placeholder string (Placeholder fills the empty filter; "Search" when empty.); Empty string (Empty shows when nothing matches; "No results" when empty.); Open *ui.Signal[bool] (Open is where the popup's open state lives. Left nil the select keeps); Ident string (Ident names the select to its window. With one, a popup the operator); Changed func( T) (Changed runs after a new choice.) }`

### `type SliderOptions { ValueSliderOptions }`

### `type StarRatingOptions { Max int (Max is the number of stars; 5 when zero.) }`

### `type StepSliderOptions { Labels []string (Labels name each tick; the values when empty.) }`

### `type StepperOptions { Format string (Format writes the value; "%.0f" when empty.); Decrease, Increase string (Decrease and Increase format the button names; "Decrease %s".) }`

### `type Swatch { Name string; Color style.Color }`

### `type ThumbsOptions { Up, Down string (Up and Down name the buttons; "Helpful", "Not helpful".) }`

### `type Tile { Label, Icon string }`

### `type TransferOptions { LeftTitle, RightTitle string (LeftTitle and RightTitle head the lists.) }`

### `type TreeDropdownOptions { Expand, Collapse string (Expand and Collapse format the branch button name.) }`

### `type TreeItem { Label string; Children []TreeItem }`

### `type TriState { uint8 }`

### `type ValueSliderOptions { Step float64 (Step snaps the value; free when zero.); Format string (Format writes the bubble's value; "%.0f" when empty.) }`

### `type VerticalSliderOptions { Height float32 (Height is the slider's length; 40 spacing units when zero.); Step float64 (Step snaps the value; free when zero.) }`

### `type YesNoOptions { Yes, No string }`

## 常量

### `TriMixed `

### `TriOff TriState`

### `TriOn `

