# home

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `AirQuality(c *ui.Context, aqi int; o AirQualityOptions)`

AirQuality shows the air quality index on a ring.

### `Automation(c *ui.Context, r Rule; on *bool; o AutomationOptions)`

Automation shows a when-then rule with a switch; cue Toggle.

### `Blinds(c *ui.Context, name string; open *float64; o BlindsOptions)`

Blinds slides blinds open and shut; cue Tick.

### `Camera(c *ui.Context, name string; frame *ui.Bitmap; at time.Time; o CameraOptions)`

Camera shows a live frame; nil frame is offline.

### `Device(c *ui.Context, name string; mark string; on *bool; o DeviceOptions)`

Device is a tile that switches one device; cue Toggle.

### `Energy(c *ui.Context, use []float64; o EnergyOptions)`

Energy charts energy use per period; hover reads a bar.

### `Fan(c *ui.Context, name string; speed *int; o FanOptions)`

Fan sets speed; its blades spin to match; cue Tick.

### `Garage(c *ui.Context, name string; open *bool; o GarageOptions)`

Garage opens and closes a garage door; cue Toggle.

### `HomeSummary(c *ui.Context, s HomeStatus; o HomeSummaryOptions)`

HomeSummary is an overview of the home's state.

### `Humidity(c *ui.Context, percent float64; o HumidityOptions)`

Humidity gauges relative humidity against a comfort band.

### `Light(c *ui.Context, name string; on *bool; level *float64; tone *int; o LightOptions)`

Light switches a lamp, dims and tints it; cue Toggle.

### `Lock(c *ui.Context, name string; locked *bool; o LockOptions)`

Lock locks and unlocks after a held press; cue Success.

### `Plug(c *ui.Context, name string; on *bool; watts float64; o PlugOptions)`

Plug switches an outlet, showing its draw; cue Toggle.

### `Rooms(c *ui.Context, rooms []Room; picked *string; o RoomsOptions)`

Rooms picks a room from a tab strip; cue Select.

### `Scene(c *ui.Context, scenes []SceneItem; active *string; o SceneOptions)`

Scene runs one of the home's scenes; cue Tap.

### `Sensors(c *ui.Context, sensors []Sensor; o SensorsOptions)`

Sensors lists door and window sensors with their state.

### `Speaker(c *ui.Context, name string; tr Track; playing *bool; volume *float64; o SpeakerOptions)`

Speaker plays a track and sets volume; cue Tick.

### `Sprinklers(c *ui.Context, zones []Zone; running *string; o SprinklersOptions)`

Sprinklers runs one zone with a countdown; cue Toggle.

### `Thermostat(c *ui.Context, name string; target *float64; current float64; o ThermostatOptions)`

Thermostat dials a target temperature; cue Tick.

### `Vacuum(c *ui.Context, name string; state *VacuumState; battery float64; o VacuumOptions)`

Vacuum starts and docks a robot vacuum; cue Tap.

## 类型

### `type AirQualityOptions { Title, Index string; Bands [4]string; Pollutants []Pollutant }`

### `type AutomationOptions { When, Then, Switch string }`

### `type BlindsOptions { Room, Open, Closed, Level, Position string }`

### `type CameraOptions { Room, Live, Offline, Format string }`

### `type DeviceOptions { Room, On, Off, Switch string }`

### `type EnergyOptions { Title, Unit, Peak string; Labels []string }`

### `type FanOptions { Room string; Speeds [4]string }`

### `type GarageOptions { Open, Closed, Opening, Closing, OpenDoor, CloseDoor string }`

### `type HomeStatus { Name string; Inside, Energy float64; Lights, On int; Locked bool; Alerts int }`

### `type HomeSummaryOptions { Inside, Lights, Devices, Energy, Degrees, Usage, Locked, Unlocked, Alerts string }`

### `type HumidityOptions { Title, Room, Unit, Dry, Comfortable, Humid string; Low, High float64 }`

### `type LightOptions { Room, Off, Level, Brightness, Switch string; Tones [3]string }`

### `type LockOptions { Hold time.Duration; Locked, Unlocked, Lock, Unlock, HoldLock, HoldOpen string }`

### `type PlugOptions { Room, Watts, Used, Switch string; Today float64 }`

### `type Pollutant { Name, Value, Unit string }`

### `type Room { Name, Icon string; On int }`

### `type RoomsOptions { Label, On string }`

### `type Rule { Name, When, Then, WhenIcon, ThenIcon, Last string }`

### `type SceneItem { Name, Icon string }`

### `type SceneOptions { Title string; Runs *int }`

### `type Sensor { Name, Room, Since string; Kind SensorKind; Open bool }`

### `type SensorKind { int }`

### `type SensorsOptions { Title, Open, Closed, AllClosed, Count, Empty string }`

### `type SpeakerOptions { Room, Play, Pause, Volume string }`

### `type SprinklersOptions { Title, Run, Stop, Length, Left string }`

### `type ThermostatOptions { Min, Max, Step float64; Unit, Now, Heating, Cooling, Idle, Warmer, Cooler string }`

### `type Track { Title, Artist string; Art *ui.Bitmap }`

### `type VacuumOptions { Room, Start, Dock, Battery string; States [3]string }`

### `type VacuumState { int }`

### `type Zone { Name string; Minutes int }`

## 常量

### `Cleaning `

### `Docked VacuumState`

### `DoorSensor SensorKind`

### `Returning `

### `WindowSensor `

