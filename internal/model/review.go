package model

import "time"

// Статусы отзыва (§7 ТЗ).
const (
	ReviewStatusPending  = "pending"
	ReviewStatusApproved = "approved"
	ReviewStatusRejected = "rejected"
)

// Review — отзыв о работе (таблица reviews, §8).
type Review struct {
	ID          string     `json:"id"`
	UserID      string     `json:"user_id"`
	WorkID      string     `json:"work_id"`
	AuthorName  string     `json:"author_name"`
	RoleText    string     `json:"role_text"`
	Rating      int        `json:"rating"`
	Text        string     `json:"text"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	ModeratedAt *time.Time `json:"moderated_at"`
	ModeratedBy *string    `json:"moderated_by"`
}

// WorkRef — краткая ссылка на работу в выдаче отзывов.
type WorkRef struct {
	ID       string `json:"id"`
	Slug     string `json:"slug"`
	Title    string `json:"title"`
	Category string `json:"category"`
}

// ReviewListItem — элемент ленты/кабинета: отзыв вместе с работой,
// без внутренних полей (user_id и т.п. не раскрываем публично).
type ReviewListItem struct {
	ID         string    `json:"id"`
	AuthorName string    `json:"author_name"`
	RoleText   string    `json:"role_text"`
	Rating     int       `json:"rating"`
	Text       string    `json:"text"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	Work       WorkRef   `json:"work"`
}
