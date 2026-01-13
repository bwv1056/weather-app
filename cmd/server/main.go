package main

import (
	"fmt"
	"log"
	"net/http"

	"weather-app/internal/interface/handler"
	"weather-app/internal/interface/repository"
	"weather-app/internal/usecase"
)

const (
	// API URLs
	primaryAreaURL = "https://weather.tsukumijima.net/primary_area.xml"
	weatherAPIURL  = "https://weather.tsukumijima.net/api/forecast"

	// Server config
	port = ":8080"
)

func main() {
	// リポジトリの初期化
	cityRepo := repository.NewCityRepository(primaryAreaURL)
	weatherRepo := repository.NewWeatherRepository(weatherAPIURL)

	// ユースケースの初期化
	weatherUsecase := usecase.NewWeatherUsecase(cityRepo, weatherRepo)

	// ハンドラーの初期化
	weatherHandler, err := handler.NewWeatherHandler(weatherUsecase, "web/templates/*.html")
	if err != nil {
		log.Fatalf("テンプレートの読み込みに失敗しました: %v", err)
	}

	// ルーティング
	http.HandleFunc("/", weatherHandler.IndexHandler)

	// サーバー起動
	fmt.Printf("サーバーを起動しました: http://localhost%s\n", port)
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("サーバーの起動に失敗しました: %v", err)
	}
}
