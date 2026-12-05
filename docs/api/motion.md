# motion

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `ArcCounter(c *ui.Context, label string; value float64; total float64; o ArcCounterOptions)`

ArcCounter draws an arc to value of total, counting inside.

### `ArriveList(c *ui.Context, items []string)`

ArriveList slides new items in; the rest make room.

### `Beat(c *ui.Context, content func())`

Beat scales content like a heartbeat in a loop.

### `BlurIn(c *ui.Context, content func())`

BlurIn sharpens content from a blur on first build.

### `Bob(c *ui.Context, content func())`

Bob floats content up and down in a loop.

### `BorderTrail(c *ui.Context, o BorderTrailOptions; content func())`

BorderTrail wraps content in a card with one luminous comet gliding

### `Breathe(c *ui.Context, content func())`

Breathe pulses the opacity of content in a loop.

### `CardStack(c *ui.Context, n int; top *int; card func(i int); o CardStackOptions)`

CardStack stacks cards; drag the top away for the next.

### `CrossFade(c *ui.Context, showB bool; a func(); b func())`

CrossFade shows a or b, fading one into the other.

### `CursorFollower(c *ui.Context, stage func(); badge func(); o CursorFollowerOptions)`

CursorFollower paints caller stage content in a clipped panel and floats a

### `DrawCheck(c *ui.Context, label string; run uint64)`

DrawCheck draws a check stroke each time run changes.

### `Expand(c *ui.Context, content func())`

Expand animates its height to fit content as content changes.

### `FadeIn(c *ui.Context, run uint64; content func())`

FadeIn fades content in when built and when run changes.

### `FlipCard(c *ui.Context, label string; flipped *bool; front func(); back func())`

FlipCard shows front or back; a click turns it over.

### `FlipIn(c *ui.Context, content func())`

FlipIn turns content in about its top edge.

### `Follower(c *ui.Context, o FollowerOptions)`

Follower's dot trails the pointer on a spring.

### `HoverZoom(c *ui.Context, content func())`

HoverZoom scales content inside a clip while hovered.

### `IconSwap(c *ui.Context, name string)`

IconSwap shows the named Lucide icon, swapping in on change.

### `Jump(c *ui.Context, run uint64; content func())`

Jump bounces content once each time run changes.

### `KeyPath(c *ui.Context, )`

KeyPath loops a dot around a rectangle of keyframes.

### `LetterPull(c *ui.Context, text string)`

LetterPull drops the letters of text in from above, staggered.

### `Magnet(c *ui.Context, content func(); o MagnetOptions)`

Magnet pulls content toward the pointer while it is near and springs it back

### `Magnify(c *ui.Context, items []MagnifyItem; picked *int; o MagnifyOptions)`

Magnify scales icons by pointer distance; a click picks one. The swell follows

### `Marquee(c *ui.Context, o MarqueeOptions; content func())`

Marquee loops a row of content; hover pauses it.

### `Morph(c *ui.Context, label string; open *bool; content func())`

Morph springs between a dot and a card on click.

### `MorphingDialog(c *ui.Context, open *bool; triggerCard func(); body func(); o MorphingDialogOptions)`

MorphingDialog is a clickable preview card that springs open into a centered

### `MorphingPopover(c *ui.Context, open *bool; triggerLabel string; content func(); o MorphingPopoverOptions)`

MorphingPopover is a compact trigger button that springs open into a

### `NumberFlip(c *ui.Context, o NumberFlipOptions)`

NumberFlip rolls a value to a new one: differing characters slide, those

### `NumberTicker(c *ui.Context, value float64; o NumberTickerOptions)`

NumberTicker counts to value with easing, from where it shows.

### `Orbit(c *ui.Context, n int; item func(i int); o OrbitOptions)`

Orbit circles n items around a center.

### `Parallax(c *ui.Context, depths []float32; layer func(i int); o ParallaxOptions)`

