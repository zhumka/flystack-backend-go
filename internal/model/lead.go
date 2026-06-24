package model

import "time"

// Статусы заявки (§8 ТЗ).
const (
	LeadStatusNew        = "new"
	LeadStatusInProgress = "in_progress"
	LeadStatusDone       = "done"
)

// Lead — заявка «Обсудить проект» (таблица leads). Контакт обязателен (§6.4).
type Lead struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Contact   string    `json:"contact"`
	Service   string    `json:"service"`
	Budget    string    `json:"budget"`
	Message   string    `json:"message"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}
