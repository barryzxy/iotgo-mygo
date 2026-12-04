# finance

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `AccountCard(c *ui.Context, bank string; last4 string; o AccountCardOptions)`

AccountCard is a bank card face with a masked number.

### `Allocation(c *ui.Context, label string; parts []AllocationPart)`

Allocation shows shares as a donut; hover lifts a class.

### `Balance(c *ui.Context, amount float64; currency string; hidden *bool; o BalanceOptions)`

Balance shows rolling digits with a hide toggle; cue Toggle.

### `Bills(c *ui.Context, bills []Bill; paid *[]bool; currency string; o BillsOptions)`

Bills lists due bills under their unpaid total; cue Success.

### `Budget(c *ui.Context, rows []BudgetItem; currency string; o BudgetOptions)`

Budget shows category budgets with bars warming as they fill.

### `CardControls(c *ui.Context, frozen *bool; online *bool; limit *float64; currency string; o CardControlsOptions)`

CardControls switches freeze and online, sets a limit; cue Toggle.

### `CashFlow(c *ui.Context, months []FlowMonth; currency string; o CashFlowOptions)`

CashFlow charts monthly in and out; hover shows a month.

### `Categorize(c *ui.Context, transaction Transaction; categories []string; selected *int; currency string; o CategorizeOptions)`

Categorize picks a transaction's category from chips; cue Select.

### `Converter(c *ui.Context, amount *string; rate float64; from string; to string; o ConverterOptions)`

Converter turns an amount into another currency; cue Tick.

### `CreditScore(c *ui.Context, score int; o CreditScoreOptions)`

CreditScore shows a score on a banded, sweeping arc.

### `Depth(c *ui.Context, bids []BookLevel; asks []BookLevel; currency string; o DepthOptions)`

Depth charts cumulative bids and asks as meeting steps.

### `Dividends(c *ui.Context, payments []Dividend; currency string; o DividendsOptions)`

Dividends lists payments by date under their total.

### `ExchangeRate(c *ui.Context, pair string; rate float64; change float64; o ExchangeRateOptions)`

ExchangeRate shows a pair "BASE/QUOTE" with rate, change and trend.

### `Holdings(c *ui.Context, positions []Holding; currency string; o HoldingsOptions)`

Holdings lists positions with value and change under a total.

### `Invoice(c *ui.Context, number string; status string; lines []Charge; tax float64; currency string; o InvoiceOptions)`

Invoice shows lines, subtotal, tax, total and a status chip.

### `LoanCalc(c *ui.Context, principal float64; annualRate float64; years int; currency string; o LoanCalcOptions)`

LoanCalc shows the monthly payment and cost split; rolls.

### `MarketStatus(c *ui.Context, open bool; next time.Time; o MarketStatusOptions)`

MarketStatus shows open or closed with a countdown.

### `Mortgage(c *ui.Context, principal float64; annualRate float64; years int; currency string; o MortgageOptions)`

Mortgage charts principal against interest each year.

### `NetWorth(c *ui.Context, points []NetPoint; currency string; o NetWorthOptions)`

NetWorth charts assets minus debts over time.

### `OrderBook(c *ui.Context, bids []BookLevel; asks []BookLevel; currency string; o OrderBookOptions)`

OrderBook shows asks over bids with depth; changed rows flash.

### `OrderTicket(c *ui.Context, quantity *int; price float64; currency string; o OrderTicketOptions)`

OrderTicket sets a quantity, then buys or sells; cue Success.

### `Payees(c *ui.Context, payees []Payee; query *string; selected *int; o PayeesOptions)`

Payees filters saved payees and picks one; cue Select.

### `PaymentRequest(c *ui.Context, amount float64; payer string; currency string; paid *bool; o PaymentRequestOptions)`

PaymentRequest shows who asks for how much; cue Success.

### `PnL(c *ui.Context, value float64; currency string; o PnLOptions)`

PnL shows profit and loss in sign color; rolls.

### `PriceAlert(c *ui.Context, direction AlertDirection; target float64; current float64; currency string; active *bool; o PriceAlertOptions)`

PriceAlert rings its bell when a price crosses; cue Notify.

### `Receipts(c *ui.Context, receipts []Receipt; currency string; o ReceiptsOptions)`

Receipts lists scanned receipts and their total.

### `RiskMeter(c *ui.Context, level int; o RiskMeterOptions)`

RiskMeter marks risk one through five on a colored scale.

### `SavingsGoal(c *ui.Context, name string; saved float64; target float64; date string; currency string; o SavingsGoalOptions)`

SavingsGoal shows saved progress toward a target date.

### `Spending(c *ui.Context, rows []Spend; currency string; o SpendingOptions)`

Spending shows a split bar and each category's share.

### `SplitBill(c *ui.Context, total float64; people *int; currency string; o SplitBillOptions)`

SplitBill splits a total among people; cue Tick.

### `Statement(c *ui.Context, month string; rows []Transaction; currency string; o StatementOptions)`

Statement shows a month's rows, money in and out, net.

### `Subscriptions(c *ui.Context, rows []Subscription; currency string; o SubscriptionsOptions)`

Subscriptions lists recurring charges with their next renewal.

### `TaxSummary(c *ui.Context, income float64; deductions float64; rate float64; currency string; o TaxSummaryOptions)`