Parallax moves each layer against the pointer by its depth.

### `Presence(c *ui.Context, shown bool; content func())`

Presence scales and fades content in and out.

### `ProgressiveBlur(c *ui.Context, media func(); overlay func(); o ProgressiveBlurOptions)`

ProgressiveBlur lays a stepped frosted scrim along one edge of a media box so

### `PullRefresh(c *ui.Context, refreshing *bool; o PullRefreshOptions; content func())`

PullRefresh sets refreshing when content is pulled past a threshold.

### `Rings(c *ui.Context, o RingsOptions)`

Rings sends fading rings out from a center.

### `RollingDigits(c *ui.Context, value int64)`

RollingDigits shows value in large digits that roll on change.

### `ScaleIn(c *ui.Context, content func())`

ScaleIn grows content in from 0.9 on first build.

### `Scramble(c *ui.Context, text string; o ScrambleOptions)`

Scramble decodes text left to right, cycling random glyphs under each letter

### `ScrollFade(c *ui.Context, state *ui.ScrollState; o ScrollFadeOptions; content func())`

ScrollFade fades content as state scrolls past it.

### `ScrollProgress(c *ui.Context, label string; state *ui.ScrollState; o ScrollProgressOptions)`

ScrollProgress is a bar that fills as state scrolls down. It keeps a

### `ScrollReveal(c *ui.Context, n int; row func(i int))`

ScrollReveal raises each row in as it first shows.

### `Sequence(c *ui.Context, run uint64; title string; body string; o SequenceOptions)`

Sequence brings in title, body, action in turn; run replays.

### `Shake(c *ui.Context, run uint64; content func())`

Shake shakes content sideways each time run changes.

### `SharedMove(c *ui.Context, items []string; open *int; detail func(i int); o SharedMoveOptions)`

SharedMove flies a list item into its detail and back.

### `Shuffle(c *ui.Context, items []string; o ShuffleOptions)`

Shuffle slides items to a new order on its button.

### `SlideIn(c *ui.Context, o SlideInOptions; content func())`

SlideIn slides content in from an edge on first build.

### `Spinning(c *ui.Context, content func())`

Spinning turns content continuously.

### `SpinningText(c *ui.Context, text string; o SpinningTextOptions)`

SpinningText lays characters around a circle and rotates them together.

### `Stagger(c *ui.Context, n int; item func(i int); o StaggerOptions)`

Stagger builds n items, each arriving a step later.

### `Sweep(c *ui.Context, run uint64; text string)`

Sweep marks text on first build and each run change.

### `SwipeActions(c *ui.Context, actions []string; chosen *int; content func())`

SwipeActions reveals actions when its row is dragged aside.

### `TextMorph(c *ui.Context, text string; o TextMorphOptions)`

TextMorph slides shared characters to their new spots while removed

### `TextRoll(c *ui.Context, text string; o TextRollOptions)`

TextRoll runs a dual-layer staggered vertical character wave on mount, on

### `TextShimmer(c *ui.Context, text string; o TextShimmerOptions)`

TextShimmer loops a bright band over muted text. A reduce-motion host sees

### `Throwable(c *ui.Context, label string; slot *int; o ThrowableOptions)`

Throwable is a tile thrown along slots, landing in one.

### `TiltCard(c *ui.Context, content func(); o TiltCardOptions)`

TiltCard tilts toward the pointer, then springs flat. A hover pop and the

### `ToolbarDynamic(c *ui.Context, query *string; o ToolbarDynamicOptions)`

ToolbarDynamic is a compact pill that springs wider into a live search bar

### `ToolbarExpandable(c *ui.Context, items []ToolbarItem; activeIndex *int; o ToolbarExpandableOptions)`

ToolbarExpandable draws a monochrome icon bar whose drawer panel expands

### `TransitionPanel(c *ui.Context, active int; panels []func(); o TransitionPanelOptions)`

