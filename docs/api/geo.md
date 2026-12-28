# geo

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `AddressLookup(query *ui.Signal[string]; addresses []Address; chosen *ui.Signal[string]; o AddressLookupOptions) ui.Element`

AddressLookup suggests addresses as you type; picking cues Select. query and

### `Cluster(count int; o ClusterOptions) ui.Element`

Cluster is grouped pins with their count.

### `Compass[V ui.FloatValue](heading V; o CompassOptions) ui.Element`

Compass is a dial; its needle turns the short way. The heading is any

### `Coordinates(at *ui.Signal[Point]; o CoordinatesOptions) ui.Element`

Coordinates edits a point as numbers; Copy cues Pop. at is a signal, since both

### `DeliveryTracker[V ui.FloatValue](route []Point; progress V; o DeliveryTrackerOptions) ui.Element`

DeliveryTracker moves a courier along a route by progress. Progress is any

### `Directions(steps []Step; o DirectionsOptions) ui.Element`

Directions lists a route's steps on a rail, with totals.

### `Distance(m float64; o DistanceOptions) ui.Element`

Distance is a pill with distance and optional time.

### `Elevation(samples []float64; length float64; o ElevationOptions) ui.Element`

Elevation is a route's height profile; hover reads a point.

### `Geofence(center Point; radius *ui.Signal[float64]; o GeofenceOptions) ui.Element`

Geofence sizes a radius with a slider; cue Tick. radius is a signal because the

### `LocationSearch(query *ui.Signal[string]; places []Place; picked *ui.Signal[string]; o LocationSearchOptions) ui.Element`

LocationSearch filters places by name or address; cue Select. query and picked

### `MapCanvas(view *ui.Signal[View]; pins []MapPin; o MapCanvasOptions) ui.Element`

// MapCanvas is a drawn map; drag pans; cue Tick. view is a signal

### `Pin(label string; o PinOptions) ui.Element`

Pin is a map pin that drops again; cue Drop.

### `PlaceCard(p *ui.Signal[Place]; o PlaceCardOptions) ui.Element`

PlaceCard shows a place with its photo, rating and hours. p is a signal: the

### `RegionSelect(countries []Country; country *ui.Signal[string]; region *ui.Signal[string]; o RegionSelectOptions) ui.Element`

RegionSelect picks a country, then a region; cue Select. Both picks are signals

### `StoreLocator(stores []Store; picked *ui.Signal[string]; o StoreLocatorOptions) ui.Element`

StoreLocator lists stores over a centering map; cue Select. picked is a signal,

### `TileMap(view *ui.Signal[View]; pins []MapPin; o TileMapOptions) ui.Element`

// TileMap draws live map tiles with pins over them. view is a signal

## 类型

### `type Address { Line, City string }`

### `type AddressLookupOptions { Placeholder, Empty, Join string }`

### `type ClusterOptions { Label, More string }`

### `type CompassOptions { Label, Degrees string; Points [8]string }`

### `type CoordinatesOptions { Lat, Lng, Invalid, Copy, Copied string; Sides [4]string }`

### `type Country { Name string; Regions []string }`

### `type DeliveryTrackerOptions { Courier, Role, ETA, Arrived string; Photo *ui.Bitmap; Minutes int }`

### `type DirectionsOptions { Title, Time, Hours, Arrive string; Imperial bool; Units Units }`

### `type DistanceOptions { Icon, Time, Hours string; Minutes int; Imperial bool; Units Units }`

### `type ElevationOptions { Title, High, Low, At string; Imperial bool; Units Units }`

### `type GeofenceOptions { Label string; Min, Max, Step float64; Imperial bool; Units Units }`

### `type LocationSearchOptions { Placeholder, Empty string; From *Point; Imperial bool; Units Units }`

### `type MapCanvasOptions { Label, ZoomIn, ZoomOut string; Height float32; MinZoom, MaxZoom float64; Units Units }`

### `type MapPin { Name string; At Point }`

### `type PinOptions { Tint int }`

### `type Place { Name, Address, Icon, Hours string; At Point; Rating float64; Reviews int; Open bool; Photo *ui.Bitmap }`

### `type PlaceCardOptions { Open, Closed, Reviews string }`

### `type Point { Lat, Lng float64 }`

### `type RegionSelectOptions { Country, Region string }`

### `type Step { Text, Turn string; Meters float64; Minutes int }`

### `type Store { Name, Address string; At Point; Open bool }`

### `type StoreLocatorOptions { Label, Open, Closed string; From *Point; Imperial bool; Units Units }`

### `type TileMapOptions { Label string; Width, Height float32 (Width and Height are the map viewport in pixels.); Zoom int (Zoom is the tile level, 1 to 19.); TileURL string (TileURL is a {z}/{x}/{y} template; OpenStreetMap by default.); TileSize int (TileSize is one tile's edge; 256 by default.) }`

### `type Units { Meters, Kilometers, Feet, Miles string }`

### `type View { Center Point; Zoom float64 }`

