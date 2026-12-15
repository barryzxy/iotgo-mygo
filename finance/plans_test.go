package finance

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func count(tt *ui.Tester, text string) int {
	n := 0
	for _, s := range tt.Texts() {
		if s == text {
			n++
		}
	}
	return n
}

// hover 把指针挪到 name 上并等补间跑完：1.0 的 Tester 用 Hover 报错，
// 找不到元素时直接失败，比手算矩形可靠。
func hover(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if err := tt.Hover(name); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
}

func TestPickersRejectDuplicates(t *testing.T) {
	sent, sel, q := -1, -1, ""
	panics(t, func() {
		ui.Render(func() {
			Wallet([]Coin{{Symbol: "BTC"}, {Symbol: "BTC"}}, "USD", &sent, WalletOptions{})
		}, 500, 300, 1)
	})
	panics(t, func() {
		ui.Render(func() { Payees([]Payee{{Name: "Ana"}, {Name: "Ana"}}, &q, &sel, PayeesOptions{}) }, 500, 300, 1)
	})
	panics(t, func() {
		ui.Render(func() {
			Categorize(testTransaction(), []string{"A1", "A1"}, &sel, "USD", CategorizeOptions{})
		}, 500, 300, 1)
	})
}

func TestPayeesFilterAndEmpty(t *testing.T) {
	// 搜索框读的是宿主那条查询信号：敲进去的字当场筛掉不匹配的人，谁都筛不到就报空。
	query, sel := "", -1
	tt := ui.NewTester(padded(func() {
		Payees([]Payee{{Name: "Ana Martínez"}, {Name: "Kai Nakamura"}}, &query, &sel, PayeesOptions{})
	}), 500, 400)
	settles(t, tt)
	click(t, tt, "Search payees")
	tt.Type("kai")
	tt.Frame()
	settles(t, tt)
	if tt.HasText("Ana Martínez") || !tt.HasText("Kai Nakamura") {
		t.Errorf("filter %q", tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("zz")
	tt.Frame()
	settles(t, tt)
	if !tt.HasText("No payees match") {
		t.Errorf("empty %q", tt.Texts())
	}
	// 宿主直接改掉查询词，名单要重新筛：单向桥下画面停在空态不动。
	query = "ana"
	park(tt)
	if !tt.HasText("Ana Martínez") || tt.HasText("Kai Nakamura") {
		t.Errorf("host write left texts %q", tt.Texts())
	}
}

func TestCategorizeShowsPick(t *testing.T) {
	pick := -1
	tt := ui.NewTester(padded(func() {
		Categorize(testTransaction(), []string{"Dining", "Travel"}, &pick, "USD", CategorizeOptions{})
	}), 500, 300)
	settles(t, tt)
	if count(tt, "Books") != 1 {
		t.Fatalf("header %q", tt.Texts())
	}
	click(t, tt, "Travel")
	if pick != 1 || count(tt, "Books") != 0 {
		t.Errorf("pick %d texts %q", pick, tt.Texts())
	}
	// 宿主把选中项退回「没选」，卡头要沿用交易自带的类：不跟外写时它留着 Travel。
	pick = -1
	park(tt)
	if count(tt, "Books") != 1 {
		t.Errorf("host write left header %q", tt.Texts())
	}
}

func TestAllocationHoverShowsClass(t *testing.T) {
	parts := []AllocationPart{{Name: "Stocks", Share: 0.7}, {Name: "Bonds", Share: 0.3}}
	tt := ui.NewTester(padded(func() { Allocation("Mix", parts) }), 500, 400)
	settles(t, tt)
	if count(tt, "Bonds") != 1 || count(tt, "Stocks") != 2 {
		t.Fatalf("center starts on the largest class: %q", tt.Texts())
	}
	hover(t, tt, "Bonds")
	if count(tt, "Bonds") != 2 || count(tt, "30%") != 2 {
		t.Errorf("hover did not reach the center: %q", tt.Texts())
	}
}

func TestCashFlowHoverShowsMonth(t *testing.T) {
	months := []FlowMonth{{Label: "Jun", In: 100, Out: 40}, {Label: "Jul", In: 300, Out: 90}}
	tt := ui.NewTester(padded(func() { CashFlow(months, "USD", CashFlowOptions{}) }), 500, 400)
	settles(t, tt)
	if !tt.HasText("USD 400.00") || !tt.HasText("Net +USD 270.00") {
		t.Fatalf("totals %q", tt.Texts())
	}
	hover(t, tt, "Jul")
	if !tt.HasText("USD 300.00") || !tt.HasText("USD 90.00") {
		t.Errorf("hovered month %q", tt.Texts())
	}
}

func TestTransferStates(t *testing.T) {
	// 错误行与确认键都读输入框那条信号：空着不算错，敲了不是正数才报错，改对才能确认。
	amount, done := "", false
	tt := ui.NewTester(padded(func() {
		Transfer("Checking", "Savings", &amount, "USD", &done, TransferOptions{})
	}), 500, 400)
	settles(t, tt)
	if tt.HasText("Enter a positive amount") {
		t.Error("an empty field already shows the error")
	}
	click(t, tt, "Amount")
	tt.Type("abc")
	tt.Frame()
	settles(t, tt)
	click(t, tt, "Confirm")
	if !tt.HasText("Enter a positive amount") || done {
		t.Errorf("invalid amount %q", tt.Texts())
	}
	// 点过那颗（禁用的）确认键后焦点已经不在输入框上，改金额要先把它点回来。
	click(t, tt, "Amount")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("250")
	tt.Frame()
	settles(t, tt)
	before := baseline()
	click(t, tt, "Confirm")
	settles(t, tt)
	if !done || !tt.HasText("USD 250.00 sent to Savings") || !tt.HasText("Sent") {
		t.Errorf("confirmed %v texts %q", done, tt.Texts())
	}
	click(t, tt, "Confirm")
	cues(t, before, sound.Send)
}

func TestCardControlsSwitchMoves(t *testing.T) {
	frozen, online, limit := false, true, 2500.0
	tt := ui.NewTester(padded(func() { CardControls(&frozen, &online, &limit, "USD", CardControlsOptions{}) }), 500, 400)
	settles(t, tt)
	if !tt.HasText("USD 2,500.00") || tt.HasText("Frozen") {
		t.Fatalf("texts %q", tt.Texts())
	}
	click(t, tt, "Freeze card")
	if !tt.Animating() {
		t.Error("the switch does not slide")
	}
	settles(t, tt)
	if !frozen || !tt.HasText("Frozen") {
		t.Errorf("frozen %v texts %q", frozen, tt.Texts())
	}
}

func TestSavingsGoalStates(t *testing.T) {
	// 进度条与文案都由装配时的存款额算出：两种结局各开一张新卡来看。
	tt := ui.NewTester(padded(func() { SavingsGoal("Trip", 400, 1000, "Apr 1", "USD", SavingsGoalOptions{}) }), 500, 300)
	settles(t, tt)
	if !tt.HasText("USD 600.00 to go") || !tt.HasText("40%") || tt.HasText("Goal reached") {
		t.Fatalf("texts %q", tt.Texts())
	}
	done := ui.NewTester(padded(func() { SavingsGoal("Trip", 1000, 1000, "Apr 1", "USD", SavingsGoalOptions{}) }), 500, 300)
	settles(t, done)
	if !done.HasText("Goal reached") || !done.HasText("100%") || done.HasText("to go") {
		t.Errorf("texts %q", done.Texts())
	}
}

func TestReceiptsEmptyAndItems(t *testing.T) {
	receipts := []Receipt{{Merchant: "Shell", Date: "Oct 19", Items: 1, Amount: 48.3}, {Merchant: "Uber", Date: "Oct 12", Items: 3, Amount: 23.9}}
	tt := ui.NewTester(padded(func() { Receipts(receipts, "USD", ReceiptsOptions{}) }), 500, 400)
	settles(t, tt)
	if !tt.HasText("Oct 19 · 1 item") || !tt.HasText("Oct 12 · 3 items") || !tt.HasText("USD 72.20") {
		t.Fatalf("texts %q", tt.Texts())
	}
	// 一张都没扫过时给空态与零合计；切片是装配时的输入，不能改完再刷一帧。
	empty := ui.NewTester(padded(func() { Receipts(nil, "USD", ReceiptsOptions{}) }), 500, 400)
	settles(t, empty)
	if !empty.HasText("No receipts scanned") || !empty.HasText("USD 0.00") {
		t.Errorf("empty %q", empty.Texts())
	}
}

func TestTaxSummaryZeroIncome(t *testing.T) {
	tt := ui.NewTester(padded(func() { TaxSummary(0, 0, 0.2, "USD", TaxSummaryOptions{}) }), 500, 400)
	settles(t, tt)
	if tt.HasText("effective") || tt.HasText("Take-home") {
		t.Errorf("zero income shows a rate: %q", tt.Texts())
	}
	tt = ui.NewTester(padded(func() { TaxSummary(1000, 200, 0.25, "USD", TaxSummaryOptions{}) }), 500, 400)
	settles(t, tt)
	if !tt.HasText("USD 800.00") || !tt.HasText("USD 200.00") || !tt.HasText("20.0% effective") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestLoanAndMortgageCopy(t *testing.T) {
	tt := ui.NewTester(padded(func() { LoanCalc(1000, 0.12, 1, "USD", LoanCalcOptions{}) }), 500, 400)
	settles(t, tt)
	if !tt.HasText("Term") || count(tt, "1 year") != 1 || tt.HasText("1 years") || !tt.HasText("12.00%") || !tt.HasText("USD 66.19") {
		t.Errorf("loan %q", tt.Texts())
	}
	panics(t, func() {
		ui.Render(func() { Mortgage(1000, 0.05, 51, "USD", MortgageOptions{}) }, 500, 400, 1)
	})
}

func TestPnLSignAndChange(t *testing.T) {
	// 正负两种结局各一张卡：符号、百分比与颜色都是装配时定下的。
	tt := ui.NewTester(padded(func() { PnL(125, "USD", PnLOptions{Basis: 5000}) }), 500, 300)
	settles(t, tt)
	if !tt.HasText("+") || !tt.HasText("+2.50%") {
		t.Fatalf("gain %q", tt.Texts())
	}
	loss := ui.NewTester(padded(func() { PnL(-50, "USD", PnLOptions{Basis: 5000}) }), 500, 300)
	settles(t, loss)
	if loss.HasText("+") || !loss.HasText("-1.00%") || !loss.HasText("USD -50.00") {
		t.Errorf("loss %q", loss.Texts())
	}
	panics(t, func() {
		ui.Render(func() { PnL(math.MaxFloat64, "USD", PnLOptions{Basis: 1e-300}) }, 500, 300, 1)
	})
}

func TestExchangeRateInverseAndPair(t *testing.T) {
	tt := ui.NewTester(padded(func() { ExchangeRate("USD/EUR", 0.8, 0, ExchangeRateOptions{Points: []float64{1, 2}}) }), 500, 300)
	settles(t, tt)
	if !tt.HasText("1 EUR = 1.2500 USD") || !tt.HasText("+0.00%") {
		t.Errorf("texts %q", tt.Texts())
	}
	for _, pair := range []string{"USDEUR", "USD/", "/EUR"} {
		panics(t, func() {
			ui.Render(func() { ExchangeRate(pair, 1, 0, ExchangeRateOptions{}) }, 500, 300, 1)
		})
	}
	panics(t, func() {
		ui.Render(func() { ExchangeRate("USD/EUR", 1, 0, ExchangeRateOptions{Points: []float64{1}}) }, 500, 300, 1)
	})
	panics(t, func() {
		ui.Render(func() { ExchangeRate("USD/EUR", 1e-310, 0, ExchangeRateOptions{}) }, 500, 300, 1)
	})
}

func TestCreditScoreBands(t *testing.T) {
	for score, band := range map[int]string{300: "Poor", 549: "Poor", 550: "Fair", 649: "Fair", 650: "Good", 749: "Good", 750: "Excellent", 850: "Excellent"} {
		tt := ui.NewTester(padded(func() { CreditScore(score, CreditScoreOptions{}) }), 500, 400)
		tt.Frame()
		if !tt.HasText(band) {
			t.Errorf("%d: %q", score, tt.Texts())
		}
	}
}

func TestMarketStatusCountdown(t *testing.T) {
	var next time.Time
	tt := ui.NewTester(padded(func() {
		c := ui.Current()
		if next.IsZero() {
			next = c.Now().Add(2*time.Hour + 14*time.Minute)
		}
		MarketStatus(true, next, MarketStatusOptions{})
	}), 500, 300)
	tt.Frame()
	if !tt.HasText("02:14:00") || !tt.HasText("Closes in") {
		t.Fatalf("texts %q", tt.Texts())
	}
	tt.Advance(61500 * time.Millisecond)
	if !tt.HasText("02:12:59") {
		t.Errorf("after a minute %q", tt.Texts())
	}
}

func TestRiskMeterNames(t *testing.T) {
	tt := ui.NewTester(padded(func() { RiskMeter(5, RiskMeterOptions{}) }), 500, 300)
	settles(t, tt)
	if !tt.HasText("Very high") || !tt.HasText("5 of 5") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestSplitBillOverflowFaces(t *testing.T) {
	people := 6
	tt := ui.NewTester(padded(func() { SplitBill(70, &people, "USD", SplitBillOptions{}) }), 500, 300)
	settles(t, tt)
	if tt.HasText("+1") {
		t.Fatalf("six people need no overflow: %q", tt.Texts())
	}
	click(t, tt, "Increase")
	settles(t, tt)
	if !tt.HasText("+1") || !tt.HasText("USD 10.00") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestStatementTotals(t *testing.T) {
	rows := []Transaction{{Merchant: "Payroll", Category: "Salary", Amount: 100}, {Merchant: "Rent", Category: "Home", Amount: -40},
		{Merchant: "Cafe", Category: "Dining", Amount: -5}}
	tt := ui.NewTester(padded(func() { Statement("May", rows, "USD", StatementOptions{}) }), 500, 600)
	settles(t, tt)
	for _, want := range []string{"USD 100.00", "USD 45.00", "USD 55.00", "Money in", "Money out"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in %q", want, strings.Join(tt.Texts(), " | "))
		}
	}
}