TransitionPanel shows panels[active] and crossfades plus slides whenever the

### `Typewriter(c *ui.Context, text string; o TypewriterOptions)`

Typewriter types text letter by letter, ticking per word.

### `UnderlineGrow(c *ui.Context, text string)`

UnderlineGrow grows an underline under text while hovered.

### `VerticalMarquee(c *ui.Context, o VerticalMarqueeOptions; content func())`

VerticalMarquee loops a column of content; hover pauses it.

### `WaveText(c *ui.Context, text string)`

WaveText bobs the letters of text in a travelling wave.

### `Wiggle(c *ui.Context, run uint64; content func())`

Wiggle rocks content a few degrees each time run changes.

### `Wipe(c *ui.Context, run uint64; text string)`

Wipe reveals text by a moving clip; run replays it.

### `WordFade(c *ui.Context, text string)`

WordFade fades the words of text in one after another.

### `WordRotate(c *ui.Context, words []string; o WordRotateOptions)`

WordRotate cycles words, each sliding up; Changed marks rotations.

## 类型

### `type ArcCounterOptions { Format string (Format writes the number; "%.0f" when empty.) }`

### `type BlurDirection { string }`

### `type BorderTrailOptions { Duration time.Duration (Duration is one full loop of the comet around the border.); BorderWidth float32 (BorderWidth is the hairline thickness in DIPs.); Radius float32 (Radius is the card's corner radius; zero follows the theme.); Padding float32 (Padding is the inner gap between border and content.); TrailColor ui.Color (TrailColor is the comet body; zero takes the theme border.); PeakColor ui.Color (PeakColor is the comet head; zero takes the theme text ink.); Background ui.Color (Background is the card fill; zero takes the theme surface.); Reverse bool (Reverse sends the comet counter-clockwise.) }`

### `type CardStackOptions { Empty string (Empty shows once every card is gone; "No more cards".) }`

### `type CursorFollowerOptions { Height float32 (Height is the stage height; t.Space(48) when zero.); Radius float32 (Radius is the stage corner radius; t.Radius when zero.); OffsetX float32 (OffsetX and OffsetY push the badge clear of the pointer; 12 each when); OffsetY float32; Stiffness float64 (Stiffness, Damping, Mass tune the follow spring.); Damping float64; Mass float64 }`

### `type FollowerOptions { Height float32 (Height is the area's height; t.Space(40) when zero.) }`

### `type MagnetOptions { Intensity float32 (Intensity scales the pull toward the pointer; zero uses 0.45.); Range float32 (Range is the attract radius in pixels; zero uses 90.); Stiffness float64 (Stiffness, Damping, Mass tune the return spring.); Damping float64; Mass float64 }`

### `type MagnifyItem { Icon, Label string }`

### `type MagnifyOptions { Peak float32 (Peak is the extra scale directly under the pointer; 0.6 when zero.); Window float32 (Window is how far from the pointer an icon still swells, in icon sizes;); Indicator bool (Indicator marks the picked icon with a small dot beneath it.) }`

### `type MarqueeOptions { Speed float32 (Speed is DIPs per second; t.Space(10) when zero.) }`

### `type MorphingDialogOptions { ModalWidth float32 (ModalWidth is the expanded dialog width; zero uses 440.); Radius float32 (Radius rounds the trigger card and the modal; zero uses 12.); Stiffness float64 (Stiffness, Damping, Mass tune the morph spring.); Damping float64; Mass float64 }`

### `type MorphingPopoverOptions { Width float32 (Width is the popover panel width; zero uses 280.); Radius float32 (Radius rounds both the trigger and the panel; zero uses 10.); Stiffness float64 (Stiffness, Damping, Mass tune the scale spring.); Damping float64; Mass float64 }`

### `type NumberFlipOptions { Value string (Value is shown as given; the caller formats separators, sign, unit.); Role theme.Role (Role picks the type scale; the zero value is body text.); Color ui.Color (Color is the ink; alpha zero inherits the foreground.); Label string (Label is the accessible name; Value when empty.) }`

