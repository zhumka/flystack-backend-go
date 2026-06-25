// Команда seed заполняет БД данными для разработки: администратор и базовый
// контент сайта (ru/en). Другие пользователи не создаются.
//
// Запуск:  go run ./cmd/seed
//
// Идемпотентна: использует upsert по уникальным ключам (email, key+locale),
// поэтому повторный запуск не плодит дубликаты.
package main

import (
	"context"
	"log"

	"flystack-backend-go/internal/auth"
	"flystack-backend-go/internal/config"
	"flystack-backend-go/internal/database"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Учётные данные администратора (см. ТЗ §3). Пароль хешируется bcrypt'ом.
const (
	adminEmail    = "admin@flystack.website"
	adminPassword = "MpQ12jhd#"
	adminName     = "Администратор"
)

func main() {
	cfg := config.Load()

	ctx := context.Background()
	pool, err := database.NewPool(ctx, cfg.DB.DSN())
	if err != nil {
		log.Fatalf("database connect: %v", err)
	}
	defer pool.Close()

	// Прогоняем миграции, чтобы сид работал на чистой БД.
	if err := database.Migrate(cfg.DB.URL()); err != nil {
		log.Fatalf("migrations: %v", err)
	}

	seedAdmin(ctx, pool)
	seedContent(ctx, pool)
	seedWorks(ctx, pool)

	log.Println("seed: done")
}

// seedAdmin создаёт/обновляет администратора с подтверждённой почтой.
func seedAdmin(ctx context.Context, pool *pgxpool.Pool) string {
	hash, err := auth.HashPassword(adminPassword)
	if err != nil {
		log.Fatalf("seed: hash admin password: %v", err)
	}

	var id string
	err = pool.QueryRow(ctx,
		`INSERT INTO users (email, password_hash, name, role, email_verified, auth_provider, is_active)
		 VALUES ($1, $2, $3, 'admin', TRUE, 'email', TRUE)
		 ON CONFLICT (email) DO UPDATE SET
		     password_hash  = EXCLUDED.password_hash,
		     name           = EXCLUDED.name,
		     role           = 'admin',
		     email_verified = TRUE,
		     is_active      = TRUE
		 RETURNING id`,
		adminEmail, hash, adminName,
	).Scan(&id)
	if err != nil {
		log.Fatalf("seed: upsert admin: %v", err)
	}
	log.Printf("seed: admin %s (%s)", adminEmail, id)
	return id
}

// contentSeed — пара ключ/значение контента для конкретной локали.
type contentSeed struct {
	Key    string
	Locale string
	Value  string // JSON-объект
}

// seedContent заполняет базовые тексты сайта на ru и en.
func seedContent(ctx context.Context, pool *pgxpool.Pool) {
	items := []contentSeed{
		{
			Key:    "hero",
			Locale: "ru",
			Value:  `{"title":"Создаём цифровые продукты, которые работают","subtitle":"Сайты, магазины, боты и автоматизация под ключ","cta_primary":"Обсудить проект","cta_secondary":"Посмотреть работы"}`,
		},
		{
			Key:    "hero",
			Locale: "en",
			Value:  `{"title":"We build digital products that work","subtitle":"Websites, stores, bots and automation end-to-end","cta_primary":"Discuss a project","cta_secondary":"View our work"}`,
		},
		{
			Key:    "stats",
			Locale: "ru",
			Value:  `{"projects":"120+","rating":"4.9","term":"от 2 недель"}`,
		},
		{
			Key:    "stats",
			Locale: "en",
			Value:  `{"projects":"120+","rating":"4.9","term":"from 2 weeks"}`,
		},
	}

	for _, c := range items {
		_, err := pool.Exec(ctx,
			`INSERT INTO site_content (key, locale, value)
			 VALUES ($1, $2, $3)
			 ON CONFLICT (key, locale) DO UPDATE SET
			     value      = EXCLUDED.value,
			     updated_at = now()`,
			c.Key, c.Locale, c.Value,
		)
		if err != nil {
			log.Fatalf("seed: upsert content %s/%s: %v", c.Key, c.Locale, err)
		}
	}
	log.Printf("seed: %d content rows", len(items))
}

// seedWorks добавляет пример двуязычной работы портфолио (идемпотентно по slug).
// Локализованные поля — jsonb {ru,en}; публичная выдача резолвит их по ?locale=.
func seedWorks(ctx context.Context, pool *pgxpool.Pool) {
	_, err := pool.Exec(ctx,
		`INSERT INTO works
			(slug, title, subtitle, category, year, tagline, challenge, solution, result,
			 metrics, services, published, sort_order)
		 VALUES (
			'demo-shop',
			'{"ru":"Интернет-магазин под ключ","en":"Turnkey online store"}',
			'{"ru":"Каталог, корзина и оплата","en":"Catalog, cart and checkout"}',
			'ecommerce', 2025,
			'{"ru":"Запустили продажи за 3 недели","en":"Launched sales in 3 weeks"}',
			'{"ru":"Старый сайт не держал нагрузку и терял заказы.","en":"The old site could not handle load and lost orders."}',
			'{"ru":"Переписали фронт на Next.js и вынесли каталог в отдельный сервис.","en":"Rebuilt the front-end on Next.js and split out the catalog service."}',
			'{"ru":"Конверсия выросла, заказы перестали теряться.","en":"Conversion grew, orders stopped getting lost."}',
			'[{"label":"Конверсия","value":"+38%"},{"label":"Время загрузки","value":"0.8s"}]',
			ARRAY['Next.js','PostgreSQL','Stripe'],
			TRUE, 1
		 )
		 ON CONFLICT (slug) DO NOTHING`,
	)
	if err != nil {
		log.Fatalf("seed: upsert demo work: %v", err)
	}
	log.Printf("seed: demo work ready")
}
