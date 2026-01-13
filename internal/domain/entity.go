package domain

// City は市の情報を表す
type City struct {
	Name string
	Code string
}

// WeatherForecast は天気予報情報を表す
type WeatherForecast struct {
	Date        string
	DateLabel   string // 今日、明日、明後日
	Telop       string // 天気
	Detail      string // 詳細
	Temperature Temperature
}

// Temperature は気温情報を表す
type Temperature struct {
	Min string
	Max string
}

// WeatherResponse はAPIからのレスポンスを表す
type WeatherResponse struct {
	Title       string
	PublishingOffice string
	Forecasts   []WeatherForecast
}
