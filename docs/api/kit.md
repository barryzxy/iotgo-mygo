# kit

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Card(c *ui.Context, )`

Card returns the shared card surface.

### `CardHead(c *ui.Context, glyph string; title string; trailing func())`

CardHead is a card's title row: icon, title, then trailing.

### `Chip(c *ui.Context, text string; ink ui.Color)`

Chip is a small tinted pill; new text cross-fades.

### `Muted(c *ui.Context, s string)`

Muted returns secondary text.

### `Numeric(c *ui.Context, s string)`

Numeric returns text whose digits roll on change.

### `Settle(c *ui.Context, e ui.Element; used []float32; read func() []float32)`

Settle rebuilds when e's laid-out read differs from used.

### `Slide(c *ui.Context, key int; content func())`

Slide keys content, sliding in toward the side moved to.

### `Stagger(c *ui.Context, list ui.Element; row ui.Element; i int)`

Stagger arrives a row, staggered while its list is young.

## 函数

### `Arrive(e ui.Element; from ui.Pose; delay time.Duration) ui.Element`

Arrive eases from a pose to rest on first build.

### `Changed(e ui.Element; cue sound.Cue) bool`

Changed reports e.Changed and plays cue when true.

### `Clicked(e ui.Element; cue sound.Cue) bool`

Clicked reports e.Clicked and plays cue when true.

### `IndexFold(s string; q string) int, int`

IndexFold finds q in s ignoring case, as byte bounds.

### `Inside(radius float32; fn func(p *ui.Painter, r ui.Rect)) func(p *ui.Painter, r ui.Rect)`

Inside clips fn to its box rounded by radius.

### `Lift(e ui.Element) ui.Element`

Lift raises e 2 DIP while it is hovered.

### `Log(component string; event string; args ...any) `

Log records a component state change at debug level.

### `Marked(t *ui.Theme; s string; lo int; hi int) []ui.Span`

Marked spans s with lo..hi bold in the accent.

### `Press(e ui.Element) ui.Element`

Press shrinks e while it is pressed.

### `Resting(e ui.Element) bool`

Resting reports e let go and still.

### `Shade(a float32) ui.Color`

Shade is black at alpha a, for shadows.

