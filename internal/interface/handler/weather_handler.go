package handler

import (
	"html/template"
	"net/http"
	"strings"
	"weather-app/internal/usecase"
)

// WeatherHandler はHTTPハンドラー
type WeatherHandler struct {
	usecase   *usecase.WeatherUsecase
	templates *template.Template
}

// NewWeatherHandler はWeatherHandlerのコンストラクタ
func NewWeatherHandler(u *usecase.WeatherUsecase, tmplPath string) (*WeatherHandler, error) {
	// カスタム関数を定義
	funcMap := template.FuncMap{
		"contains": strings.Contains,
	}

	tmpl, err := template.New("").Funcs(funcMap).ParseGlob(tmplPath)
	if err != nil {
		return nil, err
	}
	return &WeatherHandler{
		usecase:   u,
		templates: tmpl,
	}, nil
}

// PageData はテンプレートに渡すデータ
type PageData struct {
	CityName string
	Weather  interface{}
	Error    string
}

// IndexHandler はトップページを表示
func (h *WeatherHandler) IndexHandler(w http.ResponseWriter, r *http.Request) {
	data := PageData{}

	if r.Method == http.MethodPost {
		cityName := r.FormValue("city")
		data.CityName = cityName

		weather, err := h.usecase.GetWeatherByCityName(cityName)
		if err != nil {
			data.Error = err.Error()
		} else {
			data.Weather = weather
		}
	}

	if err := h.templates.ExecuteTemplate(w, "index.html", data); err != nil {
		http.Error(w, "テンプレートエラー", http.StatusInternalServerError)
	}
}
