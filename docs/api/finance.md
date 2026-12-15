# finance

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `AccountCard(bank string; last4 string; o AccountCardOptions) ui.Element`

AccountCard 是一张银行卡卡面，号码打了码。

### `Allocation(label string; parts []AllocationPart) ui.Element`

Allocation 把份额画成环形图；悬停会抬起其中一类。

### `Balance(amount float64; currency string; hidden *bool; o BalanceOptions) ui.Element`

Balance 显示滚动的数字，带一个隐藏开关；提示音是 Toggle。

### `Bills(bills []Bill; paid *[]bool; currency string; o BillsOptions) ui.Element`

Bills 在应付总额下列出到期账单；提示音是 Success。

### `Budget(rows []BudgetItem; currency string; o BudgetOptions) ui.Element`

Budget shows category budgets with bars warming as they fill.

### `CardControls(frozen *bool; online *bool; limit *float64; currency string; o CardControlsOptions) ui.Element`

CardControls 切换冻结与线上支付，并设额度；提示音是 Toggle。

### `CashFlow(months []FlowMonth; currency string; o CashFlowOptions) ui.Element`

CashFlow charts monthly in and out; hover shows a month.

### `Categorize(transaction Transaction; categories []string; selected *int; currency string; o CategorizeOptions) ui.Element`

Categorize 从一串 chip 里挑这笔交易的类别；提示音是 Select。

### `Converter(amount *string; rate float64; from string; to string; o ConverterOptions) ui.Element`

Converter turns an amount into another currency; cue Tick.

### `CreditScore(score int; o CreditScoreOptions) ui.Element`

CreditScore shows a score on a banded, sweeping arc.

### `Depth(bids []BookLevel; asks []BookLevel; currency string; o DepthOptions) ui.Element`

Depth charts cumulative bids and asks as meeting steps.

### `Dividends(payments []Dividend; currency string; o DividendsOptions) ui.Element`

Dividends 按日期列出分红，上面是合计。

### `ExchangeRate(pair string; rate float64; change float64; o ExchangeRateOptions) ui.Element`

ExchangeRate shows a pair "BASE/QUOTE" with rate, change and trend.

### `Holdings(positions []Holding; currency string; o HoldingsOptions) ui.Element`

Holdings 在合计下列出持仓，带市值与涨跌。

### `Invoice(number string; status string; lines []Charge; tax float64; currency string; o InvoiceOptions) ui.Element`

Invoice shows lines, subtotal, tax, total and a status chip.

### `LoanCalc(principal float64; annualRate float64; years int; currency string; o LoanCalcOptions) ui.Element`

LoanCalc 显示月供与成本拆分；数字会滚动。

### `MarketStatus(open bool; next time.Time; o MarketStatusOptions) ui.Element`

MarketStatus shows open or closed with a countdown.

### `Mortgage(principal float64; annualRate float64; years int; currency string; o MortgageOptions) ui.Element`

Mortgage charts principal against interest each year.

### `NetWorth(points []NetPoint; currency string; o NetWorthOptions) ui.Element`

NetWorth charts assets minus debts over time.

### `OrderBook(bids []BookLevel; asks []BookLevel; currency string; o OrderBookOptions) ui.Element`

OrderBook 把卖单压在买单上方，并画出两侧深度。

### `OrderTicket(quantity *int; price float64; currency string; o OrderTicketOptions) ui.Element`

OrderTicket sets a quantity, then buys or sells; cue Success.

### `Payees(payees []Payee; query *string; selected *int; o PayeesOptions) ui.Element`

Payees filters saved payees and picks one; cue Select.

### `PaymentRequest(amount float64; payer string; currency string; paid *bool; o PaymentRequestOptions) ui.Element`

PaymentRequest 显示谁在要多少钱；提示音是 Success。

### `PnL(value float64; currency string; o PnLOptions) ui.Element`

PnL 按符号着色显示盈亏；数字会滚动。

### `PriceAlert(direction AlertDirection; target float64; current float64; currency string; active *bool; o PriceAlertOptions) ui.Element`

PriceAlert rings its bell when a price crosses; cue Notify.

### `Receipts(receipts []Receipt; currency string; o ReceiptsOptions) ui.Element`

Receipts 列出扫进来的票据与它们的合计。

### `RiskMeter(level int; o RiskMeterOptions) ui.Element`

RiskMeter marks risk one through five on a colored scale.

### `SavingsGoal(name string; saved float64; target float64; date string; currency string; o SavingsGoalOptions) ui.Element`

SavingsGoal shows saved progress toward a target date.

### `Spending(rows []Spend; currency string; o SpendingOptions) ui.Element`

Spending shows a split bar and each category's share.

### `SplitBill(total float64; people *int; currency string; o SplitBillOptions) ui.Element`

SplitBill splits a total among people; cue Tick.

### `Statement(month string; rows []Transaction; currency string; o StatementOptions) ui.Element`

Statement shows a month's rows, money in and out, net.

### `Subscriptions(rows []Subscription; currency string; o SubscriptionsOptions) ui.Element`

Subscriptions 列出周期性扣费与各自的下一次续费。

### `TaxSummary(income float64; deductions float64; rate float64; currency string; o TaxSummaryOptions) ui.Element`

TaxSummary shows income, deductions, taxable income and tax due.

### `Ticker(symbol string; price float64; change float64; currency string; o TickerOptions) ui.Element`

Ticker shows a quote, tinted by the side it moved to.

### `TickerTape(items []TickerItem; currency string) ui.Element`

TickerTape scrolls a dark strip of quotes in a loop.

### `TransactionRow(row Transaction; currency string) ui.Element`

TransactionRow 显示一笔交易；进场时淡入。

### `Transactions(rows []Transaction; currency string; o TransactionsOptions) ui.Element`

Transactions 按日期标题分行列出，进账用绿。

### `Transfer(from string; to string; amount *string; currency string; confirmed *bool; o TransferOptions) ui.Element`

Transfer moves an amount between accounts on confirm; cue Send.

### `Wallet(coins []Coin; currency string; sent *int; o WalletOptions) ui.Element`

Wallet 在合计下列出各币余额；提示音是 Send。

### `Watchlist(items []WatchItem; currency string; selected *int; o WatchlistOptions) ui.Element`

Watchlist 列出代码，带迷你走势与涨跌；提示音是 Select。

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

