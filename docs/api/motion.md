# motion

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `ArcCounter(label string; value float64; total float64; o ArcCounterOptions) ui.Element`

ArcCounter draws an arc to value of total, counting inside.

### `ArriveList(read func() []string) ui.Element`

ArriveList slides new items in; the rest make room.

### `Beat(content func()) ui.Element`

Beat scales content like a heartbeat in a loop.

### `BlurIn(content func()) ui.Element`

BlurIn sharpens content from a blur on first build.

### `Bob(content func()) ui.Element`

Bob floats content up and down in a loop.

### `BorderTrail(o BorderTrailOptions; content func()) ui.Element`

BorderTrail wraps content in a card with one luminous comet gliding

### `Breathe(content func()) ui.Element`

Breathe pulses the opacity of content in a loop.

### `CardStack(n int; top *ui.Signal[int]; card func(i int); o CardStackOptions) ui.Element`

CardStack stacks cards; drag the top away for the next.

### `CrossFade(showB *ui.Signal[bool]; a func(); b func()) ui.Element`

CrossFade shows a or b, fading one into the other.

### `CursorFollower(stage func(); badge func(); o CursorFollowerOptions) ui.Element`

CursorFollower floats a badge over the pointer while hovered.

### `DrawCheck(label string; run *ui.Signal[uint64]) ui.Element`

DrawCheck draws a check stroke each time run changes.

### `Expand(content func()) ui.Element`

Expand animates its height to fit content as content changes.

### `FadeIn(run *ui.Signal[uint64]; content func()) ui.Element`

FadeIn fades content in when built and when run changes.

### `FlipCard(label string; flipped *ui.Signal[bool]; front func(); back func()) ui.Element`

FlipCard shows front or back; a click turns it over.

### `FlipIn(content func()) ui.Element`

FlipIn turns content in about its top edge.

### `Follower(o FollowerOptions) ui.Element`

Follower's dot trails the pointer on a spring.

### `HoverZoom(content func()) ui.Element`

HoverZoom scales content inside a clip while hovered.

### `IconSwap(name string) ui.Element`

IconSwap shows the named Lucide icon, swapping in on change.

### `Jump(run *ui.Signal[uint64]; content func()) ui.Element`

Jump bounces content once each time run changes.

### `KeyPath() ui.Element`

KeyPath loops a dot around a rectangle of keyframes.

### `LetterPull(text string) ui.Element`

LetterPull drops the letters of text in from above, staggered.

### `Magnet(content func(); o MagnetOptions) ui.Element`

// Magnet pulls content toward the pointer while it is near and springs it

### `Magnify(items []MagnifyItem; picked *int; o MagnifyOptions) ui.Element`

Magnify scales icons by pointer distance; a click picks one.

### `Marquee(o MarqueeOptions; content func()) ui.Element`

Marquee loops a row of content; hover pauses it.

### `Morph(label string; open *bool; content func()) ui.Element`

Morph springs between a dot and a card on click.

### `MorphingDialog(open *bool; triggerCard func(); body func(); o MorphingDialogOptions) ui.Element`

MorphingDialog is a clickable preview card that springs open into a centered modal.

### `MorphingPopover(open *bool; triggerLabel string; content func(); o MorphingPopoverOptions) ui.Element`

MorphingPopover is a compact trigger that springs open into a floating panel.

### `NumberFlip(o NumberFlipOptions) ui.Element`

NumberFlip rolls a value to a new one: differing characters slide.

### `NumberTicker(read func() float64; o NumberTickerOptions) ui.Element`

NumberTicker counts to value with easing, from where it shows.

### `Orbit(n int; item func(i int); o OrbitOptions) ui.Element`

Orbit circles n items around a center.

### `Parallax(depths []float32; layer func(i int); o ParallaxOptions) ui.Element`

Parallax moves each layer against the pointer by its depth.

### `Presence(shown *ui.Signal[bool]; content func()) ui.Element`

Presence scales and fades content in and out.

### `ProgressiveBlur(media func(); overlay func(); o ProgressiveBlurOptions) ui.Element`

ProgressiveBlur lays a stepped frosted scrim along one edge of a media box so

### `PullRefresh(refreshing *bool; o PullRefreshOptions; content func()) ui.Element`

PullRefresh sets refreshing when content is pulled past a threshold.

### `Rings(o RingsOptions) ui.Element`

Rings sends fading rings out from a center.

### `RollingDigits(read func() int64) ui.Element`

RollingDigits shows value in large digits that roll on change.

### `ScaleIn(content func()) ui.Element`

ScaleIn grows content in from 0.9 on first build.

### `Scramble(text string; o ScrambleOptions) ui.Element`

Scramble decodes text left to right with random glyphs until settled.

