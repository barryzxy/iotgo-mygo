# button

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `ArrowButton(label string) ui.Element`

ArrowButton slides its arrow right on hover.

### `Button(label string; o ButtonOptions) ui.Element`

Button is the text button every variant delegates to.

```go
button.Button("Save", button.ButtonOptions{Variant: button.ButtonSolid, Icon: "save"}).
	OnClick(func() { a.save() })
button.Button("Cancel", button.ButtonOptions{Variant: button.ButtonOutline, Dense: true})
```

### `ButtonGroup(items []string; selected *int; o ButtonGroupOptions) ui.Element`

ButtonGroup joins buttons and selects one with a tap cue.

### `ChipButton(label string; on *bool) ui.Element`

ChipButton is a pill toggle with an animated fill.

### `CloseButton(label string) ui.Element`

CloseButton turns its cross ninety degrees on hover.

### `ConfirmButton(label string; o ConfirmButtonOptions) ui.Element`

ConfirmButton arms once, then confirms within three seconds.

### `CopyButton[V ui.StringValue](label string; text V) ui.Element`

CopyButton writes text and briefly shows a check. Given a function, signal

### `CounterButton(label string; count *int) ui.Element`

CounterButton increments a rolling count badge.

### `Destructive(label string) ui.Element`

Destructive is a danger button with a delete cue.

### `DownloadButton(label string; progress any) ui.Element`

DownloadButton fills with progress and checks when done.

### `DropdownButton(label string; items []string; open *bool; selected *int) ui.Element`

DropdownButton flips its chevron and opens a menu panel.

### `ExpandButton(expanded *bool; o ExpandButtonOptions) ui.Element`

ExpandButton rotates a chevron with expanded state.

### `Fab(label string; iconName string) ui.Element`

Fab bounces in with a pop cue.

### `FollowButton(following *bool; o FollowButtonOptions) ui.Element`

FollowButton swaps labels with a width transition.

### `Ghost(label string) ui.Element`

Ghost is transparent until hovered or pressed.

### `HoldButton(label string; o HoldButtonOptions) ui.Element`

HoldButton fills while held and fires when full.

### `HoldDelete(onDelete func(); o HoldDeleteOptions) ui.Element`

HoldDelete is a destructive button that needs a long press.

### `IconButton(label string; iconName string; o IconButtonOptions) ui.Element`

IconButton is a square icon button with a required label.

### `IconLabel(label string; iconName string) ui.Element`

IconLabel pairs an icon and text with motion.

### `LikeButton(liked *bool; count *int; o LikeButtonOptions) ui.Element`

LikeButton fills and bursts a heart as its count rolls.

### `LoadingButton(label string; busy any; o LoadingButtonOptions) ui.Element`

LoadingButton shows a spinner and disables while busy.

### `MagneticButton(label string) ui.Element`

MagneticButton leans toward the pointer and springs back.

### `MenuButton(label string; build func(m *ui.Menu)) ui.Element`

MenuButton is a labeled button that opens the menu build writes.

### `MoreButton(label string; targets []string; selected *int) ui.Element`

MoreButton shows three dots and opens a menu.

### `Outline(label string) ui.Element`

Outline is a bordered button with animated border color.

### `Pill(label string) ui.Element`

Pill is a fully rounded solid button.

### `PlayButton(playing *bool; o PlayButtonOptions) ui.Element`

PlayButton toggles play and pause icons.

### `PopoverMenuButton(label string; build func(m *ui.Menu); o PopoverMenuButtonOptions) ui.Element`

PopoverMenuButton is a MenuButton whose menu MyGo draws in the window itself,

### `PrimaryButton(label string) ui.Element`

PrimaryButton is Solid under MyGo's native name; both stay in sync.

### `PrimarySplitButton(label string; targets []string; selected *int) ui.Element`

PrimarySplitButton is SplitButton under MyGo's native name; both stay in sync.

### `ProviderButton(label string; iconName string) ui.Element`

ProviderButton is a sign-in button with a provider icon.

### `PulseButton(label string) ui.Element`

PulseButton pulses a ring until clicked.

### `RefreshButton(label string; refreshing any) ui.Element`

RefreshButton spins its icon while refreshing.

### `RippleButton(label string) ui.Element`

RippleButton grows a ripple from the press point.

### `ShareButton(label string; targets []string; selected *int) ui.Element`

ShareButton opens share targets with an open cue.

### `ShimmerButton(label string) ui.Element`

ShimmerButton sweeps a sheen across itself in a loop.

### `ShortcutButton(label string; keys string; o ShortcutButtonOptions) ui.Element`

ShortcutButton is a Button that also fires on its own key.

### `SlideConfirm(label string; o SlideConfirmOptions) ui.Element`

SlideConfirm confirms only when its thumb reaches the end.

### `Soft(label string) ui.Element`

Soft is an accent-tinted button with animated hover and press.

