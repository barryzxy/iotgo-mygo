# health

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `ActivityRings(rings [3]Ring; o ActivityRingsOptions) ui.Element`

ActivityRings closes three nested rings toward their goals.

### `BMI(kg float64; meters float64; o BMIOptions) ui.Element`

BMI places body mass index on a 15–40 band scale.

### `BodyMap(region *int; o BodyMapOptions) ui.Element`

BodyMap 在正面身形上选一块区域；提示音是 Select。

### `Breathe(running *bool; o BreatheOptions) ui.Element`

Breathe grows and shrinks a circle with breath; cue Tap.

### `Calories[V kit.IntValue](eaten V; burned int; goal int; o CaloriesOptions) ui.Element`

Calories rings what is left after eaten and burned.

### `Cycle[V kit.IntValue](day V; length int; o CycleOptions) ui.Element`

Cycle marks today on a ring of the cycle's days.

### `GoalStreak(days []bool; o GoalStreakOptions) ui.Element`

GoalStreak counts days in a row a goal was met.

### `Habits(habits []string; days []string; done *[][]bool; o HabitsOptions) ui.Element`

Habits toggles habits by day with streaks; cue Toggle.

### `HeartRate[V kit.IntValue](bpm V; samples []int; o HeartRateOptions) ui.Element`

HeartRate beats at bpm over a line of recent samples.

### `Intervals(work time.Duration; rest time.Duration; rounds int; o IntervalsOptions) ui.Element`

Intervals alternates work and rest for rounds; cue Notify.

### `Macros(macros [3]Macro; o MacrosOptions) ui.Element`

Macros shows protein, carbs and fat with an energy split.

### `Meal(d Dish; o MealOptions) ui.Element`

Meal shows a meal with its photo, energy and nutrients.

### `Medication(doses *[]Dose; o MedicationOptions) ui.Element`

Medication 列出各次服药并标出已服；提示音是 Toggle。

### `Mood(week []MoodDay; mood *int; o MoodOptions) ui.Element`

Mood 在一周之下选今天的心情；提示音是 Select。

### `Sleep(spans []SleepSpan; o SleepOptions) ui.Element`

Sleep 把夜里的各阶段画成阶梯状的条。

### `Steps[V kit.IntValue](steps V; goal int; o StepsOptions) ui.Element`

Steps shows a step count toward a daily goal.

### `Vitals(vitals []Vital; o VitalsOptions) ui.Element`

Vitals lays readings out as tiles marked by range.

### `Water(glasses *int; goal int; o WaterOptions) ui.Element`

Water fills glasses toward a goal; cue Pop.

### `Weight(points []WeightPoint; o WeightOptions) ui.Element`

Weight 画体重的走势，带着涨跌幅与目标线。

### `Workout(s Session; o WorkoutOptions) ui.Element`

Workout shows a finished workout with its stats.

## 类型

### `type ActivityRingsOptions { Of string }`

### `type BMIOptions { Title string; Bands [4]string }`

### `type BodyMapOptions { Title, Prompt string; Names [7]string }`

### `type BreatheOptions { Inhale, Hold, Exhale time.Duration; In, Held, Out, Ready, Start, Stop string }`

### `type CaloriesOptions { Title, Left, Over, Eaten, Burned, Goal, Unit string }`

### `type CycleOptions { Title, Day, Next, Tomorrow string; Phases [4]string; Period int }`

### `type Dish { Name, Kind, At string; Calories int; Protein, Carbs, Fat int; Items []string; Photo ui.ImageSource }`

### `type Dose { Name, Amount, At string; Taken bool }`

### `type GoalStreakOptions { Title, Day, Days, Best, Met, Missed string }`

### `type HabitsOptions { Title, Cell, Streak string }`

### `type HeartRateOptions { Title, Unit, Range string; Zones [3]string }`

### `type IntervalsOptions { Work, Rest, Round, Start, Pause, Reset, Done string }`

### `type Macro { Grams, Goal int }`

### `type MacrosOptions { Title, Of, Share string; Names [3]string }`

### `type MealOptions { Kcal, Grams string; Names [3]string }`

### `type MedicationOptions { Title, Count, Mark, Done string }`

### `type MoodDay { Label string; Mood int }`

### `type MoodOptions { Title, Prompt string; Names [5]string }`

### `type Range { int }`

### `type Ring { Label, Unit string; Value, Goal int }`

### `type Session { Kind, Icon string; When time.Time; Minutes, Calories int; Kilometers float64; HeartRate int }`

### `type SleepOptions { Title, Asleep, Span, Short, Clock string; Names [4]string; Start time.Time }`

### `type SleepSpan { Stage Stage; Minutes int }`

### `type Stage { int }`

### `type StepsOptions { Title, Of, Left, Done string; Week []int; Days []string }`

### `type Vital { Name, Value, Unit, Icon string; Range Range }`

### `type VitalsOptions { Title string; Ranges [3]string }`

### `type WaterOptions { Title, Of, Glass, Add string; Size int }`

### `type WeightOptions { Title, Unit, Change, Target string; Goal float64 }`

### `type WeightPoint { Label string; Value float64 }`

### `type WorkoutOptions { Date, Time, Distance, Energy, Heart, Pace string; Units [6]string }`

## 常量

### `Awake Stage`

### `Deep `

### `High `

### `InRange Range`

### `Light `

### `Low `

### `REM `