### `ScrollFade(state *ui.ScrollState; o ScrollFadeOptions; content func()) ui.Element`

ScrollFade fades content as state scrolls past it.

### `ScrollProgress(label string; state *ui.ScrollState; o ScrollProgressOptions) ui.Element`

ScrollProgress is a bar that fills as state scrolls down.

### `ScrollReveal(n int; row func(i int)) ui.Element`

ScrollReveal raises each row in as it first shows.

### `Sequence(run *ui.Signal[uint64]; title string; body string; o SequenceOptions) ui.Element`

Sequence brings in title, body, action in turn; run replays.

### `Shake(run *ui.Signal[uint64]; content func()) ui.Element`

Shake shakes content sideways each time run changes.

### `SharedMove(items []string; open *ui.Signal[int]; detail func(i int); o SharedMoveOptions) ui.Element`

SharedMove flies a list item into its detail and back.

### `Shuffle(items []string; o ShuffleOptions) ui.Element`

Shuffle slides items to a new order on its button.

### `SlideIn(o SlideInOptions; content func()) ui.Element`

SlideIn slides content in from an edge on first build.

### `Spinning(content func()) ui.Element`

Spinning turns content continuously.

### `SpinningText(text string; o SpinningTextOptions) ui.Element`

SpinningText lays characters around a circle and rotates them together.

### `Stagger(n int; item func(i int); o StaggerOptions) ui.Element`

Stagger builds n items, each arriving a step later.

### `Sweep(run *ui.Signal[uint64]; text string) ui.Element`

Sweep marks text on first build and each run change.

### `SwipeActions(actions []string; chosen *int; content func()) ui.Element`

SwipeActions reveals actions when its row is dragged aside.

### `TextMorph(read func() string; o TextMorphOptions) ui.Element`

TextMorph slides shared characters to new spots while others cross-fade.

### `TextRoll(text string; o TextRollOptions) ui.Element`

TextRoll runs a dual-layer staggered vertical character wave.

### `TextShimmer(text string; o TextShimmerOptions) ui.Element`

TextShimmer loops a bright band over muted text.

### `Throwable(label string; slot *ui.Signal[int]; o ThrowableOptions) ui.Element`

Throwable is a tile thrown along slots, landing in one.

### `TiltCard(content func(); o TiltCardOptions) ui.Element`

TiltCard tilts toward the pointer, then springs flat.

### `ToolbarDynamic(query *string; o ToolbarDynamicOptions) ui.Element`

ToolbarDynamic is a compact pill that springs wider into a live search bar.

### `ToolbarExpandable(items []ToolbarItem; activeIndex *int; o ToolbarExpandableOptions) ui.Element`

ToolbarExpandable draws an icon bar with an expanding drawer panel.

### `TransitionPanel(active *ui.Signal[int]; panels []func(); o TransitionPanelOptions) ui.Element`

TransitionPanel shows panels[active] and crossfades plus slides whenever the index changes.

### `Typewriter(read func() string; o TypewriterOptions) ui.Element`

Typewriter types text letter by letter, ticking per word.

### `UnderlineGrow(text string) ui.Element`

UnderlineGrow grows an underline under text while hovered.

### `VerticalMarquee(o VerticalMarqueeOptions; content func()) ui.Element`

VerticalMarquee loops a column of content; hover pauses it.

### `WaveText(text string) ui.Element`

WaveText bobs the letters of text in a travelling wave.

### `Wiggle(run *ui.Signal[uint64]; content func()) ui.Element`

Wiggle rocks content a few degrees each time run changes.

### `Wipe(run *ui.Signal[uint64]; text string) ui.Element`

Wipe reveals text by a moving clip; run replays it.

### `WordFade(text string) ui.Element`

WordFade fades the words of text in one after another.

### `WordRotate(words []string; o WordRotateOptions) ui.Element`

WordRotate cycles words, each sliding up; Changed marks rotations.

## 类型

### `type ArcCounterOptions { Format string }`

### `type BlurDirection { string }`

### `type BorderTrailOptions { Duration time.Duration (Duration is one full loop of the comet around the border.); BorderWidth float32 (BorderWidth is the hairline thickness in DIPs.); Radius float32 (Radius is the card's corner radius; zero follows the theme.); Padding float32 (Padding is the inner gap between border and content.); TrailColor s.Color (TrailColor is the comet body; zero takes the theme border.); PeakColor s.Color (PeakColor is the comet head; zero takes the theme text ink.); Background s.Color (Background is the card fill; zero takes the theme surface.); Reverse bool (Reverse sends the comet counter-clockwise.) }`

### `type CardStackOptions { Empty string (Empty shows once every card is gone; "No more cards".) }`

### `type CursorFollowerOptions { Height float32; Radius float32; OffsetX, OffsetY float32; Stiffness, Damping, Mass float64 }`

