# kit

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Arrive(e ui.Element; from style.Transform; delay time.Duration) ui.Element`

// Arrive 在元素出现时从姿态缓动到静止，

### `ArriveFade(e ui.Element; from style.Transform; fade float32; delay time.Duration) ui.Element`

ArriveFade 是 Arrive 的局部淡入：元素从 1-fade 不透明起步。

### `Card() ui.Element`

Card 返回共用卡片面。

### `Change(e ui.Element; cue sound.Cue; fn func()) ui.Element`

Change 在 e 的值变化时播放 cue 并执行 fn。

### `Chip[V ui.StringValue](text V; ink s.Color) ui.Element`

Chip 是小着色胶囊；新文字交叉淡入。

### `Click(e ui.Element; cue sound.Cue; fn func()) ui.Element`

Click 在 e 被点击时播放 cue 并执行 fn。

### `Lift(e ui.Element) ui.Element`

Lift 在悬停时把 e 抬高 2 DIP。

### `Muted[V ui.StringValue](s V) ui.Element`

Muted 返回次要文字。

### `Numeric[V ui.StringValue](s V) ui.Element`

Numeric 返回数字随变化滚动的文字。

### `Press(e ui.Element) ui.Element`

Press 在按下时缩小 e。

### `Stagger(list ui.Element; row ui.Element; i int) ui.Element`

Stagger 让一行按索引错开入场。

## 函数

### `Busy() bool`

Busy 报告本窗口是否还有经 TrackOpen 登记的弹层开着。在 Hold 的 key 里读它，

### `CardHead(glyph string; title string; trailing func()) `

CardHead 是卡片标题行：图标、标题、尾部。

### `Cycle(period time.Duration) func(p *ui.Painter) float32`

// Cycle 给 Draw 回调提供循环相位。

### `EveryTick(fn func()) `

EveryTick 立即并以约 16 ms 间隔运行 fn，直到组件卸载。

### `Hold[K comparable](get func() K) func() K`

Hold 包住 DynamicOn 的 key：弹层开着时一直交回上一格的值，Memo 认为没变，

### `Hover(el ui.Element) *ui.Signal[bool]`

Hover 以 signal 报告指针是否在 el 上，供视图绑定。

### `IndexFold(s string; q string) int, int`

IndexFold 在 s 中忽略大小写找 q，返回字节界。

### `Inside(radius float32; fn func(p *ui.Painter, r ui.Rect)) func(p *ui.Painter, r ui.Rect)`

Inside 按 radius 圆角裁剪 fn 到其盒子。

### `Log(component string; event string; args ...any) `

Log 在 debug 级别记录组件状态变化。

### `Marked(t *ui.Theme; s string; lo int; hi int) []ui.Span`

Marked 用 accent 把 s 的 lo..hi 加粗。

### `Mirror[T comparable](get func() T) *ui.Signal[T]`

Mirror 把一只能现问的读接成信号：装配时取一次，之后每 tick 再问，变了才 Set。

### `MirrorPtr[T comparable](ptr *T) *ui.Signal[T]`

MirrorPtr 是 Mirror 对着宿主指针的样子：轮询把宿主的写接进信号，信号变了写回

### `PeekBusy() bool`

PeekBusy 是 Busy 的不订阅版，给 redraw / 日志这种不在装配体里的调用。

### `Pressed(el ui.Element) *ui.Signal[bool]`

Pressed 是按压版的 Hover，供按住时内收样式用。

### `Ramp(d time.Duration; ease ui.Easing) func(p *ui.Painter) float32`

Ramp 给 Draw 回调提供一次性入场进度。

### `Read[V ui.StringValue](v V) func() string`

Read 把任意 ui.StringValue 收成 getter。

### `ReadCount[V CountValue](v V) func() int64`

ReadCount 把 CountValue 收成 getter，同 Read。

### `ReadInt[V IntValue](v V) func() int`

ReadInt 把 IntValue 收成 getter，同 Read。

### `ReadNum[V ui.FloatValue](v V) func() float64`

ReadNum 把 ui.FloatValue 收成 getter，同 Read 处理字符串。

### `ReadSpan[V SpanValue](v V) func() time.Duration`

ReadSpan 把 SpanValue 收成 getter，同 Read。

### `ReadTime[V TimeValue](v V) func() time.Time`

ReadTime 把 TimeValue 收成 getter，同 Read。

### `Resting(e ui.Element) bool`

Resting 报告 e 已静止不再运动。

### `Settle(e ui.Element; used []float32; read func() []float32) `

Settle 在 e 的布局读数与所用值不同时再要一帧。

### `Shade(a float32) style.Color`

Shade 为 alpha a 的黑色，用于阴影。

### `Slide[V IntValue](key V; content func()) `

Slide 为 content 设 key，向移入侧滑入。

### `TrackOpen(open *ui.Signal[bool]) `

TrackOpen 把一根开合信号算进本窗口的 Busy。choice.Select、overlay 菜单在造出 open

### `WhenMoved[V comparable](get func() V; fn func(v was V)) `

WhenMoved 在 get 的值真变时运行 fn，而在装配

## 类型

### `type CountValue { interface{} }`

### `type IntValue { interface{} }`

### `type SpanValue { interface{} }`

### `type TimeValue { interface{} }`

