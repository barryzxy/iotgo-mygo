# learn

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Certificate(c *ui.Context, a Award; o CertificateOptions)`

Certificate shows a completion certificate with a seal.

### `CourseCard(c *ui.Context, k Course; o CourseCardOptions)`

CourseCard shows a course with its cover and progress.

### `FillBlank(c *ui.Context, before string; after string; answer string; text *string; checked *bool; o FillBlankOptions)`

FillBlank checks a typed missing word; cues Success, Error.

### `Flashcard(c *ui.Context, front string; back string; flipped *bool; o FlashcardOptions)`

Flashcard flips between question and answer; cue Swipe.

### `Grade(c *ui.Context, score float64; o GradeOptions)`

Grade shows a letter grade for a 0–100 score.

### `HintReveal(c *ui.Context, hint string; shown *bool; o HintRevealOptions)`

HintReveal keeps a hint hidden until asked; cue Open.

### `Instructor(c *ui.Context, k Teacher; followed *bool; o InstructorOptions)`

Instructor shows a teacher, stats and follow; cue Toggle.

### `LessonPath(c *ui.Context, lessons []Lesson; picked *int; o LessonPathOptions)`

LessonPath winds lessons down a path; cue Select.

### `MatchPairs(c *ui.Context, pairs []Pair; order []int; matched *[]bool; o MatchPairsOptions)`

MatchPairs links left to right; lines draw; cue Success.

### `Notes(c *ui.Context, items []Highlight; o NotesOptions)`

Notes lists highlights, each with its note.

### `OrderSteps(c *ui.Context, steps *[]string; correct []string; o OrderStepsOptions)`

OrderSteps drags steps into order; cue Drop.

### `Progress(c *ui.Context, modules []Module; o ProgressOptions)`

Progress shows course progress overall and by module.

### `Quiz(c *ui.Context, q Question; picked *int; checked *bool; o QuizOptions)`

Quiz picks a choice, then checks it; cues Success, Error.

### `QuizResult(c *ui.Context, qs []Question; picks []int; o QuizResultOptions)`

QuizResult shows a score ring and each answer reviewed.

### `Recall(c *ui.Context, due [4]string; grade *int; o RecallOptions)`

Recall grades how well a card was remembered; cue Select.

### `StudyStreak(c *ui.Context, days []StudyDay; streak int; o StudyStreakOptions)`

StudyStreak shows a week of study days against a goal.

### `StudyTimer(c *ui.Context, sessions *int; o StudyTimerOptions)`

StudyTimer runs focus and break, counting sessions; cue Notify.

### `Syllabus(c *ui.Context, weeks []Week; open *int; o SyllabusOptions)`

Syllabus folds weeks open to their topics; cues Open, Close.

### `TrueFalse(c *ui.Context, statement string; truth bool; said *Said; o TrueFalseOptions)`

TrueFalse answers a statement once; cues Success, Error.

### `Vocabulary(c *ui.Context, words []Word; open *int; o VocabularyOptions)`

Vocabulary lists words; a row opens its example; cue Tap.

## 类型

### `type Award { Name, Course, Issuer, Signer, ID string; Date time.Time }`

### `type CertificateOptions { Title, Awarded, For, Date, Signed, Number string }`

### `type Course { Title, Author, Level string; Lessons, Done int; Minutes int; Cover ui.ImageSource }`

### `type CourseCardOptions { Lessons, Lesson, Time, Short, Progress, Complete string }`

### `type FillBlankOptions { Gap, Check, Right, Wrong string }`

### `type FlashcardOptions { Question, Answer, Hint string }`

### `type GradeOptions { Label, Score string; Letters [5]string }`

### `type Highlight { Quote, Note, Where string; Tint int }`

### `type HintRevealOptions { Title, Ask, Note string }`

### `type InstructorOptions { Follow, Following, Rating, Students, Courses string }`

### `type Lesson { Title, Icon string; Minutes int; Done bool }`

### `type LessonPathOptions { Meta, Locked string }`

### `type MatchPairsOptions { Title, Count, Done string; Picks *int }`

### `type Module { Title string; Done, Total int }`

### `type NotesOptions { Title, Count, One, Empty string }`

### `type OrderStepsOptions { Title, Count, Done string }`

### `type Pair { Left, Right string }`

### `type ProgressOptions { Title, Count, Lessons string }`

### `type Question { Text string; Choices []string; Answer int; Explain string }`

### `type QuizOptions { Check, Right, Wrong string }`

### `type QuizResultOptions { Title, Score, Passed, Failed, Answer, Chose, Skipped string; Pass float64 }`

### `type RecallOptions { Prompt string; Grades [4]string }`

### `type Said { int }`

### `type StudyDay { Label string; Minutes int; Today bool }`

### `type StudyStreakOptions { Title, Streak, Week, Minutes string; Goal int }`

### `type StudyTimerOptions { Focus, Rest time.Duration; Goal int; Start, Pause, Skip, Working, Resting, Count string }`

### `type SyllabusOptions { Title, Week, Topics, Topic, Now string }`

### `type Teacher { Name, Role, Bio string; Rating float64; Students, Courses int; Photo *ui.Bitmap }`

### `type TrueFalseOptions { True, False, Right, Wrong, Explain string }`

### `type VocabularyOptions { Title, Count, Listen string; Played *int }`

### `type Week { Title string; Topics []string; Done bool }`

### `type Word { Term, Reading, Meaning, Example string; Tone float64 }`

## 常量

### `SaidFalse `

### `SaidTrue `

### `Unsaid Said`

