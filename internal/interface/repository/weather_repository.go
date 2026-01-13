package repository

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"weather-app/internal/domain"
)

// APIWeatherResponse はAPIからの天気レスポンス
type APIWeatherResponse struct {
	Title            string        `json:"title"`
	PublishingOffice string        `json:"publishingOffice"`
	Forecasts        []APIForecast `json:"forecasts"`
}

// APIForecast はAPIからの予報データ
type APIForecast struct {
	Date        string         `json:"date"`
	DateLabel   string         `json:"dateLabel"`
	Telop       string         `json:"telop"`
	Detail      APIDetail      `json:"detail"`
	Temperature APITemperature `json:"temperature"`
}

// APIDetail は詳細情報
type APIDetail struct {
	Weather string `json:"weather"`
}

// APITemperature は気温情報
type APITemperature struct {
	Min APITempValue `json:"min"`
	Max APITempValue `json:"max"`
}

// APITempValue は気温値
type APITempValue struct {
	Celsius string `json:"celsius"`
}

// WeatherRepositoryImpl は天気リポジトリの実装
type WeatherRepositoryImpl struct {
	baseURL string
}

// NewWeatherRepository はWeatherRepositoryImplのコンストラクタ
func NewWeatherRepository(baseURL string) *WeatherRepositoryImpl {
	return &WeatherRepositoryImpl{
		baseURL: baseURL,
	}
}

// GetWeatherByCode は市町村コードから天気情報を取得する
func (r *WeatherRepositoryImpl) GetWeatherByCode(cityCode string) (*domain.WeatherResponse, error) {
	url := fmt.Sprintf("%s?city=%s", r.baseURL, cityCode)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("天気情報の取得に失敗しました: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("天気情報の取得に失敗しました: ステータスコード %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("レスポンスの読み取りに失敗しました: %w", err)
	}

	var apiResp APIWeatherResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("JSONのパースに失敗しました: %w", err)
	}

	// ドメインモデルに変換
	forecasts := make([]domain.WeatherForecast, 0, len(apiResp.Forecasts))
	for _, f := range apiResp.Forecasts {
		forecast := domain.WeatherForecast{
			Date:      f.Date,
			DateLabel: f.DateLabel,
			Telop:     f.Telop,
			Detail:    f.Detail.Weather,
			Temperature: domain.Temperature{
				Min: f.Temperature.Min.Celsius,
				Max: f.Temperature.Max.Celsius,
			},
		}
		forecasts = append(forecasts, forecast)
	}

	return &domain.WeatherResponse{
		Title:            apiResp.Title,
		PublishingOffice: apiResp.PublishingOffice,
		Forecasts:        forecasts,
	}, nil
}