### `type FollowerOptions { Height float32 }`

### `type MagnetOptions { Intensity float32; Range float32; Stiffness, Damping, Mass float64 }`

### `type MagnifyItem { Icon, Label string }`

### `type MagnifyOptions { Peak float32; Window float32; Indicator bool }`

### `type MarqueeOptions { Speed float32 (Speed is DIPs per second; t.Space(10) when zero.) }`

### `type MorphingDialogOptions { ModalWidth float32; Radius float32; Stiffness, Damping, Mass float64 }`

### `type MorphingPopoverOptions { Width float32; Radius float32; Stiffness, Damping, Mass float64 }`

### `type NumberFlipOptions { Value string; Role theme.Role; Color s.Color; Label string }`

### `type NumberTickerOptions { From float64; Format string; Group bool }`

### `type OrbitOptions { Radius float32 }`

### `type ParallaxOptions { Height float32 }`

### `type ProgressiveBlurOptions { Direction BlurDirection (Direction is the edge the blur runs along; bottom when empty.); Layers int (Layers is how many stacked blur steps; 6 when zero.); BlurIntensity float32 (BlurIntensity scales each layer's blur; 1.6 when zero.); Coverage float32 (Coverage is the fraction of the box the scrim spans; 0.52 when zero.); Tint s.Color (Tint is the scrim colour; a near-opaque surface tone when zero.); Radius float32 (Radius rounds the stage; 12 when zero.) }`

### `type PullRefreshOptions { Pull, Release, Busy string }`

### `type RingsOptions { Count int }`

### `type ScrambleOptions { Glyphs string; Duration time.Duration; Speed time.Duration; Trigger int; Color s.Color; ScrambleColor s.Color }`

### `type ScrollFadeOptions { Distance float32 (Distance is how far the scroll goes until gone; t.Space(20).) }`

### `type ScrollProgressOptions { Height, Radius float32; Color, TrackColor s.Color; Stiffness, Damping, Mass float64 }`

### `type SequenceOptions { Action string (Action labels the button; "Continue" when empty.) }`

### `type SharedMoveOptions { Back string }`

### `type ShuffleOptions { Label string }`

### `type Side { int }`

### `type SlideInOptions { From Side (From is the edge content comes from; Bottom when zero.) }`

### `type SpinningTextOptions { Duration time.Duration (Duration is one full revolution of the ring.); Radius float32 (Radius is the circle the glyphs sit on, in DIPs.); FontSize float32 (FontSize is each glyph's size; zero uses twelve.); FontWeight int (FontWeight is each glyph's weight; zero uses five hundred.); Color s.Color (Color is the glyph ink; zero takes the theme text.); Reverse bool (Reverse turns the ring counter-clockwise.) }`

### `type StaggerOptions { Step time.Duration }`

### `type TextMorphOptions { Duration time.Duration; FontSize float32; FontWeight int; Color s.Color }`

### `type TextRollOptions { Duration time.Duration; Stagger time.Duration; Trigger int; FontSize float32; FontWeight int; Color s.Color }`

### `type TextShimmerOptions { Duration time.Duration; BaseColor s.Color; HighlightColor s.Color; Variant TextShimmerVariant }`

### `type TextShimmerVariant { uint8 }`

### `type ThrowableOptions { Slots int }`

### `type TiltCardOptions { RotationFactor float32; Perspective float32; HoverScale float32; IsReverse bool; Stiffness, Damping, Mass float64 }`

### `type ToolbarDynamicOptions { Placeholder string; CompactWidth float32; ExpandedWidth float32; Open *bool; UserIcon *ui.SVG; SearchIcon *ui.SVG; BackIcon *ui.SVG; Stiffness float64; Damping float64; Mass float64 }`

### `type ToolbarExpandableOptions { Width, PanelHeight float32; Stiffness, Damping, Mass float64 }`

### `type ToolbarItem { ID, Label, Glyph string; Icon *ui.SVG; Content func() }`

### `type TransitionPanelOptions { Duration time.Duration; Slide float32; Blur bool }`

### `type TypewriterOptions { Every time.Duration }`

### `type VerticalMarqueeOptions { Height float32 (Height is the window shown; t.Space(40) when zero.); Speed float32 (Speed is DIPs per second; t.Space(6) when zero.) }`

### `type WordRotateOptions { Every time.Duration; FontSize float32; FontWeight int; Color s.Color }`

## 常量

### `BlurBottom BlurDirection`

### `BlurLeft BlurDirection`

### `BlurRight BlurDirection`

### `BlurTop BlurDirection`

### `Bottom Side`

### `End `

### `ShimmerBand TextShimmerVariant`

### `ShimmerWave `

### `Start `

### `Top `