### `type NumberTickerOptions { From float64 (From is where the first count starts.); Format string (Format writes the number; "%.0f" when empty.); Group bool (Group inserts a comma every three integer digits, after Format.) }`

### `type OrbitOptions { Radius float32 (Radius is the path's radius; t.Space(12) when zero.) }`

### `type ParallaxOptions { Height float32 (Height is the scene's height; t.Space(40) when zero.) }`

### `type ProgressiveBlurOptions { Direction BlurDirection (Direction is the edge the blur runs along; bottom when empty.); Layers int (Layers is how many stacked blur steps; 6 when zero.); BlurIntensity float32 (BlurIntensity scales each layer's blur; 1.6 when zero.); Coverage float32 (Coverage is the fraction of the box the scrim spans; 0.52 when zero.); Tint ui.Color (Tint is the scrim colour; a near-opaque surface tone when zero.); Radius float32 (Radius rounds the stage; 12 when zero.) }`

### `type PullRefreshOptions { Pull, Release, Busy string (Pull, Release and Busy name each stage; English when empty.) }`

### `type RingsOptions { Count int (Count is how many rings travel at once; 3.) }`

### `type ScrambleOptions { Glyphs string (Glyphs are drawn while letters scramble; A–Z, a–z and 0–9 when empty.); Duration time.Duration (Duration is how long the whole decode runs; 600ms when zero.); Speed time.Duration (Speed is how often a scrambling letter swaps; 40ms when zero.); Trigger int (Trigger restarts the decode whenever its value changes.); Color ui.Color (Color is the settled text tone; the theme text token when zero.); ScrambleColor ui.Color (ScrambleColor is the noise-glyph tone; the theme muted token when zero.) }`

### `type ScrollFadeOptions { Distance float32 (Distance is how far the scroll goes until gone; t.Space(20).) }`

### `type ScrollProgressOptions { Height float32 (Height is the track thickness; zero uses one spacing unit.); Radius float32 (Radius rounds both the track and the fill; zero keeps them square.); Color ui.Color (Color is the fill tone; zero uses the accent token.); TrackColor ui.Color (TrackColor is the unfilled tone; zero uses the border token.); Stiffness float64 (Stiffness, Damping, Mass tune the smoothing spring.); Damping float64; Mass float64 }`

### `type SequenceOptions { Action string (Action labels the button; "Continue" when empty.) }`

### `type SharedMoveOptions { Back string (Back labels the button closing the detail; "Back" when empty.) }`

### `type ShuffleOptions { Label string (Label names the shuffle button; "Shuffle" when empty.) }`

### `type Side { int }`

### `type SlideInOptions { From Side (From is the edge content comes from; Bottom when zero.) }`

### `type SpinningTextOptions { Duration time.Duration (Duration is one full revolution of the ring.); Radius float32 (Radius is the circle the glyphs sit on, in DIPs.); FontSize float32 (FontSize is each glyph's size; zero uses twelve.); FontWeight int (FontWeight is each glyph's weight; zero uses five hundred.); Color ui.Color (Color is the glyph ink; zero takes the theme text.); Reverse bool (Reverse turns the ring counter-clockwise.) }`

### `type StaggerOptions { Step time.Duration (Step delays each item after the one before; 40 ms.) }`

### `type TextMorphOptions { Duration time.Duration (Duration is how long one cross-morph takes; 280ms when zero.); FontSize float32 (FontSize is the glyph size; 15 when zero.); FontWeight int (FontWeight is the glyph weight; 500 when zero.); Color ui.Color (Color overrides the resting text colour.) }`

