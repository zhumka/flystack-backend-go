package model

import (
	"encoding/json"
	"time"
)

// Поддерживаемые локали (§11 ТЗ).
const (
	LocaleRU = "ru"
	LocaleEN = "en"
)

// SiteContent — редактируемый контент сайта по ключу и локали (таблица site_content).
type SiteContent struct {
	ID        string          `json:"id"`
	Key       string          `json:"key"`
	Locale    string          `json:"locale"`
	Value     json.RawMessage `json:"value"`
	UpdatedAt time.Time       `json:"updated_at"`
	UpdatedBy *string         `json:"updated_by"`
}
