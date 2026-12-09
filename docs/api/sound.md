# sound

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 函数

### `Cues() []Cue`

Cues lists every cue in order.

### `Enabled() bool`

Enabled reports whether cues play.

### `Pieces() []Piece`

Pieces lists every drum piece in order.

### `Play(c Cue) `

Play records the cue and plays it when enabled.

### `PlayDrum(p Piece) `

PlayDrum records a Drum and plays the piece when enabled.

### `PlayNote(hz float64) `

PlayNote records a Note and plays hz when enabled.

### `Recent() []Cue`

Recent returns the last cues played or muted, oldest first.

### `ResetRecent() `

ResetRecent clears the play history so tests can baseline from quiet.

### `SetEnabled(on bool) `

SetEnabled turns every cue on or off.

### `SetVolume(v float64) `

SetVolume sets the gain of cues, from 0 to 1.

### `Volume() float64`

Volume returns the gain of cues.

## 类型

### `type Cue { uint8 }`

### `type Piece { uint8 }`

## 常量

### `Clap `

### `Close `

### `Delete `

### `Drop `

### `Drum `

### `Error `

### `Hat `

### `Kick Piece`

### `Note `

### `Notify `

### `Open `

### `Pop `

### `Select `

### `Send `

### `Snare `

### `Success `

### `Swipe `

### `Tap Cue`

### `Tick `

### `Toggle `

### `Tom `

### `Warning `

