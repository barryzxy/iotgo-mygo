# button

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `ArrowButton(c *ui.Context, label string)`

ArrowButton slides its arrow right on hover.

### `Button(c *ui.Context, label string; o ButtonOptions)`

Button is the text button every variant delegates to.

```go
save := button.Button(c, "Save", button.ButtonOptions{Variant: button.ButtonSolid, Icon: "save"})
if save.Clicked() {
	a.save()
}
button.Button(c, "Cancel", button.ButtonOptions{Variant: button.ButtonOutline, Dense: true})
```

### `ButtonGroup(c *ui.Context, items []string; selected *int)`

ButtonGroup joins buttons and selects one with a tap cue.

### `ChipButton(c *ui.Context, label string; on *bool)`

ChipButton is a filter chip toggling with a growing check.

### `CloseButton(c *ui.Context, label string)`

CloseButton turns its cross ninety degrees on hover.

### `ConfirmButton(c *ui.Context, label string; o ConfirmButtonOptions)`

ConfirmButton arms once, then confirms within three seconds.

### `CopyButton(c *ui.Context, label string; text string)`

CopyButton writes text and briefly shows a check.

### `CounterButton(c *ui.Context, label string; count *int)`

CounterButton increments a rolling count badge.

### `Destructive(c *ui.Context, label string)`

Destructive is a danger button with a delete cue.

### `DownloadButton(c *ui.Context, label string; progress float64)`

DownloadButton fills with progress and checks when done.

### `DropdownButton(c *ui.Context, label string; items []string; open *bool; selected *int)`

DropdownButton flips its chevron and opens a menu panel.

### `ExpandButton(c *ui.Context, expanded *bool; o ExpandButtonOptions)`

ExpandButton turns its chevron one hundred eighty degrees.

### `Fab(c *ui.Context, label string; iconName string)`

Fab bounces in with a pop cue.

### `FollowButton(c *ui.Context, following *bool; o FollowButtonOptions)`

FollowButton swaps labels with a width transition.

### `Ghost(c *ui.Context, label string)`

Ghost is transparent until hovered or pressed.

### `HoldButton(c *ui.Context, label string; o HoldButtonOptions)`

HoldButton fills while held and fires when full.

### `HoldDelete(c *ui.Context, onDelete func(); o HoldDeleteOptions)`

HoldDelete is a destructive button that needs a long press: the pill fills

### `IconButton(c *ui.Context, label string; iconName string; o IconButtonOptions)`

IconButton is a square icon button with a required label.

### `IconLabel(c *ui.Context, label string; iconName string)`

IconLabel pairs an icon and text with motion.

### `LikeButton(c *ui.Context, liked *bool; count *int; o LikeButtonOptions)`

LikeButton fills and bursts a heart as its count rolls.

### `LoadingButton(c *ui.Context, label string; busy bool; o LoadingButtonOptions)`

LoadingButton shows a spinner and disables while busy.

### `MagneticButton(c *ui.Context, label string)`

MagneticButton leans toward the pointer and springs back.

### `MenuButton(c *ui.Context, label string; build func(m *ui.Menu))`

MenuButton is a labeled button that opens the menu build writes.

### `MoreButton(c *ui.Context, label string; targets []string; selected *int)`

MoreButton shows three dots and opens a menu.

### `Outline(c *ui.Context, label string)`

Outline is a bordered button with animated border color.

### `Pill(c *ui.Context, label string)`

Pill is a fully rounded solid button.

### `PlayButton(c *ui.Context, playing *bool; o PlayButtonOptions)`

PlayButton crosses play and pause icons when toggled.

### `PopoverMenuButton(c *ui.Context, label string; build func(m *ui.Menu); o PopoverMenuButtonOptions)`

PopoverMenuButton is a MenuButton whose menu MyGo draws in the window itself,

### `PrimaryButton(c *ui.Context, label string)`

PrimaryButton is Solid under MyGo's native name; both stay in sync.

### `PrimarySplitButton(c *ui.Context, label string; targets []string; selected *int)`

PrimarySplitButton is SplitButton under MyGo's native name; both stay in sync.

### `ProviderButton(c *ui.Context, label string; iconName string)`

ProviderButton is a sign-in button with a provider icon.

### `PulseButton(c *ui.Context, label string)`

PulseButton pulses a ring until clicked.

### `RefreshButton(c *ui.Context, label string; refreshing bool)`

RefreshButton spins its icon while refreshing.

### `RippleButton(c *ui.Context, label string)`

RippleButton grows a ripple from the press point.

### `ShareButton(c *ui.Context, label string; targets []string; selected *int)`

ShareButton opens share targets with an open cue.

### `ShimmerButton(c *ui.Context, label string)`

ShimmerButton sweeps a sheen across itself in a loop.

### `ShortcutButton(c *ui.Context, label string; keys string; o ShortcutButtonOptions)`

