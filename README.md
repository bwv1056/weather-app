# Weather App

日本の都市の天気予報を表示するGoのWebアプリケーションです。

## 機能

- 都市名を入力して天気予報を検索
- 今日・明日・明後日の3日間の天気予報を表示
- 天気、最高気温、最低気温、詳細情報を表示
- 部分一致による都市名検索に対応

## 技術スタック

- **言語**: Go 1.24.3
- **アーキテクチャ**: クリーンアーキテクチャ
- **外部API**: [天気予報 API（livedoor 天気互換）](https://weather.tsukumijima.net/)

## ディレクトリ構成

```
weather-app/
├── cmd/
│   └── server/
│       └── main.go          # エントリーポイント
├── internal/
│   ├── domain/
│   │   ├── entity.go        # ドメインエンティティ（City, WeatherForecast等）
│   │   └── repository.go    # リポジトリインターフェース
│   ├── usecase/
│   │   └── weather_usecase.go  # ビジネスロジック
│   └── interface/
│       ├── handler/
│       │   └── weather_handler.go  # HTTPハンドラー
│       └── repository/
│           ├── city_repository.go    # 都市情報リポジトリ実装
│           └── weather_repository.go # 天気情報リポジトリ実装
├── web/
│   └── templates/
│       └── index.html       # HTMLテンプレート
└── go.mod
```

## 起動方法

```bash
go run cmd/server/main.go
```

サーバーが起動したら、ブラウザで http://localhost:8080 にアクセスしてください。

## 使い方

1. 検索ボックスに都市名を入力（例：「東京」「福岡」「札幌」）
2. 「検索」ボタンをクリック
3. 3日間の天気予報が表示されます

## API

このアプリケーションは以下のAPIを使用しています：

- **都市コード取得**: `https://weather.tsukumijima.net/primary_area.xml`
- **天気予報取得**: `https://weather.tsukumijima.net/api/forecast?city={cityCode}`

## ライセンス

MIT License
