package server

import (
	"context"
	"log"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"flystack-backend-go/internal/auth"
	"flystack-backend-go/internal/config"
	"flystack-backend-go/internal/controller"
	"flystack-backend-go/internal/mailer"
	"flystack-backend-go/internal/middleware"
	"flystack-backend-go/internal/repository"
	"flystack-backend-go/internal/service"
	"flystack-backend-go/internal/telegram"
)

// NewRouter собирает корневой Gin-движок и регистрирует маршруты.
// Все API живут под префиксом /api (см. §9 ТЗ). Здесь же связываются
// слои: repository → service → controller.
func NewRouter(cfg *config.Config, db *pgxpool.Pool) *gin.Engine {
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), middleware.CORS(cfg.App.CORSOrigins))

	// --- Общие зависимости ---
	jwtManager := auth.NewJWTManager(cfg.JWT.Secret, cfg.JWT.AccessTTL)
	// Письма: Resend (HTTP API), если задан ключ, иначе SMTP.
	var mail mailer.Mailer
	if cfg.Resend.Enabled() {
		mail = mailer.NewResendMailer(cfg.Resend)
		log.Println("mailer: using Resend HTTP API")
	} else {
		mail = mailer.NewSMTPMailer(cfg.SMTP)
		log.Println("mailer: using SMTP")
	}
	tgClient := telegram.NewClient(cfg.Telegram.BotToken)

	// --- Репозитории ---
	worksRepo := repository.NewWorksRepository(db)
	usersRepo := repository.NewUsersRepository(db)
	emailVerRepo := repository.NewEmailVerificationRepository(db)
	refreshRepo := repository.NewRefreshTokenRepository(db)
	leadsRepo := repository.NewLeadsRepository(db)
	recipientsRepo := repository.NewNotificationRecipientRepository(db)
	reviewsRepo := repository.NewReviewsRepository(db)
	contentRepo := repository.NewSiteContentRepository(db)

	// --- Сервисы ---
	worksSvc := service.NewWorksService(worksRepo)
	authSvc := service.NewAuthService(usersRepo, emailVerRepo, refreshRepo, jwtManager, mail, cfg)
	notifySvc := service.NewNotificationService(recipientsRepo, tgClient, mail)
	leadsSvc := service.NewLeadsService(leadsRepo, notifySvc)
	reviewsSvc := service.NewReviewsService(reviewsRepo, worksRepo, usersRepo, notifySvc)
	usersSvc := service.NewUsersService(usersRepo)
	contentSvc := service.NewContentService(contentRepo)
	telegramBot := service.NewTelegramBot(tgClient, reviewsSvc, recipientsRepo, usersRepo)

	// --- Контроллеры ---
	health := controller.NewHealthController(db)
	works := controller.NewWorksController(worksSvc)
	authCtrl := controller.NewAuthController(authSvc, cfg.App.FrontendURL)
	leadsCtrl := controller.NewLeadsController(leadsSvc)
	recipientsCtrl := controller.NewNotificationRecipientController(recipientsRepo)
	reviewsCtrl := controller.NewReviewsController(reviewsSvc)
	usersCtrl := controller.NewUsersController(usersSvc)
	contentCtrl := controller.NewContentController(contentSvc)
	telegramCtrl := controller.NewTelegramController(telegramBot, cfg.Telegram.WebhookSecret)

	api := r.Group("/api")
	{
		api.GET("/health", health.Health)

		api.GET("/works", works.List)
		api.GET("/works/:slug", works.GetBySlug)

		api.POST("/leads", leadsCtrl.Create)

		// Вебхук Telegram-бота (защищён секретом в заголовке, см. контроллер).
		api.POST("/telegram/webhook", telegramCtrl.Webhook)

		api.GET("/reviews", reviewsCtrl.PublicFeed)
		api.POST("/reviews", middleware.AuthRequired(jwtManager), reviewsCtrl.Create)
		api.GET("/me/reviews", middleware.AuthRequired(jwtManager), reviewsCtrl.Mine)

		api.GET("/content", contentCtrl.Get)

		authGroup := api.Group("/auth")
		{
			authGroup.POST("/register", authCtrl.Register)
			authGroup.POST("/login", authCtrl.Login)
			authGroup.POST("/verify-email", authCtrl.VerifyEmail)
			authGroup.POST("/resend-verification", middleware.AuthRequired(jwtManager), authCtrl.ResendVerification)
			authGroup.POST("/refresh", authCtrl.Refresh)
			authGroup.POST("/logout", authCtrl.Logout)
			authGroup.GET("/google", authCtrl.GoogleLogin)
			authGroup.GET("/google/callback", authCtrl.GoogleCallback)
			authGroup.POST("/telegram", authCtrl.TelegramAuth)

			// Защищённые маршруты.
			authGroup.GET("/me", middleware.AuthRequired(jwtManager), authCtrl.Me)
		}

		// Админская зона: требует авторизации и роли admin.
		admin := api.Group("/admin", middleware.AuthRequired(jwtManager), middleware.AdminRequired())
		{
			admin.GET("/notification-recipients", recipientsCtrl.List)
			admin.POST("/notification-recipients", recipientsCtrl.Create)
			admin.PATCH("/notification-recipients/:id", recipientsCtrl.Update)
			admin.DELETE("/notification-recipients/:id", recipientsCtrl.Delete)

			// Модерация отзывов (§6.10).
			admin.GET("/reviews", reviewsCtrl.AdminList)
			admin.PATCH("/reviews/:id/moderate", reviewsCtrl.Moderate)

			// Заявки (§6.11).
			admin.GET("/leads", leadsCtrl.AdminList)
			admin.PATCH("/leads/:id", leadsCtrl.UpdateStatus)

			// Пользователи (§6.11).
			admin.GET("/users", usersCtrl.List)
			admin.PATCH("/users/:id", usersCtrl.Update)

			// Контент сайта (§6.11, ru/en).
			admin.PUT("/content/:key", contentCtrl.Put)

			// Работы портфолио CRUD (§6.11).
			admin.GET("/works", works.AdminList)
			admin.POST("/works", works.Create)
			admin.PATCH("/works/:id", works.Update)
			admin.DELETE("/works/:id", works.Delete)
		}
	}

	registerTelegramWebhook(cfg, tgClient)

	return r
}

// registerTelegramWebhook регистрирует вебхук бота при старте, если задан
// публичный URL. Best-effort: ошибка только логируется и не мешает запуску.
func registerTelegramWebhook(cfg *config.Config, tg *telegram.Client) {
	if cfg.Telegram.WebhookURL == "" || cfg.Telegram.BotToken == "" {
		return
	}
	url := strings.TrimRight(cfg.Telegram.WebhookURL, "/") + "/api/telegram/webhook"
	if err := tg.SetWebhook(context.Background(), url, cfg.Telegram.WebhookSecret); err != nil {
		log.Printf("telegram: set webhook failed: %v", err)
		return
	}
	log.Printf("telegram: webhook registered at %s", url)
}
