# choice

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Cascade(c *ui.Context, label string; items []TreeItem; path *[]string)`

Cascade is sliding columns that drill down a tree.

### `Check(c *ui.Context, label string; checked *bool)`

Check is a check box whose mark draws in.

### `CheckCard(c *ui.Context, title string; body string; checked *bool)`

CheckCard is a selectable card with animated border and check.

### `CheckboxGroup(c *ui.Context, labels []string; selected *[]string; o CheckboxGroupOptions)`

CheckboxGroup is checks under a parent that goes mixed.

### `ChipChoice(c *ui.Context, label string; options []string; selected *string)`

ChipChoice is one choice among pill chips.

### `ChoiceMatrix(c *ui.Context, rows []string; columns []string; selected *[]int)`

ChoiceMatrix is radio rows across shared columns; -1 unanswered.

### `ColorChoice(c *ui.Context, label string; swatches []Swatch; selected *int)`

ColorChoice is swatch radios; the chosen one rings.

### `DayToggles(c *ui.Context, label string; days *[7]bool; o DayTogglesOptions)`

DayToggles is weekday letters, each toggled on or off.

### `Dropdown(c *ui.Context, label string; options []string; selected *string)`

Dropdown is a select whose popup scales in.

### `EmojiRating(c *ui.Context, label string; value *int; o EmojiRatingOptions)`

EmojiRating is five faces; the chosen face grows.

### `FilterChips(c *ui.Context, label string; options []string; selected *[]string)`

FilterChips is chips choosing several, with a rolling count.

### `GroupedDropdown(c *ui.Context, label string; groups []DropdownGroup; selected *string)`

GroupedDropdown is a select whose options sit under section titles.

### `IconSegments(c *ui.Context, label string; items []SegmentItem; selected *int)`

IconSegments is icon-only segments named by their labels.

### `IconToggle(c *ui.Context, label string; offIcon string; onIcon string; on *bool)`

IconToggle is a pressable icon that swaps when toggled.

### `ImageChoice(c *ui.Context, label string; items []ImageItem; selected *int)`

ImageChoice is picture tiles; the chosen one rings.

### `Knob(c *ui.Context, label string; value *float64; lo float64; hi float64; o KnobOptions)`

Knob is a dial dragged or keyed; its arc fills.

### `LabeledSwitch(c *ui.Context, label string; on *bool; o LabeledSwitchOptions)`

LabeledSwitch is a switch whose inner text cross-fades.

### `Likert(c *ui.Context, statement string; value *int; o LikertOptions)`

Likert is a disagree to agree scale; -1 is unanswered.

### `Listbox(c *ui.Context, label string; options []string; selected *string)`

Listbox is an inline list choosing one; its highlight slides.

### `LockToggle(c *ui.Context, label string; unlocked *bool)`

LockToggle is a lock whose shackle lifts as it opens.

### `MultiDropdown(c *ui.Context, label string; options []string; selected *[]string)`

MultiDropdown is a select of checks with a count.

### `MuteToggle(c *ui.Context, label string; muted *bool)`

MuteToggle is a speaker that mutes and unmutes.

### `NPS(c *ui.Context, label string; score *int; o NPSOptions)`

NPS is a 0 to 10 scale; -1 is unanswered.

### `Option(c *ui.Context, label string; value string; selected *string)`

Option is a radio whose dot scales in.

### `OptionCard(c *ui.Context, title string; body string; value string; selected *string)`

OptionCard is a radio card with an animated border.

### `OptionTiles(c *ui.Context, label string; tiles []Tile; selected *[]string)`

OptionTiles is icon tiles choosing several; checks pop in.

### `PickN(c *ui.Context, label string; options []string; n int; selected *[]string; o PickNOptions)`

PickN is chips limited to n; extra choices shake.

### `PlanChoice(c *ui.Context, label string; plans []Plan; selected *string)`

PlanChoice is plan radio cards with prices.

### `RadioGroup(c *ui.Context, label string; options []string; selected *string; o RadioGroupOptions)`

RadioGroup is radios in a row or column.

### `RangeSlider(c *ui.Context, label string; low *float64; high *float64; lo float64; hi float64; step float64; o RangeSliderOptions)`

RangeSlider is two knobs with rolling values above.

### `Ranking(c *ui.Context, label string; items *[]string)`

Ranking is rows dragged or Alt-arrowed into order.

### `Rating(c *ui.Context, label string; value *int; o RatingOptions)`

Rating is StarRating under MyGo's native name; both stay in sync.

### `SearchDropdown(c *ui.Context, label string; options []string; selected *string; o SearchDropdownOptions)`

SearchDropdown is a select whose popup filters as you type.

### `Segmented(c *ui.Context, label string; labels []string; selected *int)`

Segmented is Segments under MyGo's native name; both stay in sync.

### `Segments(c *ui.Context, label string; labels []string; selected *int)`

Segments is a segmented control whose thumb slides.

### `SizeChoice(c *ui.Context, label string; sizes []string; unavailable []string; selected *string)`

SizeChoice is size boxes; unavailable ones are struck through.

### `Slider(c *ui.Context, label string; value *float64; lo float64; hi float64; o SliderOptions)`

Slider is ValueSlider under MyGo's native name; both stay in sync.

### `SlotPicker(c *ui.Context, label string; slots []string; taken []string; selected *string)`

SlotPicker is time slot chips; taken ones dim.

### `StarRating(c *ui.Context, label string; value *int; o StarRatingOptions)`

StarRating is previewing stars; the chosen star bounces.

### `StepSlider(c *ui.Context, label string; value *float64; lo float64; hi float64; step float64; o StepSliderOptions)`

StepSlider is a stepped slider with tick marks and labels.

### `Stepper(c *ui.Context, label string; value *float64; lo float64; hi float64; step float64; o StepperOptions)`

Stepper is minus and plus around a rolling value.

### `Switch(c *ui.Context, label string; on *bool)`

Switch is a pill toggle whose knob springs.

### `SwitchOnly(c *ui.Context, label string; on *bool)`

SwitchOnly is a bare switch track with an accessibility label but no visible

### `Thumbs(c *ui.Context, label string; value *int; o ThumbsOptions)`

Thumbs is votes of -1, 0 or 1; thumbs bounce.

### `ToggleRow(c *ui.Context, title string; description string; on *bool)`

ToggleRow is a setting row with title, description and switch.

### `ToggleSet(c *ui.Context, label string; items []string; selected *[]string)`

ToggleSet is joined toggles choosing several.

### `Transfer(c *ui.Context, left *[]string; right *[]string; o TransferOptions)`

Transfer is two lists whose items fly across when clicked.

### `TreeDropdown(c *ui.Context, label string; items []TreeItem; selected *string; o TreeDropdownOptions)`

TreeDropdown is a select of nested items that expand.

### `TriCheck(c *ui.Context, label string; state *TriState)`

TriCheck is a check whose mark morphs to a dash.

### `ValueSlider(c *ui.Context, label string; value *float64; lo float64; hi float64; o ValueSliderOptions)`

ValueSlider is a slider whose value bubble follows the knob.

### `VerticalSlider(c *ui.Context, label string; value *float64; lo float64; hi float64; o VerticalSliderOptions)`

VerticalSlider is a slider rising from lo at the bottom.

### `VisibilityToggle(c *ui.Context, label string; visible *bool)`

VisibilityToggle is an eye that opens and closes.

### `Wheel(c *ui.Context, label string; items []string; selected *int)`

Wheel is a snapping picker wheel that ticks per row.

### `YesNo(c *ui.Context, label string; value *int; o YesNoOptions)`

YesNo is joined buttons; -1 unanswered, 0 no, 1 yes.

## 类型

### `type CheckboxGroupOptions { AllLabel string (AllLabel names the parent check; "Select all" when empty.) }`

### `type DayTogglesOptions { Letters, Names [7]string (Letters show and Names name the days, Sunday first.) }`

### `type DropdownGroup { Title string; Options []string }`

### `type EmojiRatingOptions { Labels [5]string (Labels name the faces; Terrible to Great when zero.) }`

### `type ImageItem { Label string; Image ui.ImageSource }`

### `type KnobOptions { Step float64 (Step is one detent; a hundredth of the range.); Format string (Format writes the value; "%.0f" when empty.) }`

### `type LabeledSwitchOptions { On, Off string (On and Off show inside the track; "On", "Off".) }`

### `type LikertOptions { Labels []string (Labels run disagree to agree; five English steps.) }`

### `type NPSOptions { Low, High string (Low and High caption the ends; "Not likely", "Very likely".) }`

### `type PickNOptions { Refused func() (Refused runs when a choice past n is refused.) }`

### `type Plan { Name, Price, Period, Note string }`

### `type RadioGroupOptions { Row bool (Row lays the options out side by side.) }`

### `type RangeSliderOptions { Format string (Format writes both values; "%.0f" when empty.) }`

### `type RatingOptions { StarRatingOptions }`

### `type SearchDropdownOptions { Placeholder string (Placeholder fills the empty filter; "Search" when empty.); Empty string (Empty shows when nothing matches; "No results" when empty.) }`

### `type SegmentItem { Label, Icon string }`

### `type SelectOptions { Items []T (Items are the choices, never repeated.); Text func( T) string (Text names an item; needed beyond strings.); Selected *T (Selected holds the choice.); Width float32 (Width pins the trigger in a growing row.); Search bool (Search filters options as you type.); Placeholder string (Placeholder fills the empty filter; "Search" when empty.); Empty string (Empty shows when nothing matches; "No results" when empty.); Changed func( T) (Changed runs after a new choice.) }`

### `type SliderOptions { ValueSliderOptions }`

### `type StarRatingOptions { Max int (Max is the number of stars; 5 when zero.) }`

### `type StepSliderOptions { Labels []string (Labels name each tick; the values when empty.) }`

### `type StepperOptions { Format string (Format writes the value; "%.0f" when empty.); Decrease, Increase string (Decrease and Increase format the button names; "Decrease %s".) }`

### `type Swatch { Name string; Color ui.Color }`

### `type ThumbsOptions { Up, Down string (Up and Down name the buttons; "Helpful", "Not helpful".) }`

### `type Tile { Label, Icon string }`

### `type TransferOptions { LeftTitle, RightTitle string (LeftTitle and RightTitle head the lists.) }`

### `type TreeDropdownOptions { Expand, Collapse string (Expand and Collapse format the branch button name.) }`

### `type TreeItem { Label string; Children []TreeItem }`

### `type TriState { uint8 }`

### `type ValueSliderOptions { Step float64 (Step snaps the value; free when zero.); Format string (Format writes the bubble's value; "%.0f" when empty.) }`

### `type VerticalSliderOptions { Height float32 (Height is the slider's length; 40 spacing units when zero.); Step float64 (Step snaps the value; free when zero.) }`

### `type YesNoOptions { Yes, No string (Yes and No label the buttons; "Yes", "No".) }`

## 常量

### `TriMixed `

### `TriOff TriState`

### `TriOn `

