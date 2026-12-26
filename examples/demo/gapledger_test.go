package main

import (
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// gapLedger 是「卡片画了占位而不是组件」那份欠账台账，一条一行按 pkg.Name 登记。
//
// 它把旧的 TestGapReport 从「看一眼」变成「对得上」：报告只在 DEMO_GAPS 手工置起时才跑，
// 于是缺口既不吓人也不销账——修好一张卡没人删行，新增一张卡没人发现。这里的断言是反着的：
// 台账里有而实际画得出来了，红（该销行）；实际画不出来而台账里没有，也红（要么修要么登记）。
// 两边的值只会随造参学会新写法往下走。
//
// 只登 a.broken，不登注册表里那 355 条被排除的：其中 353 条压根不返回 ui.Element，那是
// 工具函数与数据类型而不是组件，本来就没有卡片可画，列进来只会把真正的缺口埋掉。
//
// 值是当前卡住的那句报错，只给人看、不参与断言：库把校验文案改个措辞不该让这里红，
// 要红的是「这一件到底画没画出来」。
var gapLedger = map[string]string{
	"account.Accessibility":    "account: Accessibility \"\" needs a value with text size 0..3",
	"account.OrgSwitcher":      "account: OrgSwitcher current \"Beta\" is not an organization",
	"account.PaymentMethods":   "account: PaymentMethods \"Eta\" needs a brand, four last digits and expiry",
	"account.PendingInvites":   "account: PendingInvites \"Alpha 2\" needs an email, role and sent time",
	"agent.Branches":           "agent: Branches needs a position from 1 to 6",
	"agent.EvalScore":          "agent: EvalScore \"Alpha\" check \"Beta\" needs values from 0 to 1",
	"agent.RateAnswer":         "agent: RateAnswer needs a rating from -1 to 1, a reason or -1 and sent",
	"agent.SlashCommands":      "agent: SlashCommands \"Alpha\" commands need unique /names and icons",
	"appkit.ActionButton":      "appkit: no action is registered under Delta",
	"chart.Annotated":          "chart: Annotated \"Alpha\" notes need text on a known point",
	"chart.Bullet":             "chart: Bullet \"Alpha\" bands must rise above zero",
	"chart.Dendrogram":         "chart: Dendrogram \"Alpha\" needs two leaves and one join fewer",
	"chart.GaugeChart":         "chart: GaugeChart \"Alpha\" bands must rise within lo to hi",
	"chart.NetworkGraph":       "chart: NetworkGraph \"Alpha\" edges need two known nodes",
	"chart.Pictogram":          "chart: Pictogram \"Alpha\" needs 100 icons a row at most; raise Per",
	"chart.RangeBand":          "chart: RangeBand \"Alpha\" bands must hold the line",
	"chart.Rings":              "chart: Rings \"Alpha\" values must run 0 to 1",
	"chart.Sankey":             "chart: Sankey \"Alpha\" flows need two known nodes and a value above zero",
	"chart.Streaming":          "chart: Streaming \"Alpha\" window must be 2 or more",
	"chart.Venn":               "chart: Venn \"Alpha\" needs 2 or 3 sets; counts run A, B, AB or A, B, C, AB, AC, BC, ABC",
	"chart.WeekdayBars":        "chart: WeekdayBars \"Alpha\" series need a value per label",
	"chat.PollMessage":         "chat: PollMessage \"Alpha\" votes must cover the choice",
	"choice.GroupedDropdown":   "choice: GroupedDropdown \"Alpha\" needs a label and a valid selection",
	"choice.Ranking":           "choice: Ranking needs items",
	"choice.SizeChoice":        "choice: SizeChoice needs a label and an empty or available selection",
	"choice.SlotPicker":        "choice: SlotPicker needs a label and an empty or free selection",
	"choice.StepSlider":        "choice: StepSlider \"Alpha\" needs a step dividing the range into at most 20",
	"choice.Transfer":          "choice: Transfer needs items",
	"choice.TreeDropdown":      "choice: TreeDropdown \"Alpha\" needs distinct, non-empty items",
	"code.Annotated":           "code: Annotated notes must be ascending lines from 1 to 1 with text",
	"code.Language":            "code: Language \"Alpha\" shares add to 1.98, over 1",
	"code.LineHighlight":       "code: LineHighlight marks must be unique lines from 1 to 1",
	"color.Palette":            "color: Palette needs 2 to 20 steps, not 4200",
	"content.APIRow":           "content: APIRow \"examples/demo/main.go\" needs a method and a path starting with /",
	"content.DocSidebar":       "content: DocSidebar needs sections and a current page among them",
	"content.DocTOC":           "content: DocTOC heading \"Eta\" needs depth 0 to 2",
	"content.ReadingTime":      "content: ReadingTime needs 0 to 10M words, 50 to 1000 wpm and progress 0 to 1, got 1, 1, 0.6800000071525574",
	"content.StickyNote":       "content: StickyNote \"组件库的示例由反射自动渲染，卡片里是活的控件。\" needs text, tint 0 to 3 and tilt -8 to 8",
	"content.StoryTimeline":    "content: StoryTimeline beat \"Delta 2\" comes before the one above it",
	"dashboard.Anomaly":        "dashboard: Anomaly flag 1 must be a unique point index",
	"dashboard.Devices":        "dashboard: Devices shares exceed one",
	"dashboard.ReportExport":   "dashboard: ReportExport format \"%v\" is not among [\"Eta\" \"Alpha 2\" \"Gamma 3\"]",
	"dashboard.Revenue":        "dashboard: Revenue period \"Eta\" is not among [\"Epsilon\" \"Eta 2\" \"Alpha 3\"]",
	"dashboard.Traffic":        "dashboard: Traffic shares exceed one",
	"dashboard.WidgetGrid":     "dashboard: WidgetGrid needs widgets",
	"data.ColumnMapper":        "data: ColumnMapper \"Alpha\" needs sources, fields and a mapping per source",
	"data.ColumnPicker":        "data: ColumnPicker \"Alpha\" needs columns and hidden ones",
	"data.DiffTable":           "data: DiffTable \"Alpha\" rows need a known change and a cell per column, before only when edited",
	"data.Paginated":           "data: Paginated \"Alpha\" page 1 is not among 1",
	"data.PropertyGrid":        "data: PropertyGrid \"Alpha\" cannot edit string",
	"data.TableFooter":         "data: TableFooter needs a total, a page and an offered size",
	"data.TotalsRow":           "data: TotalsRow \"Alpha\" needs a sum per column after the first",
	"datetime.Age":             "datetime: Age needs a birth date before now, not 2026-11-26 08:22:57.4557523 +0800 CST",
	"datetime.BirthdayPicker":  "datetime: BirthdayPicker \"Alpha\" needs a date from 1970 to 1970",
	"datetime.DateWheel":       "datetime: DateWheel \"Alpha\" needs a date from 1 to 1",
	"datetime.DurationPicker":  "datetime: DurationPicker \"Alpha\" needs a duration on a 1m0s step",
	"datetime.FiscalYear":      "datetime: FiscalYear needs a label and a start at a month's first midnight",
	"datetime.TimeRangeSlider": "datetime: TimeRangeSlider \"Alpha\" needs 0 <= from <= to <= 24h on a 240ms step",
	"datetime.TimeSlots":       "datetime: TimeSlots taken 0 is not a slot",
	"datetime.ZoneSelect":      "choice: Select \"Alpha\" needs a label and a valid selection",
	"desktop.SourceList":       "desktop: SourceList needs a current item among its items",
	"devtools.Cache":           "devtools: Cache \"Cache\" needs non-negative counts and a size within a positive capacity",
	"devtools.Deploys":         "devtools: Deploys \"Eta\" needs a version, commit, author and time, and cannot be current and failed",
	"devtools.FlameGraph":      "devtools: FlameGraph frame \"Delta\" needs a name and a positive value",
	"devtools.Inspector":       "devtools: Inspector item \"Delta\" is blank or repeated",
	"devtools.Ping":            "devtools: Ping \"Eta\" needs at most 120 samples and a count at least that",
	"devtools.ServiceMap":      "devtools: ServiceMap \"Service map\" calls form a loop",
	"devtools.Traces":          "devtools: Traces span \"Alpha 2\" comes before its parent \"Epsilon\"",
	"feedback.StorageBar":      "feedback: StorageBar needs a label, parts and a finite total over their sum",
	"files.MoveDialog":         "files: MoveDialog \"Alpha\" needs folders and a target or -1",
	"finance.AccountCard":      "finance: AccountCard \"Alpha\" needs four digits, got \"Delta\"",
	"finance.Allocation":       "finance: Allocation \"Alpha\" shares exceed one",
	"finance.CreditScore":      "finance: CreditScore 1 must be 300–850",
	"finance.Depth":            "finance: Depth is crossed: best bid 42.5 meets best ask 42.5",
	"finance.ExchangeRate":     "finance: ExchangeRate \"Alpha\" needs a BASE/QUOTE pair, a positive rate and a finite change",
	"finance.OrderBook":        "finance: OrderBook is crossed: best bid 42.5 meets best ask 42.5",
	"flow.ZoomSelect":          "runtime error: invalid memory address or nil pointer dereference",
	"form.BugReport":           "choice: Select \"Theta\" needs a label and a valid selection",
	"form.InviteForm":          "choice: Select \"Gamma\" needs a label and a valid selection",
	"form.SettingsForm":        "form: setting \"Theta\" needs a title and one control",
	"game.Achievements":        "game: Achievements \"Eta\" needs an icon and 0 <= progress <= goal",
	"game.Dice":                "game: Dice \"Eta\" needs one to six dice",
	"game.LevelPick":           "game: LevelPick \"Eta\" needs 0 to 3 stars, and none while locked",
	"game.Lobby":               "game: Lobby \"Lobby\" needs players and at most 16 seats, enough for them",
	"game.Memory":              "game: Memory needs an even count of at least 4 faces and a matched flag each, got 3",
	"game.SkillTree":           "game: SkillTree \"Eta\" requires unknown skill \"Gamma\"",
	"game.SlidePuzzle":         "game: SlidePuzzle needs 9, 16 or 25 tiles, got 8",
	"game.TicTacToe":           "game: TicTacToe has 9 X and 0 O; X moves first",
	"game.TurnTimer":           "game: TurnTimer \"Alpha\" needs a player, a turn of a second or more and a warning within it",
	"geo.Geofence":             "geo: Geofence \"Radius\" needs 0 < Min < Max <= 1,000 km and 1 to 10,000 steps",
	"geo.MapCanvas":            "geo: MapCanvas \"Map\" needs a view zoomed within 3 <= MinZoom < MaxZoom <= 20",
	"geo.RegionSelect":         "geo: RegionSelect \"Epsilon\" needs a listed country and a region",
	"health.BMI":               "health: BMI \"BMI\" needs 2 to 500 kg and 0.4 to 2.6 m, got 0.62 and 180",
	"health.Breathe":           "health: Breathe phases need 1 to 60 s, got 420ms",
	"health.Habits":            "health: Habits \"Habits\" row \"Delta\" has 3 marks for 7 days",
	"health.Intervals":         "health: Intervals needs work and rest of 1 s to 1 h and 1 to 50 rounds, got 120ms, 300ms, 1",
	"home.Energy":              "home: Energy \"Energy today\" needs 2 to 48 values, each with a label",
	"home.Sprinklers":          "home: Sprinklers zone \"Eta\" needs 1 to 120 minutes",
	"input.AutosizeInput":      "input: AutosizeInput needs valid width bounds",
	"input.MaskedField":        "input: MaskedField needs a value and digit slots",
	"input.QuantityInput":      "input: QuantityInput needs a valid range",
	"input.TextField":          "input: TextField needs exactly one of a value and a Buffer",
	"input.UnitField":          "input: UnitField needs a finite value and selected unit",
	"layout.AutoGrid":          "layout: AutoGrid minWidth must be finite and positive",
	"layout.Cluster":           "layout: Cluster align must be Start, Center or End",
	"layout.Responsive":        "layout: Responsive minWidth must be finite and positive",
	"learn.MatchPairs":         "learn: MatchPairs \"Match the pairs\" order [1 1 1] is not a permutation",
	"learn.OrderSteps":         "learn: OrderSteps \"Put the steps in order\" needs at least 2 steps, as many as the answer",
	"learn.StudyTimer":         "learn: StudyTimer needs sessions of at least 0, phases of 1 s to 24 h and a goal of 1 to 12",
	"learn.Vocabulary":         "learn: Vocabulary \"Eta\" needs a meaning and a tone of 0 or 20–20000 Hz",
	"mail.CallScreen":          "mail: CallScreen \"Alpha\" needs a past start and state",
	"marketing.AppRating":      "marketing: AppRating \"Beta\" needs a score of 0 to 5, got 42.5",
	"media.AudioPlayer":        "media: AudioPlayer \"Alpha\" notes must be 0 or 20–20000 Hz",
	"media.Captions":           "media: Captions \"Alpha\" lines need text and must run in order without overlap",
	"media.Cropper":            "media: Cropper \"Alpha\" needs a min side in (0, 1] and a crop inside the image",
	"media.Equalizer":          "choice: VerticalSlider \"Gamma 3\" needs a label, finite lo < hi, a value within and a finite step",
	"media.Filmstrip":          "media: Filmstrip \"Alpha\" needs a total above 0 and pos within it",
	"media.ImageFilters":       "media: ImageFilters \"Alpha\" needs a known filter and a name for each or none",
	"media.Lyrics":             "media: Lyrics \"Alpha\" lines need text and rising times",
	"media.Metronome":          "media: Metronome \"Alpha\" needs a label, state and a tempo within 0 < Min < Max",
	"media.MiniBar":            "media: MiniBar \"Delta\" needs state and a position within the track",
	"media.NowPlaying":         "media: NowPlaying \"Delta\" needs a position within the track",
	"media.Piano":              "media: Piano \"Alpha\" needs a label, a white lowest key from 16 and two keys",
	"media.Scrubber":           "media: Scrubber \"Alpha\" needs a total above 0, a pos within it and a step not negative",
	"media.SeekBar":            "media: SeekBar \"Alpha\" needs a total above 0 with pos and buffered within it",
	"media.SpeedMenu":          "media: SpeedMenu \"Alpha\" speed must be one of its speeds",
	"media.Tuner":              "choice: Knob \"Alpha\" needs a label, finite lo < hi, a value within and a finite step",
	"media.VideoFrame":         "media: VideoFrame \"Alpha\" needs a total above 0, a pos within it and state",
	"motion.Throwable":         "motion: Throwable needs a label, two or more Slots and a slot signal",
	"navigation.ClosableTabs":  "navigation: ClosableTabs needs a label, tabs and an active index, -1 when empty",
	"navigation.RouterTabs":    "navigation: RouterTabs \"Alpha\" pages need a name and a path from /",
	"navigation.SegmentNav":    "navigation: SegmentNav \"Alpha\" pages need a name and a path from /",
	"project.Estimate":         "project: Estimate option 1 is not positive or repeats",
	"project.Timeline":         "project: Timeline task \"Eta\" has an invalid span",
	"schedule.Availability":    "schedule: Availability has 3 cells for 7 days and 7 hours",
	"schedule.FocusTime":       "schedule: FocusTime block 0 is invalid",
	"schedule.ZoneCompare":     "schedule: ZoneCompare has an invalid zone \"Delta 2\"",
	"shop.StoreHours":          "shop: StoreHours needs HH:MM times, got \"打开\"",
	"shop.Variants":            "shop: Variants needs options and selections or -1",
	"social.CommentThread":     "social: CommentThread has an empty or repeated \"Gamma\"",
	"social.NotificationsFeed": "social: NotificationsFeed notice \"Eta\" has unknown kind \"Beta\"",
	"tmaitools.Page":           "tmaitools: duplicate tool id \"Theta\"",
}

// walkedApp 把示例页逐包走完，让每一张卡片都真的进过一次 stage：broken 与占位是渲染时
// 才登记的，不走完就无从知道缺口。每包跑 12 帧是给造参自学与 halted 逐轮推进留收敛时间
// ——学到位的那张卡下一轮会重画出来，不该留在台账里，帧数不够会把这种「还没学会」误记成缺口。
func walkedApp(t *testing.T) *App {
	t.Helper()
	a := newApp()
	// 注册表空了则整轮遍历只是白跑：生成物没跟上源码，先报这个。
	if len(a.items) == 0 {
		t.Fatal("注册表里没有可自动渲染的导出件，生成物大概是空的")
	}
	tt := ui.NewTester(a.view, 1280, 860)
	tt.Frame()
	// 示例页单页铺开整张列表，逐包切换把每帧卡片数压下来；视图只跑一次，换包得推一次 rev。
	for nav := 1; nav <= len(a.pkgs); nav++ {
		a.nav = nav
		a.tab = 0
		a.bump()
		for settle := 0; settle < 12; settle++ {
			tt.Frame()
		}
	}
	return a
}

// TestGapLedger 双向对账台账与现状。它自己也算一次「示例还开得了」的检查：走完一遍
// 逐包渲染，卡在哪件上会由 panic 的 key 报出来，而不是只剩一句超时。
func TestGapLedger(t *testing.T) {
	a := walkedApp(t)
	for _, key := range sortedKeys(a.broken) {
		if _, listed := gapLedger[key]; !listed {
			t.Errorf("%s 画不出来却没登记进 gapLedger：%q", key, firstLine(a.broken[key]))
		}
	}
	for _, key := range sortedKeys(gapLedger) {
		if _, bad := a.broken[key]; !bad {
			t.Errorf("%s 已经画得出来了，把 gapLedger 里那一行删掉（台账现 %d 条）", key, len(gapLedger))
		}
	}
	// 台账空了就是示例全绿，这条闸门本身也该跟着退场。
	if len(gapLedger) == 0 {
		t.Log("gapLedger 已空，删掉这个文件")
	}
	// 整体崩掉的形状：全占位说明造参坏了，而不是缺口变多。
	if len(a.broken) >= len(a.items) {
		t.Fatalf("%d 个组件全都渲染不出来，多半是造参整体错了", len(a.broken))
	}
}

// sortedKeys 让两边的 diff 按同一顺序报出来：map 的遍历顺序每轮都不同，缺哪一条
// 一次说不清就没人去补。
func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// TestGenLedger 用来重写 gapLedger 的正文：改完造参或库的校验跑一次，把 tmp/demo-ledger.txt
// 贴回上面那个表里（它躺在 gitignore 的 tmp/ 下，不必也不该提交）。只在 LEDGER=1 时跑。
func TestGenLedger(t *testing.T) {
	if os.Getenv("LEDGER") == "" {
		t.Skip("设 LEDGER=1 才出台账正文")
	}
	a := walkedApp(t)
	var b strings.Builder
	for _, key := range sortedKeys(a.broken) {
		line := strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(firstLine(a.broken[key]))
		b.WriteString("\t\"" + key + "\": \"" + line + "\",\n")
	}
	if err := os.WriteFile("../../tmp/demo-ledger.txt", []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("写出 %d 条到 tmp/demo-ledger.txt", len(a.broken))
}
