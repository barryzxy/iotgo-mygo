# learn

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Certificate(a Award; o CertificateOptions) ui.Element`

Certificate shows a completion certificate with a seal.

### `CourseCard(k Course; o CourseCardOptions) ui.Element`

CourseCard shows a course with its cover and progress.

### `FillBlank(before string; after string; answer string; text *string; checked *bool; o FillBlankOptions) ui.Element`

FillBlank checks a typed missing word; cues Success, Error.

### `Flashcard(front string; back string; flipped *bool; o FlashcardOptions) ui.Element`

Flashcard flips between question and answer; cue Swipe.

### `Grade(score float64; o GradeOptions) ui.Element`

Grade shows a letter grade for a 0–100 score.

### `HintReveal(hint string; shown *bool; o HintRevealOptions) ui.Element`

HintReveal keeps a hint hidden until asked; cue Open.

### `Instructor(k Teacher; followed *bool; o InstructorOptions) ui.Element`

Instructor shows a teacher, stats and follow; cue Toggle.

### `LessonPath(lessons []Lesson; picked *int; o LessonPathOptions) ui.Element`

LessonPath winds lessons down a path; cue Select.

### `MatchPairs(pairs []Pair; order []int; matched *[]bool; o MatchPairsOptions) ui.Element`

MatchPairs links left to right; lines draw; cue Success.

### `Notes(items []Highlight; o NotesOptions) ui.Element`

Notes lists highlights, each with its note.

### `OrderSteps(steps *[]string; correct []string; o OrderStepsOptions) ui.Element`

OrderSteps drags steps into order; cue Drop.

### `Progress(modules []Module; o ProgressOptions) ui.Element`

Progress shows course progress overall and by module.

### `Quiz(q Question; picked *int; checked *bool; o QuizOptions) ui.Element`

Quiz picks a choice, then checks it; cues Success, Error.

### `QuizResult(qs []Question; picks []int; o QuizResultOptions) ui.Element`

QuizResult shows a score ring and each answer reviewed.

### `Recall(due [4]string; grade *int; o RecallOptions) ui.Element`

Recall grades how well a card was remembered; cue Select.

### `StudyStreak(days []StudyDay; streak int; o StudyStreakOptions) ui.Element`

StudyStreak shows a week of study days against a goal.

### `StudyTimer(sessions *int; o StudyTimerOptions) ui.Element`

StudyTimer runs focus and break, counting sessions; cue Notify.

### `Syllabus(weeks []Week; open *int; o SyllabusOptions) ui.Element`

Syllabus folds weeks open to their topics; cues Open, Close.

### `TrueFalse(statement string; truth bool; said *Said; o TrueFalseOptions) ui.Element`

TrueFalse answers a statement once; cues Success, Error.

### `Vocabulary(words []Word; open *int; o VocabularyOptions) ui.Element`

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

