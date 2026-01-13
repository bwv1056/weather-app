package repository

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"weather-app/internal/domain"
)

// PrimaryArea はXMLのルート要素
type PrimaryArea struct {
	XMLName xml.Name `xml:"rss"`
	Channel Channel  `xml:"channel"`
}

// Channel はチャンネル情報
type Channel struct {
	Source Source `xml:"source"`
}

// Source はソース情報
type Source struct {
	Prefs []Pref `xml:"pref"`
}

// Pref は都道府県情報
type Pref struct {
	Title string `xml:"title,attr"`
	Cities []CityXML `xml:"city"`
}

// CityXML は市情報（XML用）
type CityXML struct {
	Title string `xml:"title,attr"`
	ID    string `xml:"id,attr"`
}

// CityRepositoryImpl は市町村コードリポジトリの実装
type CityRepositoryImpl struct {
	apiURL   string
	cache    map[string]string // 市名 -> 市町村コード
	cacheMu  sync.RWMutex
	loaded   bool
}

// NewCityRepository はCityRepositoryImplのコンストラクタ
func NewCityRepository(apiURL string) *CityRepositoryImpl {
	return &CityRepositoryImpl{
		apiURL: apiURL,
		cache:  make(map[string]string),
	}
}

// loadCities は市町村データをAPIから取得してキャッシュする
func (r *CityRepositoryImpl) loadCities() error {
	r.cacheMu.Lock()
	defer r.cacheMu.Unlock()

	if r.loaded {
		return nil
	}

	resp, err := http.Get(r.apiURL)
	if err != nil {
		return fmt.Errorf("市町村データの取得に失敗しました: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("レスポンスの読み取りに失敗しました: %w", err)
	}

	var primaryArea PrimaryArea
	if err := xml.Unmarshal(body, &primaryArea); err != nil {
		return fmt.Errorf("XMLのパースに失敗しました: %w", err)
	}

	for _, pref := range primaryArea.Channel.Source.Prefs {
		for _, city := range pref.Cities {
			// 市名をキーにしてコードを保存
			r.cache[city.Title] = city.ID
		}
	}

	r.loaded = true
	return nil
}

// FindCityByName は市名から市町村コードを検索する
func (r *CityRepositoryImpl) FindCityByName(name string) (*domain.City, error) {
	if err := r.loadCities(); err != nil {
		return nil, err
	}

	r.cacheMu.RLock()
	defer r.cacheMu.RUnlock()

	// 完全一致を優先
	if code, ok := r.cache[name]; ok {
		return &domain.City{Name: name, Code: code}, nil
	}

	// 部分一致を検索
	for cityName, code := range r.cache {
		if strings.Contains(cityName, name) || strings.Contains(name, cityName) {
			return &domain.City{Name: cityName, Code: code}, nil
		}
	}

	return nil, errors.New("指定された市が見つかりませんでした")
}
