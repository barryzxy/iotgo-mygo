# shop

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `AddToCart(label string; added *bool; o AddToCartOptions) ui.Element`

AddToCart adds with a flying dot and check; cue Pop.

### `Bundle(items []Product; selected *[]bool; currency string; o BundleOptions) ui.Element`

Bundle picks items for a bundle price; cue Toggle.

### `CartDrawer(items []CartItem; currency string; checkout *bool; o CartDrawerOptions) ui.Element`

CartDrawer shows cart items, the subtotal and checkout; cue Open.

### `CartIcon(count *int; o CartIconOptions) ui.Element`

CartIcon is a bag whose count badge rolls and bumps. count is the host's int,

### `CartRow(item *CartItem; currency string; removed *bool; o CartRowOptions) ui.Element`

CartRow edits a line's quantity or collapses out; cue Delete.

### `Categories(categories []Category; selected *int; o CategoriesOptions) ui.Element`

Categories shows image tiles that zoom on hover; cue Tap.

### `CheckoutSteps(current *CheckoutStep; o CheckoutStepsOptions) ui.Element`

CheckoutSteps steps through checkout, done stages checked; cue Tick.

### `Compare(products []Product; specs []CompareSpec; currency string) ui.Element`

Compare shows products side by side; differing specs are bold.

### `Coupon(code *string; codes []string; applied *string; o CouponOptions) ui.Element`

Coupon applies a valid code or shakes; cue Success, Error.

### `Delivery(label string; choices []DeliveryOption; currency string; selected *int; o DeliveryOptions) ui.Element`

Delivery picks a speed from priced radio cards; cue Select.

### `FlashSale(title string; ends time.Time; o FlashSaleOptions) ui.Element`

FlashSale is a sale banner counting down in rolling tiles.

### `FreeShipping(amount float64; threshold float64; currency string; o FreeShippingOptions) ui.Element`

FreeShipping fills a bar toward free shipping, green when reached.

### `GiftCard(amount float64; currency string; message string; o GiftCardOptions) ui.Element`

GiftCard is a card face: amount, message, sender, code.

### `Loyalty(points int; tier string; next int; o LoyaltyOptions) ui.Element`

Loyalty shows points, the tier and progress to the next.

### `MiniCart(items []CartItem; currency string; open *bool; o MiniCartOptions) ui.Element`

MiniCart is a counted bag opening the cart; cue Open.

### `OrderCard(number string; when time.Time; total float64; currency string; status OrderStage; opened *bool; o OrderCardOptions) ui.Element`

OrderCard shows number, date, total and status; cue Tap.

### `OrderStatus(current OrderStage; o OrderStatusOptions) ui.Element`

OrderStatus tracks an order through icon steps and filling lines.

### `OrderSummary(lines []SummaryLine; currency string; o OrderSummaryOptions) ui.Element`

OrderSummary shows lines, green discounts and a rolling total.

### `ProductCard(p Product; currency string; added *bool; o ProductCardOptions) ui.Element`

ProductCard shows image, price, rating and add; cue Pop.

### `ProductGallery(images []*ui.Bitmap; selected *int; o ProductGalleryOptions) ui.Element`

ProductGallery shows a main image over thumbnails; cue Select.

### `ProductPrice(current float64; old float64; currency string; o ProductPriceOptions) ui.Element`

ProductPrice shows a price, the struck old price, the saving.

### `QandA(questions *[]Question; draft *string; o QandAOptions) ui.Element`

QandA lists answered questions and asks new ones; cue Send.

### `Receipt(number string; items []CartItem; currency string; o ReceiptOptions) ui.Element`

Receipt is an itemized slip with dashed rules and total.

### `Recently(label string; products []Product; currency string) ui.Element`

Recently is a scrolling strip of recently viewed products.

### `Returns(items []Product; currency string; reasons []string; selected *int; reason *string; o ReturnsOptions) ui.Element`

Returns picks an item and a reason chip; cue Select.

### `ReviewCard(review Review; helpful *bool; o ReviewCardOptions) ui.Element`

ReviewCard shows a review and a helpful vote; cue Pop.

### `Reviews(reviews []Review; o ReviewsOptions) ui.Element`

Reviews shows the average, bars per star and the reviews.

### `SaleBadge(percent int; o SaleBadgeOptions) ui.Element`

SaleBadge is a tagged discount badge that wobbles in.

### `Seller(name string; rating float64; followed *bool; o SellerOptions) ui.Element`

Seller shows avatar, rating and a follow pill; cue Toggle.

### `ShopFilters(low *float64; high *float64; brands []string; chosen *[]bool; rating *int; o ShopFiltersOptions) ui.Element`

ShopFilters edits price, brands and a minimum rating; cue Toggle.

### `SizeGuide(rows []SizeRow; open *bool; o SizeGuideOptions) ui.Element`

SizeGuide opens a striped size table popover; cue Open.

### `SortBar(count int; sort *string; choices []string; o SortBarOptions) ui.Element`

SortBar shows the count and a sort menu; cue Select.

### `Specs(groups []SpecGroup) ui.Element`

Specs shows specification rows under group headings.

