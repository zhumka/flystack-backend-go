package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"flystack-backend-go/internal/service"
	"flystack-backend-go/internal/telegram"
)

// TelegramController принимает вебхук Telegram Bot API.
// Эндпоинт публичный, но защищён секретом: Telegram присылает его в заголовке
// X-Telegram-Bot-Api-Secret-Token (задаётся при setWebhook).
type TelegramController struct {
	bot    *service.TelegramBot
	secret string
}

func NewTelegramController(bot *service.TelegramBot, secret string) *TelegramController {
	return &TelegramController{bot: bot, secret: secret}
}

// Webhook — POST /api/telegram/webhook.
func (ctrl *TelegramController) Webhook(c *gin.Context) {
	// Проверяем секрет: запросы без него (или с чужим) игнорируем.
	if ctrl.secret == "" || c.GetHeader("X-Telegram-Bot-Api-Secret-Token") != ctrl.secret {
		c.Status(http.StatusUnauthorized)
		return
	}

	var upd telegram.Update
	if err := c.ShouldBindJSON(&upd); err != nil {
		// Невалидный JSON — отвечаем 200, чтобы Telegram не ретраил мусор.
		c.Status(http.StatusOK)
		return
	}

	// Обработка синхронная, но быстрая (один-два вызова Bot API). Telegram
	// ждёт 200 — отдаём его после обработки.
	ctrl.bot.HandleUpdate(c.Request.Context(), upd)
	c.Status(http.StatusOK)
}