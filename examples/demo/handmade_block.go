package main

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/block"
	"github.com/barryzxy/iotgo-mygo/dashboard"
	"github.com/barryzxy/iotgo-mygo/devtools"
	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/typography"
	"github.com/egoist/mygo/style"
)

// 这六段是 block 那六块的手写示例。反射卡片只会「拿零值拼一次」，而块的意义全在
// 宿主那几只指针上：数据得有对有错才看得出总览那句怎么说、有阻断项才看得出发布
// 按钮按不动。所以数据放这里（seed 在 demo 侧），检查点完读的还是下面那些字段。

// blockHand 是六块共用的宿主状态：块一律「参数进、指针出」，这里放的全是宿主自己
// 养的量。数据由 blockSeed 现拼，所以点脏之后能整份收回开局。
type blockHand struct {
	uptime []block.ServiceUptime
	lags   []block.ServiceLatency
	gates  []block.GateCheck
	stages []block.Stage
	files  []block.ReviewFile
	crew   []block.Person

	at      time.Time // StatusPage 的「截至何时」
	svc     string    // LatencyTable 选中的服务名
	shipped bool      // ReleaseGate 的已发布旗子
	stage   int       // DeployPipeline 选中的那一段
	file    string    // ReviewPanel 选中的文件
	thread  []block.ReviewComment
	note    string   // ReviewPanel 的评论草稿
	who     string   // TeamDirectory 选中的人
	seek    string   // TeamDirectory 的搜索词
	roles   []string // TeamDirectory 勾上的角色
}

// blockSeed 拼一份开局状态：三行里只有一行越过告警线、三条门里只有一条挡着，这样
// 每块的「按状态换措辞」那条分支才在屏上露出来，而不是三个一样的样例。
func blockSeed() blockHand {
	return blockHand{
		uptime: []block.ServiceUptime{
			{Name: "Gateway", Detail: "eu-west", Status: dashboard.Up, Days: []dashboard.UptimeDay{
				{Label: "周一", Status: dashboard.Up}, {Label: "周二", Status: dashboard.Up},
				{Label: "周三", Status: dashboard.Up}, {Label: "周四", Status: dashboard.Up},
			}},
			{Name: "Ingest", Detail: "us-east", Status: dashboard.Degraded, Notes: []string{"积压越过上限，已在削峰。"}, Days: []dashboard.UptimeDay{
				{Label: "周一", Status: dashboard.Up}, {Label: "周二", Status: dashboard.Degraded},
				{Label: "周三", Status: dashboard.Up}, {Label: "周四", Status: dashboard.Up},
			}},
			{Name: "Console", Detail: "ap-south", Status: dashboard.Down, Notes: []string{"证书过期，登录 500。"}, Days: []dashboard.UptimeDay{
				{Label: "周一", Status: dashboard.Up}, {Label: "周二", Status: dashboard.Up},
				{Label: "周三", Status: dashboard.Down}, {Label: "周四", Status: dashboard.Down},
			}},
		},
		lags: []block.ServiceLatency{
			{Name: "Gateway", Region: "eu-west", P50: 41, P95: 96, Spark: []float64{44, 40, 47, 39, 42, 45, 41}},
			{Name: "Ingest", Region: "us-east", P50: 132, P95: 248, Spark: []float64{120, 141, 128, 190, 233, 248, 210}},
			{Name: "Console", Region: "ap-south", P50: 58, P95: 71, Spark: []float64{60, 57, 59, 55, 58, 61, 57}},
		},
		gates: []block.GateCheck{
			{Name: "单元测试", Detail: "412 通过", State: block.GatePassed},
			{Name: "看板巡检", Detail: "两条高危未确认", State: block.GateWarned},
			{Name: "固件签名", Detail: "缺 prod 私钥", State: block.GateBlocked},
		},
		stages: []block.Stage{
			{Name: "构建", Env: devtools.StageDevelopment, State: devtools.StepDone, Run: 42 * time.Second, Note: "sha 9f2c1a"},
			{Name: "预发", Env: devtools.StageStaging, State: devtools.StepRunning, Note: "pods 正在预热"},
			{Name: "生产", Env: devtools.StageProduction, State: devtools.StepPending},
		},
		files: []block.ReviewFile{
			{Name: "main.go", Group: "Go", Old: "package main\n\nfunc main() {\n\trun()\n}\n",
				New: "package main\n\nfunc main() {\n\trun()\n\tcleanup()\n}\n", Added: 1, Deleted: 0},
			{Name: "README.md", Group: "文档", Old: "# 网关\n\n一台设备一条线。\n",
				New: "# 网关\n\n一台设备一条线，支持离线续传。\n", Added: 1, Deleted: 1},
		},
		crew: []block.Person{
			{Name: "Ada", Role: "运维", Detail: "本周值班", Status: display.PresenceOnline},
			{Name: "Bo", Role: "运维", Status: display.PresenceAway},
			{Name: "Cy", Role: "固件", Detail: "管这条流水线", Status: display.PresenceBusy},
			{Name: "Di", Role: "固件", Status: display.PresenceOffline},
		},
		thread: []block.ReviewComment{
			{Author: "Lin", Text: "cleanup 得放在 defer 里。", When: "2 小时前"},
		},
		at:   time.Date(2026, 4, 18, 9, 30, 0, 0, time.UTC),
		file: "main.go",
	}
}

