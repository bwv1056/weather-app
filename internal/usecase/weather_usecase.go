package usecase

import (
	"errors"
	"weather-app/internal/domain"
)

// WeatherUsecase は天気情報取得のユースケース
type WeatherUsecase struct {
	cityRepo    domain.CityRepository
	weatherRepo domain.WeatherRepository
}

// NewWeatherUsecase はWeatherUsecaseのコンストラクタ
func NewWeatherUsecase(cityRepo domain.CityRepository, weatherRepo domain.WeatherRepository) *WeatherUsecase {
	return &WeatherUsecase{
		cityRepo:    cityRepo,
		weatherRepo: weatherRepo,
	}
}

// GetWeatherByCityName は市名から天気情報を取得する
func (u *WeatherUsecase) GetWeatherByCityName(cityName string) (*domain.WeatherResponse, error) {
	if cityName == "" {
		return nil, errors.New("市の名前を入力してください")
	}

	// 市名から市町村コードを取得
	city, err := u.cityRepo.FindCityByName(cityName)
	if err != nil {
		return nil, err
	}

	// 市町村コードから天気情報を取得
	weather, err := u.weatherRepo.GetWeatherByCode(city.Code)
	if err != nil {
		return nil, err
	}

	return weather, nil
}
