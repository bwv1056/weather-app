package domain

// CityRepository は市町村コード取得のインターフェース
type CityRepository interface {
	FindCityByName(name string) (*City, error)
}

// WeatherRepository は天気情報取得のインターフェース
type WeatherRepository interface {
	GetWeatherByCode(cityCode string) (*WeatherResponse, error)
}
