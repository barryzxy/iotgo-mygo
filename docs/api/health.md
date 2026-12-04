# health

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `ActivityRings(c *ui.Context, rings [3]Ring; o ActivityRingsOptions)`

ActivityRings closes three nested rings toward their goals.

### `BMI(c *ui.Context, kg float64; meters float64; o BMIOptions)`

BMI places body mass index on a 15–40 band scale.

### `BodyMap(c *ui.Context, region *int; o BodyMapOptions)`

BodyMap picks a region on a front-facing figure; cue Select.

### `Breathe(c *ui.Context, running *bool; o BreatheOptions)`

Breathe grows and shrinks a circle with breath; cue Tap.

### `Calories(c *ui.Context, eaten int; burned int; goal int; o CaloriesOptions)`

Calories rings what is left after eaten and burned.

### `Cycle(c *ui.Context, day int; length int; o CycleOptions)`

Cycle marks today on a ring of the cycle's days.

### `GoalStreak(c *ui.Context, days []bool; o GoalStreakOptions)`

GoalStreak counts days in a row a goal was met.

### `Habits(c *ui.Context, habits []string; days []string; done *[][]bool; o HabitsOptions)`

Habits toggles habits by day with streaks; cue Toggle.

### `HeartRate(c *ui.Context, bpm int; samples []int; o HeartRateOptions)`

HeartRate beats at bpm over a line of recent samples.

### `Intervals(c *ui.Context, work time.Duration; rest time.Duration; rounds int; o IntervalsOptions)`

Intervals alternates work and rest for rounds; cue Notify.

### `Macros(c *ui.Context, macros [3]Macro; o MacrosOptions)`

Macros shows protein, carbs and fat with an energy split.

### `Meal(c *ui.Context, d Dish; o MealOptions)`

Meal shows a meal with its photo, energy and nutrients.

### `Medication(c *ui.Context, doses *[]Dose; o MedicationOptions)`

Medication lists doses with taken marks; cue Toggle.

### `Mood(c *ui.Context, week []MoodDay; mood *int; o MoodOptions)`

Mood picks today's mood below a week; cue Select.

### `Sleep(c *ui.Context, spans []SleepSpan; o SleepOptions)`

Sleep draws the night's stages as stepped bars.

### `Steps(c *ui.Context, steps int; goal int; o StepsOptions)`

Steps shows a step count toward a daily goal.

### `Vitals(c *ui.Context, vitals []Vital; o VitalsOptions)`

Vitals lays readings out as tiles marked by range.

### `Water(c *ui.Context, glasses *int; goal int; o WaterOptions)`

Water fills glasses toward a goal; cue Pop.

### `Weight(c *ui.Context, points []WeightPoint; o WeightOptions)`

Weight draws a weight trend with its change and goal.

### `Workout(c *ui.Context, s Session; o WorkoutOptions)`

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

