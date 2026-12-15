package finance

import (
	"fmt"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestBalance(t *testing.T) {
	hidden := false
	tt := ui.NewTester(padded(func() { Balance(100, "USD", &hidden, BalanceOptions{}) }), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Hide balance")
	if !hidden || !tt.HasText("••••") {
		t.Errorf("hidden %v texts %q", hidden, tt.Texts())
	}
	cues(t, before, sound.Toggle)
	// 宿主自己把隐藏位改回去也得跟上：旧桥只把信号抄回宿主，外头写进来画面纹丝不动。
	hidden = false
	park(tt)
	if !tt.HasText("USD 100.00") {
		t.Errorf("host write left texts %q", tt.Texts())
	}
}

func TestBalanceOverdraft(t *testing.T) {
	hidden := false
	tt := ui.NewTester(padded(func() { Balance(-25, "USD", &hidden, BalanceOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("USD -25.00") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestAccountCard(t *testing.T) {
	tt := ui.NewTester(padded(func() { AccountCard("My Bank", "1234", AccountCardOptions{}) }), 400, 220)
	settles(t, tt)
	if !tt.HasText("•••• 1234") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestTransactions(t *testing.T) {
	tt := ui.NewTester(padded(func() {
		Transactions([]Transaction{testTransaction()}, "USD", TransactionsOptions{})
	}), 500, 180)
	settles(t, tt)
	if !tt.HasText("Bookstore") || !tt.HasText("USD -24.00") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestTransactionRow(t *testing.T) {
	tt := ui.NewTester(padded(func() { TransactionRow(testTransaction(), "USD") }), 500, 180)
	settles(t, tt)
	if !tt.HasText("Books") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestSpending(t *testing.T) {
	rows := []Spend{{Category: "Food", Amount: 30}, {Category: "Books", Amount: 10}}
	tt := ui.NewTester(padded(func() { Spending(rows, "USD", SpendingOptions{}) }), 500, 250)
	settles(t, tt)
	if !tt.HasText("Food") || !tt.HasText("USD 30.00") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestSpendingZero(t *testing.T) {
	rows := []Spend{{Category: "Food", Amount: 0}, {Category: "Books", Amount: 0}}
	tt := ui.NewTester(padded(func() { Spending(rows, "USD", SpendingOptions{}) }), 500, 250)
	settles(t, tt)
	if !tt.HasText("USD 0.00") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestDerivedOverflow(t *testing.T) {
	panics(t, func() {
		ui.Render(func() {
			Spending([]Spend{{Category: "A", Amount: 1e308}, {Category: "B", Amount: 1e308}}, "USD", SpendingOptions{})
		}, 500, 300, 1)
	})
	panics(t, func() {
		ui.Render(func() {
			Depth([]BookLevel{{Price: 1, Amount: 1e308}, {Price: 2, Amount: 1e308}}, testLevels(), "USD", DepthOptions{})
		}, 500, 300, 1)
	})
	panics(t, func() {
		ui.Render(func() {
			NetWorth([]NetPoint{{Label: "A", Assets: 0, Debts: 1e308}, {Label: "B", Assets: 1e308}}, "USD", NetWorthOptions{})
		}, 500, 300, 1)
	})
}

func TestBudget(t *testing.T) {
	rows := []BudgetItem{{Category: "Food", Used: 120, Limit: 100}}
	tt := ui.NewTester(padded(func() { Budget(rows, "USD", BudgetOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("USD 20.00 over") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestHoldings(t *testing.T) {
	positions := []Holding{{Symbol: "MYGO", Shares: 2, Price: 50, Change: 1.5}}
	tt := ui.NewTester(padded(func() { Holdings(positions, "USD", HoldingsOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("MYGO") || !tt.HasText("USD 100.00") || !tt.HasText("+1.50%") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestTicker(t *testing.T) {
	// 1.0 的视图只装配一次：卡片上的价格是装配时给的，行情跳动要调用方重挂，
	// 不再有「换了个价就闪一下」。
	tt := ui.NewTester(padded(func() { Ticker("MYGO", 100, 1.5, "USD", TickerOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("MYGO") || !tt.HasText("USD 100.00") || !tt.HasText("+1.50%") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestTickerTape(t *testing.T) {
	items := []TickerItem{{Symbol: "MYGO", Price: 100, Change: 1.5}}
	tt := ui.NewTester(padded(func() { TickerTape(items, "USD") }), 500, 180)
	tt.Frame()
	if !tt.Animating() {
		t.Error("ticker tape stopped")
	}
}

func TestTickerTapeLongList(t *testing.T) {
	// 十项的长单，一屏放不下：一圈 12 秒里最后一项也得从窗口里走一遍，
	// 带子不能只让开头几个来回。
	items := make([]TickerItem, 10)
	for i := range items {
		items[i] = TickerItem{Symbol: fmt.Sprintf("SYM%d", i), Price: 100, Change: 1}
	}
	tt := ui.NewTester(padded(func() { TickerTape(items, "USD") }), 500, 180)
	arrived := false
	for range 60 {
		tt.Advance(200 * time.Millisecond)
		if r, ok := tt.Find("SYM9"); ok && r.X+r.W > 0 && r.X < 500 {
			arrived = true
		}
	}
	if !arrived {
		t.Error("the last symbol never crossed the window")
	}
}

func TestTickerTapeKeepsPeriod(t *testing.T) {
	// 一圈就是「两遍内容之间的距离」：走满 12 秒，同一条行该回到原处，
	// 差出去就说明位移与周期没对上，接缝处会跳。
	items := make([]TickerItem, 10)
	for i := range items {
		items[i] = TickerItem{Symbol: fmt.Sprintf("SYM%d", i), Price: 100, Change: 1}
	}
	tt := ui.NewTester(padded(func() { TickerTape(items, "USD") }), 500, 180)
	tt.Advance(3 * time.Second)
	before, _ := tt.Find("SYM3")
	tt.Advance(12 * time.Second)
	after, _ := tt.Find("SYM3")
	// 容差取两帧的行程：Advance 落在帧边上，允许差一点点，差出几十像素就是位移算错了。
	if delta := after.X - before.X; delta < -6 || delta > 6 {
		t.Errorf("a cycle drifted by %v", delta)
	}
}

func TestWatchlist(t *testing.T) {
	selected := -1
	items := []WatchItem{{Symbol: "MYGO", Price: 100, Change: 1.5, Points: []float64{1, 2, 1.5}}}
	tt := ui.NewTester(padded(func() { Watchlist(items, "USD", &selected, WatchlistOptions{}) }), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "MYGO")
	if selected != 0 {
		t.Errorf("selected %d", selected)
	}
	cues(t, before, sound.Select)
}
