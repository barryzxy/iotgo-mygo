# kit

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Arrive(e ui.Element; from style.Transform; delay time.Duration) ui.Element`

// Arrive eases from a pose to rest as the element appears, fading in

### `ArriveFade(e ui.Element; from style.Transform; fade float32; delay time.Duration) ui.Element`

ArriveFade is Arrive with a partial fade: the element starts at 1-fade opaque.

### `Card() ui.Element`

Card returns the shared card surface.

### `Change(e ui.Element; cue sound.Cue; fn func()) ui.Element`

Change plays cue and runs fn when e's value changed.

### `Click(e ui.Element; cue sound.Cue; fn func()) ui.Element`

Click plays cue and runs fn when e is clicked.

### `Lift(e ui.Element) ui.Element`

Lift raises e 2 DIP while it is hovered.

### `Press(e ui.Element) ui.Element`

Press shrinks e while it is pressed.

### `Stagger(list ui.Element; row ui.Element; i int) ui.Element`

Stagger arrives a row, staggered by its index.

## 函数

### `CardHead(glyph string; title string; trailing func()) `

CardHead is a card's title row: icon, title, then trailing.

### `Cycle(period time.Duration) func(p *ui.Painter) float32`

// Cycle returns a looping phase for a Draw callback: 0 to 1 every

### `EveryTick(fn func()) `

EveryTick runs fn now and about every 16 ms until the component unmounts.

### `Hover(el ui.Element) *ui.Signal[bool]`

Hover reports whether the pointer is over el, as a signal a view can bind.

### `IndexFold(s string; q string) int, int`

IndexFold finds q in s ignoring case, as byte bounds.

### `Inside(radius float32; fn func(p *ui.Painter, r ui.Rect)) func(p *ui.Painter, r ui.Rect)`

Inside clips fn to its box rounded by radius.

### `Log(component string; event string; args ...any) `

Log records a component state change at debug level.

### `Marked(t *ui.Theme; s string; lo int; hi int) []ui.Span`

Marked spans s with lo..hi bold in the accent.

### `Pressed(el ui.Element) *ui.Signal[bool]`

Pressed is Hover for the press state, for a style that leans in while held.

### `Ramp(d time.Duration; ease ui.Easing) func(p *ui.Painter) float32`

Ramp returns a one-shot entrance progress for a Draw callback: 0 at build, 1

### `Resting(e ui.Element) bool`

Resting reports e still and no longer moving.

### `Settle(e ui.Element; used []float32; read func() []float32) `

Settle asks for another paint when e's laid-out read differs from used.

### `Shade(a float32) style.Color`

Shade is black at alpha a, for shadows.

## 类型

### `type CountValue { interface{} }`

### `type IntValue { interface{} }`

### `type SpanValue { interface{} }`

### `type TimeValue { interface{} }`

