package model

import (
	"encoding/json"
	"time"
)

// Work — работа портфолио (см. §8 ТЗ, таблица works).
// Metrics хранится как сырой JSON (массив показателей результата),
// чтобы не навязывать форму на уровне БД — структура задаётся фронтендом.
type Work struct {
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
