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

### `Breathe(c *ui.Context, content func())`

Breathe pulses the opacity of content in a loop.

### `CardStack(c *ui.Context, n int; top *int; card func(i int); o CardStackOptions)`

CardStack stacks cards; drag the top away for the next.

### `CrossFade(c *ui.Context, showB bool; a func(); b func())`

CrossFade shows a or b, fading one into the other.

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

### `Magnet(c *ui.Context, content func())`

Magnet pulls content toward the pointer while it is near.

### `Magnify(c *ui.Context, items []MagnifyItem; picked *int)`

Magnify scales icons by pointer distance; a click picks one.

### `Marquee(c *ui.Context, o MarqueeOptions; content func())`

Marquee loops a row of content; hover pauses it.

### `Morph(c *ui.Context, label string; open *bool; content func())`

Morph springs between a dot and a card on click.

### `NumberTicker(c *ui.Context, value float64; o NumberTickerOptions)`

NumberTicker counts to value with easing, from where it shows.

### `Orbit(c *ui.Context, n int; item func(i int); o OrbitOptions)`

Orbit circles n items around a center.

### `Parallax(c *ui.Context, depths []float32; layer func(i int); o ParallaxOptions)`

Parallax moves each layer against the pointer by its depth.

### `Presence(c *ui.Context, shown bool; content func())`

Presence scales and fades content in and out.

### `PullRefresh(c *ui.Context, refreshing *bool; o PullRefreshOptions; content func())`

PullRefresh sets refreshing when content is pulled past a threshold.

### `Rings(c *ui.Context, o RingsOptions)`

Rings sends fading rings out from a center.

### `RollingDigits(c *ui.Context, value int64)`

RollingDigits shows value in large digits that roll on change.

### `ScaleIn(c *ui.Context, content func())`

ScaleIn grows content in from 0.9 on first build.

### `Scramble(c *ui.Context, text string; o ScrambleOptions)`

Scramble settles random letters on text, left to right.

### `ScrollFade(c *ui.Context, state *ui.ScrollState; o ScrollFadeOptions; content func())`

ScrollFade fades content as state scrolls past it.

### `ScrollProgress(c *ui.Context, label string; state *ui.ScrollState)`

ScrollProgress is a bar that fills as state scrolls down.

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

### `Stagger(c *ui.Context, n int; item func(i int); o StaggerOptions)`

Stagger builds n items, each arriving a step later.

### `Sweep(c *ui.Context, run uint64; text string)`

Sweep marks text on first build and each run change.

### `SwipeActions(c *ui.Context, actions []string; chosen *int; content func())`

SwipeActions reveals actions when its row is dragged aside.

### `TextShimmer(c *ui.Context, text string)`

TextShimmer loops a bright band over muted text.

### `Throwable(c *ui.Context, label string; slot *int; o ThrowableOptions)`

Throwable is a tile thrown along slots, landing in one.

### `TiltCard(c *ui.Context, content func())`

TiltCard tilts toward the pointer, then springs flat.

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

### `type CardStackOptions { Empty string (Empty shows once every card is gone; "No more cards".) }`

### `type FollowerOptions { Height float32 (Height is the area's height; t.Space(40) when zero.) }`

### `type MagnifyItem { Icon, Label string }`

### `type MarqueeOptions { Speed float32 (Speed is DIPs per second; t.Space(10) when zero.) }`

### `type NumberTickerOptions { From float64 (From is where the first count starts.); Format string (Format writes the number; "%.0f" when empty.) }`

### `type OrbitOptions { Radius float32 (Radius is the path's radius; t.Space(12) when zero.) }`

### `type ParallaxOptions { Height float32 (Height is the scene's height; t.Space(40) when zero.) }`

### `type PullRefreshOptions { Pull, Release, Busy string (Pull, Release and Busy name each stage; English when empty.) }`

### `type RingsOptions { Count int (Count is how many rings travel at once; 3.) }`

### `type ScrambleOptions { Glyphs string (Glyphs are drawn while letters scramble; A–Z and 0–9.) }`

### `type ScrollFadeOptions { Distance float32 (Distance is how far the scroll goes until gone; t.Space(20).) }`

### `type SequenceOptions { Action string (Action labels the button; "Continue" when empty.) }`

### `type SharedMoveOptions { Back string (Back labels the button closing the detail; "Back" when empty.) }`

### `type ShuffleOptions { Label string (Label names the shuffle button; "Shuffle" when empty.) }`

### `type Side { int }`

### `type SlideInOptions { From Side (From is the edge content comes from; Bottom when zero.) }`

### `type StaggerOptions { Step time.Duration (Step delays each item after the one before; 40 ms.) }`

### `type ThrowableOptions { Slots int (Slots is how many places the tile can land; 3.) }`

### `type TypewriterOptions { Every time.Duration (Every is the time per letter; 50 ms.) }`

### `type VerticalMarqueeOptions { Height float32 (Height is the window shown; t.Space(40) when zero.); Speed float32 (Speed is DIPs per second; t.Space(6) when zero.) }`

### `type WordRotateOptions { Every time.Duration (Every is how long each word shows; 2 s.) }`

## 常量

### `Bottom Side`

### `End `

### `Start `

### `Top `