ShortcutButton is a Button that also fires on its own key.

### `SlideConfirm(c *ui.Context, label string; o SlideConfirmOptions)`

SlideConfirm confirms only when its thumb reaches the end.

### `Soft(c *ui.Context, label string)`

Soft is an accent-tinted button with animated hover and press.

### `Solid(c *ui.Context, label string)`

Solid is an accent button with animated hover and press.

### `SortButton(c *ui.Context, label string; direction *SortDirection)`

SortButton cycles none, ascending and descending.

### `SpeedDial(c *ui.Context, open *bool; actions []SpeedDialAction; selected *int; o SpeedDialOptions)`

SpeedDial fans actions out with a stagger.

### `SplitButton(c *ui.Context, label string; targets []string; selected *int)`

SplitButton pairs a main action with a chevron menu.

### `StarButton(c *ui.Context, on *bool; o StarButtonOptions)`

StarButton fills and spins a star when toggled.

### `SubmitButton(c *ui.Context, label string; state SubmitState)`

SubmitButton morphs through idle, loading, success and error.

### `TextButton(c *ui.Context, label string)`

TextButton is an inline text action with animated color.

### `ThemeToggle(c *ui.Context, dark *bool; o ThemeToggleOptions)`

ThemeToggle swaps sun and moon with a turn.

### `Toggle(c *ui.Context, label string; on *bool)`

Toggle stays pressed with an animated tint.

### `UndoButton(c *ui.Context, label string; o UndoButtonOptions)`

UndoButton drains a ring before committing or undoing.

### `UploadButton(c *ui.Context, label string; path *string; progress float64)`

UploadButton accepts a dropped path and shows progress.

### `VoiceButton(c *ui.Context, recording *bool; o VoiceButtonOptions)`

VoiceButton toggles recording and pulses rings while on.

## 类型

### `type ButtonOptions { Variant ButtonVariant (Variant picks the surface treatment.); Icon string (Icon names a leading kebab glyph.); Busy bool (Busy spins, swallows clicks and eases its width.); Disabled bool (Disabled greys the button out.); Full bool (Full stretches the button across its row.); Dense bool (Dense trims the padding for toolbars.); Keys string (Keys 是动作的键串（"mod+s"、"f1"）。裸单键贴在脸左上角，看见就能按；) }`

### `type ButtonVariant { uint8 }`

### `type ConfirmButtonOptions { Prompt string (Prompt labels the armed state.) }`

### `type ExpandButtonOptions { Label string (Label names the action.) }`

### `type FollowButtonOptions { Follow, Following string (Follow and Following label the two states.) }`

### `type HoldButtonOptions { Duration time.Duration (Duration is the required hold time.) }`

### `type HoldDeleteOptions { Hold time.Duration (Hold is how long the press must last to fire; zero uses 1.5s.); Rewind float32 (Rewind is how fast the fill drains when released, 0..100; zero uses 60.); Shake float32 (Shake is how hard the icon trembles near the end, 0..100; zero uses 50.); Corner float32 (Corner is the pill radius; zero uses 20.); Label string (Label overrides the idle text; empty uses "Delete".) }`

### `type IconButtonOptions { Flat bool (Flat drops the border and fades in on hover.); Dense bool (Dense shrinks the square hit target for a crowded row.); Size float32 (Size sets the square's edge in DIP.); Active bool (Active keeps the accent tint while chosen.); Keys string (Keys 是动作的键串（"mod+s"、"f1"）。方格的脸归图标，键帽无论什么键形都不) }`

### `type LikeButtonOptions { Label string (Label names the action.) }`

### `type LoadingButtonOptions { Icon string (Icon is the idle glyph, gone once spinning.); Variant ButtonVariant (Variant swaps the quiet surface for another.); Full bool (Full stretches the button across its row.); Dense bool (Dense trims the padding for toolbars.) }`

### `type PlayButtonOptions { Label string (Label names the action.) }`

### `type PopoverMenuButtonOptions { ui.PopoverMenuButtonOptions }`

### `type ShortcutButtonOptions { Disabled bool (Disabled blocks click and shortcut activation.); Platform hotkey.Platform (Platform 决定 mod 映射与键名显示；零值 HotkeyAuto 读取当前 OS。) }`

### `type SlideConfirmOptions { Width float32 (Width is the track width in DIPs.) }`

### `type SortDirection { int }`

### `type SpeedDialAction { Label, Icon string }`

### `type SpeedDialOptions { Label string (Label names the main action.) }`

### `type StarButtonOptions { Label string (Label names the action.) }`

### `type SubmitState { int }`

### `type ThemeToggleOptions { Label string (Label names the action.) }`

### `type UndoButtonOptions { Duration time.Duration (Duration is the time before committing.) }`

### `type VoiceButtonOptions { Label string (Label names the action.) }`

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

