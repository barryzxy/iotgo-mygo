# game

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Achievements(list []Achievement; o AchievementsOptions) ui.Element`

Achievements lists locked and unlocked achievements.

### `Character(h Hero; o CharacterOptions) ui.Element`

Character is a character card with level, points and stats.

### `ChessClock(left *[2]time.Duration; turn *int; o ChessClockOptions) ui.Element`

ChessClock runs one side's clock; turn -1 pauses; cue Tick.

### `Coin(heads *bool; o CoinOptions) ui.Element`

Coin flips a coin edge over edge; cue Pop.

### `Combo(count *int; o ComboOptions) ui.Element`

Combo shows a bouncing count; losing it shows a note.

### `DailyReward(rewards []Reward; claimed *int; o DailyRewardOptions) ui.Element`

DailyReward shows days of rewards; claiming today's plays Success.

### `Dice(faces *[]int; o DiceOptions) ui.Element`

Dice rolls one to six dice that tumble; cue Drop.

### `Hand(cards []Card; picked *int; o HandOptions) ui.Element`

Hand fans cards; hover lifts; clicks pick one; cue Swipe.

### `HealthBar(hp *int; most int; o HealthBarOptions) ui.Element`

HealthBar shows hit points; damage leaves a trail that drains.

### `Hearts(lives int; most int; o HeartsOptions) ui.Element`

Hearts shows lives; a lost heart breaks apart.

### `Inventory(slots *[]Item; o InventoryOptions) ui.Element`

Inventory is a slot grid; dragging swaps slots; cue Drop.

### `ItemTip(it ItemDetail; o ItemTipOptions) ui.Element`

ItemTip is an item card with its stats.

### `Joystick(x *float32; y *float32; o JoystickOptions) ui.Element`

Joystick drags a thumb in a circle; release springs home.

### `Leaderboard(players []Player; o LeaderboardOptions) ui.Element`

Leaderboard ranks players by score with movement arrows.

### `LevelPick(levels []Level; picked *int; o LevelPickOptions) ui.Element`

LevelPick is a grid of starred levels; cue Select.

### `Lobby(players []Seat; seats int; o LobbyOptions) ui.Element`

Lobby lists players with ready marks and empty seats.

### `Loot(items []Item; opened *bool; o LootOptions) ui.Element`

Loot is a chest that opens to items; cue Pop.

### `Memory(faces []string; matched *[]bool; o MemoryOptions) ui.Element`

Memory turns cards to find pairs; cues Swipe, Success.

### `PlayingCard(k Card; up *bool; o PlayingCardOptions) ui.Element`

PlayingCard flips over on a click; cue Swipe.

### `Quests(quests []Quest; tracked *string; o QuestsOptions) ui.Element`

Quests is a quest log; tracking plays Select.

### `ReadyCheck(others []Seat; ready *bool; o ReadyCheckOptions) ui.Element`

ReadyCheck toggles your ready mark beside the others'; cue Select.

### `Scoreboard(teams *[2]Team; o ScoreboardOptions) ui.Element`

Scoreboard shows two scores that roll and bump; cue Pop.

### `SkillTree(skills []Skill; learned *[]string; points *int; o SkillTreeOptions) ui.Element`

SkillTree unlocks skills along their links; cue Success.

### `SlidePuzzle(tiles *[]int; o SlidePuzzleOptions) ui.Element`

SlidePuzzle slides tiles into the 0 gap; cues Tick, Success.

### `SlotMachine(symbols []string; reels *[3]int; o SlotMachineOptions) ui.Element`

SlotMachine spins three reels; each stop plays Tick.

### `SpinWheel(slices []string; picked *int; o SpinWheelOptions) ui.Element`

SpinWheel spins to a random slice; cue Tick per slice.

### `StatPoints(stats *[]Stat; points *int; o StatPointsOptions) ui.Element`

StatPoints spends points, never below start values; cue Tick.

### `TicTacToe(board *[9]Mark; o TicTacToeOptions) ui.Element`

TicTacToe draws its win line; cues Pop, Success.

### `TurnTimer(player string; deadline time.Time; total time.Duration; o TurnTimerOptions) ui.Element`

TurnTimer drains a ring; nearing deadline plays Warning once.

### `XPBar(level *int; xp *int64; need int64; o XPBarOptions) ui.Element`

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