### `Stock(count int; o StockOptions) ui.Element`

Stock is a colored pill: in stock, low or out.

### `StoreHours(now time.Time; hours []DayHours; o StoreHoursOptions) ui.Element`

StoreHours shows open now, the next change and the week.

### `ThankYou(number string; o ThankYouOptions) ui.Element`

ThankYou confirms an order with check and confetti; cue Success.

### `Tracking(events []TrackEvent; o TrackingOptions) ui.Element`

Tracking shows carrier events on a rail, latest done ringed.

### `Upsell(label string; products []Product; currency string; added *[]bool; o UpsellOptions) ui.Element`

Upsell is a row of related products; cue Pop.

### `Variants(colors []VariantStock; sizes []VariantStock; color *int; size *int; o VariantsOptions) ui.Element`

Variants picks a swatch and size, sold-out struck; cue Select.

### `Wishlist(p Product; currency string; saved *bool; o WishlistOptions) ui.Element`

Wishlist is a product row with a heart; cue Toggle.

## 类型

### `type AddToCartOptions { Label, Added string }`

### `type BundleOptions { Title, Total, Save string; Off float64 }`

### `type CartDrawerOptions { Title, Empty, Subtotal, Checkout, Note string }`

### `type CartIconOptions { Label, Items string }`

### `type CartItem { Product Product; Quantity int }`

### `type CartRowOptions { Decrease, Increase, Remove, Each string }`

### `type CategoriesOptions { Item, Items string }`

### `type Category { Name string; Image *ui.Bitmap; Count int }`

### `type CheckoutStep { uint8 }`

### `type CheckoutStepsOptions { Cart, Shipping, Payment, Done string }`

### `type CompareSpec { Name string; Values []string }`

### `type CouponOptions { Placeholder, Apply, Invalid, Applied string }`

### `type DayHours { Day, Open, Close string }`

### `type DeliveryOption { Name, Date string; Price float64 }`

### `type DeliveryOptions { Free string }`

### `type FlashSaleOptions { Subtitle, Ended string; Hours, Minutes, Seconds string }`

### `type FreeShippingOptions { Remaining, Free string }`

### `type GiftCardOptions { Title, From, Code string }`

### `type LoyaltyOptions { Next, NextTier, Top, Points string }`

### `type MiniCartOptions { Cart, Empty, Subtotal, Each, More string }`

### `type OrderCardOptions { Open string; Placed, Packed, Shipped, Delivered string; Date, More string (Date lays out the order date; More counts hidden images.); Images []*ui.Bitmap }`

### `type OrderStage { uint8 }`

### `type OrderStatusOptions { Placed, Packed, Shipped, Delivered string; Dates [4]string }`

### `type OrderSummaryOptions { Title, Total string }`

### `type Product { Name, Brand string; Price float64; OldPrice float64 (OldPrice is the price before a sale, 0 without one.); Stock int; Image *ui.Bitmap; Rating float64 (Rating is the mean of Reviews ratings, 0 with none.); Reviews int }`

### `type ProductCardOptions { Add, Added, SoldOut string; Sale string (Sale words the badge, "%d" taking the percent off.) }`

### `type ProductGalleryOptions { Item, Previous, Next string }`

### `type ProductPriceOptions { Save, Saving string }`

### `type QandAOptions { Placeholder, Ask, Empty, None, Q, A string }`

### `type Question { Text, Answer string }`

### `type ReceiptOptions { Title, Total, Each, Meta string }`

### `type ReturnsOptions { Reason string }`

### `type Review { Rating int; Author, Title string; Text string; Helpful int }`

### `type ReviewCardOptions { Helpful string }`

### `type ReviewsOptions { Count string }`

### `type SaleBadgeOptions { Format string }`

### `type SellerOptions { Follow, Following, Meta string; Verified bool; Image *ui.Bitmap }`

### `type ShopFiltersOptions { Title, Price, Brands, Rating string; Stars, Up string (Stars names a rating row; Up follows its stars.); Currency string; Min, Max, Step float64 }`

### `type SizeGuideOptions { Guide, Size, Chest, Waist string }`

### `type SizeRow { Size, Chest, Waist string }`

### `type SortBarOptions { Count, Sort string }`

### `type SpecGroup { Name, Icon string; Rows []SpecRow }`

### `type SpecRow { Name, Value string }`

### `type StockOptions { In, Low, Out string }`

### `type StoreHoursOptions { Title, Open, Closed, Shut, Closes, Opens string }`

### `type SummaryLine { Label string; Amount float64 }`

### `type ThankYouOptions { Title, Order, Note string }`

### `type TrackEvent { Label, Location string; Time time.Time; Done bool }`

### `type TrackingOptions { Time string }`

### `type UpsellOptions { Add, Added string }`

### `type VariantStock { Name string; Stock int; Swatch style.Color }`

### `type VariantsOptions { Color, Size, Stock string }`

### `type WishlistOptions { Save, Saved string }`

## 常量

### `Cart CheckoutStep`

### `Delivered `

### `Done `

### `Packed `

### `Payment `

### `Placed OrderStage`

### `Shipped `

### `Shipping `

