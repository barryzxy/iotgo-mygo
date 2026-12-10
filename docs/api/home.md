# home

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `AirQuality(aqi int; o AirQualityOptions) ui.Element`

“空气质量”在圆环上显示空气质量指数。

### `Automation(r Rule; on *bool; o AutomationOptions) ui.Element`

自动化显示了一个带有开关的“当……则……”规则；提示“切换”。

### `Blinds(name string; open *float64; o BlindsOptions) ui.Element`

百叶窗滑开和滑上；提示音“滴”。

### `Camera(name string; frame *ui.Bitmap; at time.Time; o CameraOptions) ui.Element`

摄像头显示实时画面；无画面表示离线。

### `Device(name string; mark string; on *bool; o DeviceOptions) ui.Element`

“设备”是一个切换一个设备的图块；提示“切换”。

### `Energy(use []float64; o EnergyOptions) ui.Element`

能耗图表显示每个周期的能耗；将鼠标悬停在图表上即可读取条形图。

### `Fan(name string; speed *int; o FanOptions) ui.Element`

风扇设定速度；扇叶随之旋转；提示音“滴”。

### `Garage(name string; open *bool; o GarageOptions) ui.Element`

车库打开和关闭车库门；提示“切换”。

### `HomeSummary(s HomeStatus; o HomeSummaryOptions) ui.Element`

HomeSummary 总览家居状态。status 按值传入，故

### `Humidity(percent float64; o HumidityOptions) ui.Element`

Humidity 用舒适带衡量相对湿度。

### `Light(name string; on *bool; level *float64; tone *int; o LightOptions) ui.Element`

Light 开关灯、调光调色；cue Toggle。

### `Lock(name string; locked *bool; o LockOptions) ui.Element`

Lock 按住后上锁/解锁；cue Success。

### `Plug(name string; on *bool; watts float64; o PlugOptions) ui.Element`

Plug 开关插座并显示功率；cue Toggle。

### `Rooms(rooms []Room; picked *string; o RoomsOptions) ui.Element`

Rooms 从标签条选房间；cue Select。

### `Scene(scenes []SceneItem; active *string; o SceneOptions) ui.Element`

Scene 运行家居场景之一；cue Tap。

### `Sensors(sensors []Sensor; o SensorsOptions) ui.Element`

Sensors 列出门窗传感器及状态。

### `Speaker(name string; tr Track; playing *bool; volume *float64; o SpeakerOptions) ui.Element`

Speaker 播放曲目并调音量；cue Tick。

### `Sprinklers(zones []Zone; running *string; o SprinklersOptions) ui.Element`

Sprinklers 带倒计时运行一区；cue Toggle。

### `Thermostat(name string; target *float64; current float64; o ThermostatOptions) ui.Element`

Thermostat 拨目标温度；cue Tick。

### `Vacuum(name string; state *VacuumState; battery float64; o VacuumOptions) ui.Element`

Vacuum 启动并回充扫地机；cue Tap。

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