### `Solid(label string) ui.Element`

Solid is an accent button with animated hover and press.

### `SortButton(label string; direction *SortDirection) ui.Element`

SortButton cycles none, ascending and descending.

### `SpeedDial(open *bool; actions []SpeedDialAction; selected *int; o SpeedDialOptions) ui.Element`

SpeedDial fans actions out with a stagger.

### `SplitButton(label string; targets []string; selected *int) ui.Element`

SplitButton pairs a main action with a chevron menu.

### `StarButton(on *bool; o StarButtonOptions) ui.Element`

StarButton fills and spins a star when toggled.

### `SubmitButton(label string; state func() SubmitState) ui.Element`

SubmitButton morphs through idle, loading, success and error.

### `TextButton(label string) ui.Element`

TextButton is an inline text action with animated color.

### `ThemeToggle(dark *bool; o ThemeToggleOptions) ui.Element`

ThemeToggle swaps sun and moon with a turn.

### `Toggle(label string; on *bool) ui.Element`

Toggle stays pressed with an animated tint.

### `UndoButton(label string; o UndoButtonOptions) ui.Element`

UndoButton drains a ring before committing or undoing.

### `UploadButton(label string; path *string; progress any) ui.Element`

UploadButton accepts a dropped path and shows progress.

### `VoiceButton(recording *bool; o VoiceButtonOptions) ui.Element`

VoiceButton toggles recording and pulses rings while on.

## 类型

### `type ButtonGroupOptions { Tips []string (Tips 逐颗说这一颗是什么，与 items 同序，可以短：多出来的那颗没有悬停文字。); Changed func(i int) (Changed runs with the new index when a different button is picked.) }`

### `type ButtonOptions { Variant ButtonVariant (Variant picks the surface treatment.); Icon string (Icon names a leading kebab glyph.); Busy any (Busy spins, swallows clicks and eases its width.); Disabled any (Disabled greys the button out.); Full bool (Full stretches the button across its row.); Dense bool (Dense trims the padding for toolbars.); Keys any (Keys 是动作的键串（"mod+s"、"f1"）。裸单键贴在脸左上角，看见就能按；); Tip string (Tip 是键串之外的补充说明，排在「动作名 (F1)」之后；没绑键时它就是全部。) }`

### `type ButtonVariant { uint8 }`

### `type ConfirmButtonOptions { Prompt string (Prompt labels the armed state.) }`

### `type ExpandButtonOptions { Label string }`

### `type FollowButtonOptions { Follow, Following string (Follow and Following label the two states.) }`

### `type HoldButtonOptions { Duration time.Duration (Duration is the required hold time.) }`

### `type HoldDeleteOptions { Hold time.Duration; Rewind float32; Shake float32; Corner float32; Label string }`

### `type IconButtonOptions { Flat bool (Flat drops the border and fades in on hover.); Dense bool (Dense shrinks the square hit target for a crowded row.); Size float32 (Size sets the square's edge in DIP.); Active any (Active keeps the accent tint while chosen.); Keys string (Keys 是动作的键串（"mod+s"、"f1"）。方格的脸归图标，键帽无论什么键形都不) }`

### `type LikeButtonOptions { Label string }`

### `type LoadingButtonOptions { Icon string (Icon is the idle glyph, gone once spinning.); Variant ButtonVariant (Variant swaps the quiet surface for another.); Full bool (Full stretches the button across its row.); Dense bool (Dense trims the padding for toolbars.) }`

### `type PlayButtonOptions { Label string }`

### `type PopoverMenuButtonOptions { ui.PopoverMenuButtonOptions }`

### `type ShortcutButtonOptions { Disabled bool; Platform hotkey.Platform }`

### `type SlideConfirmOptions { Width float32 }`

### `type SortDirection { int }`

### `type SpeedDialAction { Label, Icon string }`

### `type SpeedDialOptions { Label string }`

### `type StarButtonOptions { Label string }`

### `type SubmitState { int }`

### `type ThemeToggleOptions { Label string }`

### `type UndoButtonOptions { Duration time.Duration }`

### `type VoiceButtonOptions { Label string }`

## 常量

### `ButtonDestructive `

ButtonDestructive fills with the danger tone.

### `ButtonGhost `

ButtonGhost fades a surface in on hover.

### `ButtonOutline `

ButtonOutline rides its states on the border.

### `ButtonQuiet `

ButtonQuiet fills with the plain control surface.

### `ButtonSoft `

ButtonSoft fills with a translucent accent.

### `ButtonSolid ButtonVariant`

ButtonSolid fills with the accent; zero means the same.

### `ButtonText `

ButtonText keeps only animated text color.

### `SortAscending `

### `SortDescending `

### `SortNone SortDirection`

### `SubmitError `

### `SubmitIdle SubmitState`

### `SubmitLoading `

### `SubmitSuccess `

