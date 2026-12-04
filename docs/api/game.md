# game

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Achievements(c *ui.Context, list []Achievement; o AchievementsOptions)`

Achievements lists locked and unlocked achievements.

### `Character(c *ui.Context, h Hero; o CharacterOptions)`

Character is a character card with level, points and stats.

### `ChessClock(c *ui.Context, left *[2]time.Duration; turn *int; o ChessClockOptions)`

ChessClock runs one side's clock; turn -1 pauses; cue Tick.

### `Coin(c *ui.Context, heads *bool; o CoinOptions)`

Coin flips a coin edge over edge; cue Pop.

### `Combo(c *ui.Context, count int; o ComboOptions)`

Combo shows a bouncing count; losing it shows a note.

### `DailyReward(c *ui.Context, rewards []Reward; claimed *int; o DailyRewardOptions)`

DailyReward shows days of rewards; claiming today's plays Success.

### `Dice(c *ui.Context, faces *[]int; o DiceOptions)`

Dice rolls one to six dice that tumble; cue Drop.

### `Hand(c *ui.Context, cards []Card; picked *int; o HandOptions)`

Hand fans cards; hover lifts; clicks pick one; cue Swipe.

### `HealthBar(c *ui.Context, hp int; most int; o HealthBarOptions)`

HealthBar shows hit points; damage leaves a trail that drains.

### `Hearts(c *ui.Context, lives int; most int; o HeartsOptions)`

Hearts shows lives; a lost heart breaks apart.

### `Inventory(c *ui.Context, slots *[]Item; o InventoryOptions)`

Inventory is a slot grid; dragging swaps slots; cue Drop.

### `ItemTip(c *ui.Context, it ItemDetail; o ItemTipOptions)`

ItemTip is an item card with its stats.

### `Joystick(c *ui.Context, x *float32; y *float32; o JoystickOptions)`

Joystick drags a thumb in a circle; release springs home.

### `Leaderboard(c *ui.Context, players []Player; o LeaderboardOptions)`

Leaderboard ranks players by score with movement arrows.

### `LevelPick(c *ui.Context, levels []Level; picked *int; o LevelPickOptions)`

LevelPick is a grid of starred levels; cue Select.

### `Lobby(c *ui.Context, players []Seat; seats int; o LobbyOptions)`

Lobby lists players with ready marks and empty seats.

### `Loot(c *ui.Context, items []Item; opened *bool; o LootOptions)`

Loot is a chest that opens to items; cue Pop.

### `Memory(c *ui.Context, faces []string; matched *[]bool; o MemoryOptions)`

Memory turns cards to find pairs; cues Swipe, Success.

### `PlayingCard(c *ui.Context, k Card; up *bool; o PlayingCardOptions)`

PlayingCard flips over on a click; cue Swipe.

### `Quests(c *ui.Context, quests []Quest; tracked *string; o QuestsOptions)`

Quests is a quest log; tracking plays Select.

### `ReadyCheck(c *ui.Context, others []Seat; ready *bool; o ReadyCheckOptions)`

ReadyCheck toggles your ready mark beside the others'; cue Select.

### `Scoreboard(c *ui.Context, teams *[2]Team; o ScoreboardOptions)`

Scoreboard shows two scores that roll and bump; cue Pop.

### `SkillTree(c *ui.Context, skills []Skill; learned *[]string; points *int; o SkillTreeOptions)`

SkillTree unlocks skills along their links; cue Success.

### `SlidePuzzle(c *ui.Context, tiles *[]int; o SlidePuzzleOptions)`

SlidePuzzle slides tiles into the 0 gap; cues Tick, Success.

### `SlotMachine(c *ui.Context, symbols []string; reels *[3]int; o SlotMachineOptions)`

SlotMachine spins three reels; each stop plays Tick.

### `SpinWheel(c *ui.Context, slices []string; picked *int; o SpinWheelOptions)`

SpinWheel spins to a random slice; cue Tick per slice.

### `StatPoints(c *ui.Context, stats *[]Stat; points *int; o StatPointsOptions)`

StatPoints spends points, never below start values; cue Tick.

### `TicTacToe(c *ui.Context, board *[9]Mark; o TicTacToeOptions)`

TicTacToe draws its win line; cues Pop, Success.

### `TurnTimer(c *ui.Context, player string; deadline time.Time; total time.Duration; o TurnTimerOptions)`

TurnTimer drains a ring; nearing deadline plays Warning once.

### `XPBar(c *ui.Context, level int; xp int64; need int64; o XPBarOptions)`

XPBar shows level progress; a new level plays Success.

## 类型

### `type Achievement { Name, Text, Icon, When string; Goal, Progress int; Unlocked bool }`

### `type AchievementsOptions { Title, Count, Progress string }`

### `type Card { Rank string; Suit Suit }`

### `type CharacterOptions { Level, HP, MP, Points string }`

### `type ChessClockOptions { Names [2]string; Press, Pause, Flag string }`

### `type CoinOptions { Heads, Tails, Flip, Count string; Rand func(n int) int }`

### `type ComboOptions { Label, Times, Best, Lost string }`

### `type DailyRewardOptions { Title, Day, Claim, Done, Streak string }`

### `type DiceOptions { Roll, Total string; Rand func(n int) int }`

### `type HandOptions { Label string; Suits [4]string }`

### `type HealthBarOptions { Label, Count string }`

### `type HeartsOptions { Label string }`

### `type Hero { Name, Class string; Level int; HP, MaxHP int; MP, MaxMP int; Stats []Stat }`

### `type InventoryOptions { Title, Empty, Slot, Used string; Columns int }`

### `type Item { Name, Icon string; Count int; Rarity Rarity }`

### `type ItemDetail { Name, Kind, Icon, Text string; Rarity Rarity; Level int; Stats []Stat }`

### `type ItemTipOptions { Level string; Rarities [5]string }`

### `type JoystickOptions { Label string }`

### `type LeaderboardOptions { Title, New string }`

### `type Level { Name string; Stars int; Locked bool }`

### `type LevelPickOptions { Title, Label, Locked, Total string; Columns int }`

### `type LobbyOptions { Title, Count, Waiting, Host, Ready, NotReady string }`

### `type LootOptions { Open, Count string }`

### `type Mark { int }`

### `type MemoryOptions { Moves, Done, Hidden string; Columns int; Turns *int }`

### `type Player { Name string; Score int64; Prev int }`

### `type PlayingCardOptions { Label, Down string; Suits [4]string }`

### `type Quest { Title, Text, Reward string; Steps []QuestStep }`

### `type QuestStep { Text string; Done bool }`

### `type QuestsOptions { Title, Track, Untrack, Done, Steps string }`

### `type Rarity { int }`

### `type ReadyCheckOptions { Title, Ready, NotReady, Count, All string }`

### `type Reward { Icon, Amount string }`

### `type ScoreboardOptions { Period, Add, Point string }`

### `type Seat { Name string; Ready, Host bool }`

### `type Skill { ID, Name, Icon string; Requires []string; Cost int }`

### `type SkillTreeOptions { Title, Points, Learn, Learned, Cost string }`

### `type SlidePuzzleOptions { Moves, Solved, Tile string }`

### `type SlotMachineOptions { Spin, Win string; Rand func(n int) int }`

### `type SpinWheelOptions { Spin, Result string; Rand func(n int) int }`

### `type Stat { Name string; Value, Delta int }`

### `type StatPointsOptions { Title, Points, Raise, Lower string }`

### `type Suit { int }`

### `type Team { Name string; Score int }`

### `type TicTacToeOptions { Turn, Win, Draw, Reset, Cell, Taken string; Marks [2]string }`

### `type TurnTimerOptions { Turn, Over string; Warn time.Duration }`

### `type XPBarOptions { Level, XP, Up string }`

## 常量

### `Blank Mark`

### `Common Rarity`

### `Epic `

### `Legendary `

### `MarkO `

### `MarkX `

### `Rare `

### `SuitClubs `

### `SuitDiamonds `

### `SuitHearts `

### `SuitSpades Suit`

### `Uncommon `