TaxSummary shows income, deductions, taxable income and tax due.

### `Ticker(c *ui.Context, symbol string; price float64; change float64; currency string; o TickerOptions)`

Ticker shows a quote that flashes as the price moves.

### `TickerTape(c *ui.Context, items []TickerItem; currency string)`

TickerTape scrolls a dark strip of quotes in a loop.

### `TransactionRow(c *ui.Context, row Transaction; currency string)`

TransactionRow shows one transaction; it fades in.

### `Transactions(c *ui.Context, rows []Transaction; currency string; o TransactionsOptions)`

Transactions lists rows under day headings, income in green.

### `Transfer(c *ui.Context, from string; to string; amount *string; currency string; confirmed *bool; o TransferOptions)`

Transfer moves an amount between accounts on confirm; cue Send.

### `Wallet(c *ui.Context, coins []Coin; currency string; sent *int; o WalletOptions)`

Wallet shows coin balances under their total; cue Send.

### `Watchlist(c *ui.Context, items []WatchItem; currency string; selected *int; o WatchlistOptions)`

Watchlist lists symbols with sparklines and change; cue Select.

## 类型

### `type AccountCardOptions { Mask, Holder, Expires, Network string }`

### `type AlertDirection { uint8 }`

### `type AllocationPart { Name string; Share float64 }`

### `type BalanceOptions { Label, Show, Hide, Mask, Change string }`

### `type Bill { Name, Due string; Amount float64; Icon string; Overdue bool }`

### `type BillsOptions { Title, Pay, PayFor, Paid, AllPaid string }`

### `type BookLevel { Price, Amount float64 }`

### `type BudgetItem { Category string; Used, Limit float64 }`

### `type BudgetOptions { Title, Left, Over, Of string }`

### `type CardControlsOptions { Title, Freeze, FreezeNote, Online, OnlineNote, Limit, Frozen string }`

### `type CashFlowOptions { Title, In, Out, Net string }`

### `type CategorizeOptions { Title string; Icons []string }`

### `type Charge { Label string; Amount float64 }`

### `type Coin { Symbol, Name string; Amount float64; Value float64 }`

### `type ConverterOptions { Invalid, Rate string }`

### `type CreditScoreOptions { Title, Note, Poor, Fair, Good, Excellent string }`

### `type DepthOptions { Title, Bids, Asks string }`

### `type Dividend { Symbol, Name, Date string; Amount float64 }`

### `type DividendsOptions { Title string }`

### `type ExchangeRateOptions { Points []float64; Per string }`

### `type FlowMonth { Label string; In, Out float64 }`

### `type Holding { Symbol, Name string; Shares, Price float64; Change float64 }`

### `type HoldingsOptions { Title, Shares string }`

### `type InvoiceOptions { Subtotal, Tax, Total, To, Date string }`

### `type LoanCalcOptions { Title, Payment, Amount, Rate, Term, Year, Years, Principal, Interest string }`

### `type MarketStatusOptions { Open, Closed, Next, DateFormat, Opens, Closes string }`

### `type MortgageOptions { Title, Payment, Year, Principal, Interest string }`

### `type NetPoint { Label string; Assets, Debts float64 }`

### `type NetWorthOptions { Value, Assets, Debts string }`

### `type OrderBookOptions { Title, Bids, Asks, Price, Amount, Spread string }`

### `type OrderTicketOptions { Title, Quantity, Decrease, Increase, Buy, Sell, Price, Total string }`

### `type Payee { Name, Detail string }`

### `type PayeesOptions { Title, Placeholder, Empty string }`

### `type PaymentRequestOptions { Pay, Paid, Requests, Note string }`

### `type PnLOptions { Label, Period string; Basis float64 }`

### `type PriceAlertOptions { Above, Below, Now, Triggered, Watching string }`

### `type Receipt { Merchant, Date string; Items int; Amount float64 }`

### `type ReceiptsOptions { Title, Total, Item, Items, Empty string }`

### `type RiskMeterOptions { Title, Low, High, Of string; Levels [5]string }`

### `type SavingsGoalOptions { Icon, Target, Of, Left, Reached string }`

### `type Spend { Category string; Amount float64 }`

### `type SpendingOptions { Title string }`

### `type SplitBillOptions { Title, People, Each, Decrease, Increase string }`

### `type StatementOptions { In, Out, Total string }`

### `type Subscription { Name, Next string; Amount float64; Plan, Icon string }`

### `type SubscriptionsOptions { Title, Renews string }`

### `type TaxSummaryOptions { Title, Income, Deductions, Taxable, Tax, Effective, Keep string }`

### `type TickerItem { Symbol string; Price float64; Change float64 }`

### `type TickerOptions { Name string }`

### `type Transaction { Merchant, Category string; Amount float64; When, Icon string }`

### `type TransactionsOptions { Title, Empty string }`

### `type TransferOptions { Title, From, To, Amount, Confirm, Invalid, Done, SentTo string }`

### `type WalletOptions { Title, Send, SendFor, Sent string }`

### `type WatchItem { Symbol, Name string; Price, Change float64; Points []float64 }`

### `type WatchlistOptions { Title string }`

## 常量

### `Above AlertDirection`

### `Below `

