package telegram

// Типы входящих апдейтов Telegram Bot API (только нужные нам поля).
// Полная схема: https://core.telegram.org/bots/api#update

// Update — единица апдейта от вебхука. Заполнено ровно одно из полей.
type Update struct {
	UpdateID      int64          `json:"update_id"`
	Message       *Message       `json:"message"`
	CallbackQuery *CallbackQuery `json:"callback_query"`
}

// User — отправитель сообщения/нажатия (нас интересует id для авторизации).
type User struct {
	ID        int64  `json:"id"`
	IsBot     bool   `json:"is_bot"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Username  string `json:"username"`
}

// Chat — чат, откуда пришёл апдейт. В личке id чата совпадает с id пользователя.
type Chat struct {
	ID   int64  `json:"id"`
	Type string `json:"type"`
}

// Message — входящее сообщение (для команд вида /start).
type Message struct {
	MessageID int64  `json:"message_id"`
	From      *User  `json:"from"`
	Chat      Chat   `json:"chat"`
	Text      string `json:"text"`
}

// CallbackQuery — нажатие inline-кнопки (модерация из чата).
type CallbackQuery struct {
	ID      string   `json:"id"`
	From    *User    `json:"from"`
	Message *Message `json:"message"`
	Data    string   `json:"data"`
}