// handBlock 声明即拼好，而不是等谁先叫一遍 resetBlockHand：示例页那一整轮遍历
// （walkedApp）不会先重置，冷着画六块当场就 panic，而手写舞台一 panic 就约下一轮
// 重画，整页从此在「崩一次、重画一次」里出不来。
var handBlock = blockSeed()

// resetBlockHand 把那份宿主状态收回开局：上一段检查已经把它点脏（挪过阻断项、
// 勾过角色、发过评论），下一段不能拿点脏的那份当开局。
func resetBlockHand() { handBlock = blockSeed() }

// handStatus 演示 StatusPage 唯一需要宿主管的那只指针：at。写它一下，那句「截至
// 何时」跟着走；总览那句说的则是「几个服务要人看」，跟着最糟那一态换措辞。
func handStatus(a *App) {
	// 那颗按钮摆到整块前面：一屏服务状态比舞台高，摆到最后就出了窗口，谁也没法按它。
	handToggle(a, "推到下一班", false, func() {
		handBlock.at = handBlock.at.Add(8 * time.Hour)
		a.bump()
	})
	block.StatusPage(handBlock.uptime, &handBlock.at, block.StatusPageOptions{
		Title: "服务状态", Services: "各服务", Events: "最近事件",
		AllUp: "一切正常", Impact: "%d 个服务要人看", Updated: "截至 %s",
		States: [3]string{"正常", "降级", "故障"},
	})
}

// handLatency 演示「表格单元里放件」：一格一条 sparkline、一格一枚徽章，行的点
// 击仍然归 data.Table。交给宿主的是选中的服务名，块自己不存下标。
func handLatency(a *App) {
	block.LatencyTable(handBlock.lags, &handBlock.svc, block.LatencyTableOptions{
		Title: "服务延迟", Slow: 180, Degraded: "变慢了", OnTime: "正常", Unit: " ms",
		Columns: [6]string{"服务", "区域", "趋势", "p50", "p95", "状态"},
	})
	typography.Caption("点一行，选中的服务名落进宿主的 svc。").
		Style(style.TextColor(style.Palette.TextMuted))
}

// handGate 演示多返回值那件：整块在正文里，发布与抄清单那两件由示例自己摆到页
// 脚——宿主多半也是这么用的。有阻断项时那颗按钮按不动，挪开阻断项才落旗子。
func handGate(a *App) {
	block.ReleaseGate(handBlock.gates, &handBlock.shipped, block.ReleaseGateOptions{
		Title: "发布准备", Ship: "发布这一版", Copy: "抄清单", AllClear: "可以发了",
		Blocked: "%d 项还挡着", Warned: "%d 项值得看一眼", Released: "已发布",
		States: [3]string{"通过", "告警", "阻断"},
	})
	// 那颗「挪开阻断」只改宿主的清单再重画：块不吃回调，改完数据就是改完状态。
	handToggle(a, "挪开那条阻断", handBlock.gates[2].State == block.GatePassed, func() {
		handBlock.gates[2].State = block.GatePassed
		a.bump()
	})
}

// handPipeline 演示步骤条与清单读同一个数：点一行写回宿主的下标，顶上那条连线
// 跟着挪，因为两边问的是同一只镜像出来的信号。
func handPipeline(a *App) {
	block.DeployPipeline(handBlock.stages, &handBlock.stage, block.DeployPipelineOptions{
		Title: "部署流水线", Total: "共 %s",
		States: [4]string{"排队", "在跑", "过了", "失败"},
	})
	typography.Caption("点一行看那一段的细节，选中的下标在宿主手里。").
		Style(style.TextColor(style.Palette.TextMuted))
}

// handReview 演示「拼合层不抢别人的状态」：两个动作只把话写进草稿，评论线程
// 还是 project.Comments 的——越过去追加一条，输入焦点与滚动位就都没了。
func handReview(a *App) {
	block.ReviewPanel(handBlock.files, &handBlock.file, &handBlock.thread, &handBlock.note, block.ReviewPanelOptions{
		Title: "代码评审", Files: "改动文件", Author: "我",
		Approve: "批准", Changes: "要求修改", Approved: "已批准。", Requested: "请再看一眼。",
		Comments: "评论线程", Placeholder: "写点什么", Send: "发送", Empty: "还没有评论",
	})
}

// handTeam 演示块向下够 input、display：搜索位与在线点是现成件，示例只递三只
// 宿主指针过去——搜到谁、选了谁、勾了哪几条角色，全在宿主手里。
func handTeam(a *App) {
	block.TeamDirectory(handBlock.crew, &handBlock.seek, &handBlock.who, block.TeamDirectoryOptions{
		Title: "团队", Search: "搜名字、角色或那一句", Empty: "没找到人", Roles: &handBlock.roles,
		Presence: [4]string{"离线", "在线", "离开", "忙"},
	})
}