### `type TextRollOptions { Duration time.Duration (Duration is one character's roll.); Stagger time.Duration (Stagger is the delay between neighbouring characters.); Trigger int (Trigger restarts the roll whenever it changes.); FontSize float32 (FontSize is each glyph's size; zero uses twenty-four.); FontWeight int (FontWeight is each glyph's weight; zero uses six hundred.); Color ui.Color (Color is the glyph ink; zero takes the theme text.) }`

### `type TextShimmerOptions { Duration time.Duration (Duration is one full sweep; zero uses 2s.); BaseColor ui.Color (BaseColor is the resting text tone; zero uses the muted token.); HighlightColor ui.Color (HighlightColor is the swept band or wave crest tone; zero uses text.); Variant TextShimmerVariant (Variant chooses band or wave; band when zero.) }`

### `type TextShimmerVariant { uint8 }`

### `type ThrowableOptions { Slots int (Slots is how many places the tile can land; 3.) }`

### `type TiltCardOptions { RotationFactor float32 (RotationFactor is the peak tilt in degrees; zero uses 16.); Perspective float32 (Perspective is the camera depth; zero uses a theme-relative default.); HoverScale float32 (HoverScale is the pop applied while hovered; zero means no scaling.); IsReverse bool (IsReverse flips the tilt to lean away from the pointer.); Stiffness float64 (Stiffness, Damping, Mass tune the return spring.); Damping float64; Mass float64 }`

### `type ToolbarDynamicOptions { Placeholder string (Placeholder is the search field hint text.); CompactWidth float32 (CompactWidth is the collapsed pill width; zero uses 94.); ExpandedWidth float32 (ExpandedWidth is the open search bar width; zero uses 272.); Open *bool (Open lets a host drive the expanded state; nil keeps it internal.); UserIcon *ui.SVG (UserIcon, SearchIcon, BackIcon override the fallback glyphs.); SearchIcon *ui.SVG; BackIcon *ui.SVG; Stiffness float64 (Stiffness, Damping, Mass tune the width spring.); Damping float64; Mass float64 }`

### `type ToolbarExpandableOptions { Width float32 (Width is the toolbar shell width in DIPs; zero uses 280.); PanelHeight float32 (PanelHeight is the drawer's open height; zero uses 112.); Stiffness float64 (Stiffness, Damping, Mass tune the drawer spring.); Damping float64; Mass float64 }`

### `type ToolbarItem { ID string (ID names the item for hosts that track selection by key.); Label string (Label is the hover tooltip and accessible name.); Icon *ui.SVG (Icon is an optional glyph SVG; Glyph is used when it is nil.); Glyph string (Glyph is a single fallback character drawn when Icon is nil.); Content func() (Content fills the drawer panel while this item is active.) }`

### `type TransitionPanelOptions { Duration time.Duration (Duration is how long a panel takes to swap in; 260ms when zero.); Slide float32 (Slide is how far the incoming panel rises into place; one space unit when zero.); Blur bool (Blur sharpens the incoming panel from blurred as it settles in.) }`

### `type TypewriterOptions { Every time.Duration (Every is the time per letter; 50 ms.) }`

### `type VerticalMarqueeOptions { Height float32 (Height is the window shown; t.Space(40) when zero.); Speed float32 (Speed is DIPs per second; t.Space(6) when zero.) }`

### `type WordRotateOptions { Every time.Duration (Every is how long each word shows; 2 s.); FontSize float32 (FontSize is the word size; the theme root size when zero.); FontWeight int (FontWeight is the word weight; 500 when zero.); Color ui.Color (Color is the word tone; the theme text token when zero.) }`

## 常量

### `BlurBottom BlurDirection`

### `BlurLeft BlurDirection`

### `BlurRight BlurDirection`

### `BlurTop BlurDirection`

### `Bottom Side`

### `End `

### `ShimmerBand TextShimmerVariant`

ShimmerBand slides a bright clipped band left to right; the default.

### `ShimmerWave `

ShimmerWave brightens, lifts and scales each glyph as a wave passes.

### `Start `

### `Top `

