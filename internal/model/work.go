package model

import (
	"encoding/json"
	"time"
)

// LocalizedText — текст, хранимый сразу на нескольких локалях (jsonb {"ru":..,"en":..}).
// В БД лежит как JSONB; pgx сериализует/десериализует map через JSON-кодек.
type LocalizedText map[string]string

// Get возвращает значение для локали с откатом на ru, затем на любое непустое.
func (t LocalizedText) Get(locale string) string {
	if v, ok := t[locale]; ok && v != "" {
		return v
	}
	if v := t[LocaleRU]; v != "" {
		return v
	}
	for _, v := range t {
		if v != "" {
			return v
		}
	}
	return ""
}

// NormalizeLocale приводит произвольный ввод к поддерживаемой локали (дефолт ru).
func NormalizeLocale(locale string) string {
	if locale == LocaleEN {
		return LocaleEN
	}
	return LocaleRU
}

// Work — работа портфолио (см. §8 ТЗ, таблица works).
// Текстовые поля (Title, Subtitle, Tagline, Challenge, Solution, Result)
// локализованы: хранятся как jsonb {ru,en}. Metrics — сырой JSON (массив
// показателей результата), структура задаётся фронтендом.
type Work struct {
	ID        string          `json:"id"`
	Slug      string          `json:"slug"`
	Title     LocalizedText   `json:"title"`
	Subtitle  LocalizedText   `json:"subtitle"`
	Category  string          `json:"category"`
	Year      *int            `json:"year"`
	CoverURL  *string         `json:"cover_url"`
	Tagline   LocalizedText   `json:"tagline"`
	Challenge LocalizedText   `json:"challenge"`
	Solution  LocalizedText   `json:"solution"`
	Result    LocalizedText   `json:"result"`
	Metrics   json.RawMessage `json:"metrics"`
	Services  []string        `json:"services"`
	Gallery   []string        `json:"gallery"`
	Published bool            `json:"published"`
	SortOrder int             `json:"sort_order"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// PublicWork — работа с текстами, уже свёрнутыми в одну локаль (публичная выдача).
// Форма JSON совпадает со старым Work: фронту-потребителю достаточно ?locale=.
type PublicWork struct {
	ID        string          `json:"id"`
	Slug      string          `json:"slug"`
	Title     string          `json:"title"`
	Subtitle  string          `json:"subtitle"`
	Category  string          `json:"category"`
	Year      *int            `json:"year"`
	CoverURL  *string         `json:"cover_url"`
	Tagline   string          `json:"tagline"`
	Challenge string          `json:"challenge"`
	Solution  string          `json:"solution"`
	Result    string          `json:"result"`
	Metrics   json.RawMessage `json:"metrics"`
	Services  []string        `json:"services"`
	Gallery   []string        `json:"gallery"`
	Published bool            `json:"published"`
	SortOrder int             `json:"sort_order"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// Localize сворачивает локализованные поля работы в указанную локаль.
func (w Work) Localize(locale string) PublicWork {
	return PublicWork{
		ID:        w.ID,
		Slug:      w.Slug,
		Title:     w.Title.Get(locale),
		Subtitle:  w.Subtitle.Get(locale),
		Category:  w.Category,
		Year:      w.Year,
		CoverURL:  w.CoverURL,
		Tagline:   w.Tagline.Get(locale),
		Challenge: w.Challenge.Get(locale),
		Solution:  w.Solution.Get(locale),
		Result:    w.Result.Get(locale),
		Metrics:   w.Metrics,
		Services:  w.Services,
		Gallery:   w.Gallery,
		Published: w.Published,
		SortOrder: w.SortOrder,
		CreatedAt: w.CreatedAt,
		UpdatedAt: w.UpdatedAt,
	}
}
