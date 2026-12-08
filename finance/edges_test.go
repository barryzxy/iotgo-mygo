package finance

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestBillsBannerKeyFreeOfNames(t *testing.T) {
	bills, paid := []Bill{{Name: "all", Due: "Nov 1", Amount: 900}, {Name: "Phone", Due: "Nov 4", Amount: 40}}, []bool{true, true}
	tt := ui.NewTester(padded(func() { Bills(bills, &paid, "USD", BillsOptions{}) }), 500, 400)
	settles(t, tt)
	if !tt.HasText("All bills paid") {
		t.Errorf("no banner: %q", tt.Texts())
	}
}

func TestOrderTicketButtonsLeaveQuantity(t *testing.T) {
	// 买卖两颗按钮只下单、不动数量：点过它们，数量还得停在原处。
	quantity := 1
	tt := ui.NewTester(padded(func() {
		OrderTicket(&quantity, 100, "USD", OrderTicketOptions{})
	}), 500, 400)
	settles(t, tt)
	click(t, tt, "Buy")
	click(t, tt, "Sell")
	if quantity != 1 {
		t.Errorf("Buy and Sell moved the quantity to %d", quantity)
	}
	click(t, tt, "Increase")
	if quantity != 2 {
		t.Errorf("Increase left the quantity at %d", quantity)
	}
}

func TestBookMidpointNearMaxFloat(t *testing.T) {
	bids, asks := []BookLevel{{Price: 1e308, Amount: 1}}, []BookLevel{{Price: 1.1e308, Amount: 1}}
	tt := ui.NewTester(padded(func() {
		OrderBook(bids, asks, "USD", OrderBookOptions{})
		Depth(bids, asks, "USD", DepthOptions{})
	}), 500, 700)
	settles(t, tt)
}

func TestNetWorthChangeNearMaxFloat(t *testing.T) {
	points := []NetPoint{{Label: "Jan", Assets: 1e308}, {Label: "Feb", Assets: 1.1e308}}
	tt := ui.NewTester(padded(func() { NetWorth(points, "USD", NetWorthOptions{}) }), 500, 500)
	settles(t, tt)
	if !tt.HasText("+10.00%") {
		t.Errorf("change: %q", tt.Texts())
	}
	tiny := []NetPoint{{Label: "Jan", Assets: 1e-306}, {Label: "Feb", Assets: 10}}
	panics(t, func() { ui.Render(func() { NetWorth(tiny, "USD", NetWorthOptions{}) }, 500, 500, 1) })
}

func TestDepthCenterLabelMatchesAxis(t *testing.T) {
	bids, asks := []BookLevel{{Price: 90, Amount: 1}, {Price: 99, Amount: 1}}, []BookLevel{{Price: 101, Amount: 1}, {Price: 102, Amount: 1}}
	tt := ui.NewTester(padded(func() { Depth(bids, asks, "USD", DepthOptions{}) }), 500, 400)
	settles(t, tt)
	if !tt.HasText("USD 96.00") || tt.HasText("USD 100.00") {
		t.Errorf("axis labels: %q", tt.Texts())
	}
}
