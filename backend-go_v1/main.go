package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"

	"server_v1/db"
	"server_v1/internal/apikey"
	"server_v1/internal/invoice"
	"server_v1/internal/lws"
	appMiddleware "server_v1/internal/middleware"
	"server_v1/internal/org"
	"server_v1/internal/payment"
	"server_v1/internal/postgres"
	"server_v1/internal/wallet"
	"server_v1/internal/webhook"
)

type config struct {
	DatabaseURL    string        `env:"DATABASE_URL,required"`
	Port           string        `env:"PORT"            envDefault:"3000"`
	LWSURL         string        `env:"LWS_URL,required"`
	RateLimitRPM   int           `env:"RATE_LIMIT_RPM"  envDefault:"60"`
	RedisURL       string        `env:"REDIS_URL,required"`
	PollInterval   time.Duration `env:"POLL_INTERVAL"   envDefault:"30s"`
}

// stubKMSClient is a no-op KMS used until a concrete provider is chosen (D6).
// Encrypt and Decrypt are identity functions — not for production use.
type stubKMSClient struct{}

func (s *stubKMSClient) Encrypt(_ context.Context, _ string, plaintext []byte) ([]byte, error) {
	return plaintext, nil
}

func (s *stubKMSClient) Decrypt(_ context.Context, _ string, ciphertext []byte) ([]byte, error) {
	return ciphertext, nil
}

func loadConfig() (config, error) {
	_ = godotenv.Load()
	var cfg config
	if err := env.Parse(&cfg); err != nil {
		return config{}, fmt.Errorf("config: %w", err)
	}
	return cfg, nil
}

func runMigrations(databaseURL string) error {
	m, err := migrate.New("file://migrations", databaseURL)
	if err != nil {
		return fmt.Errorf("migrate init: %w", err)
	}
	defer m.Close()
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("migrate up: %w", err)
	}
	return nil
}

func runRiverMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	m, err := rivermigrate.New(riverpgxv5.New(pool), nil)
	if err != nil {
		return fmt.Errorf("river migrate init: %w", err)
	}
	_, err = m.Migrate(ctx, rivermigrate.DirectionUp, nil)
	if err != nil {
		return fmt.Errorf("river migrate up: %w", err)
	}
	return nil
}

// newRiverClient creates a River client with the webhook DeliveryWorker
// registered. The pool is used both as the River driver backing store and
// (via webhook.TxBeginner) to begin transactional enqueue transactions.
func newRiverClient(pool *pgxpool.Pool, queries db.Querier) (*river.Client[pgx.Tx], error) {
	workers := river.NewWorkers()
	river.AddWorker(workers, webhook.NewDeliveryWorker(queries, nil))

	return river.NewClient(riverpgxv5.New(pool), &river.Config{
		Queues: map[string]river.QueueConfig{
			river.QueueDefault: {MaxWorkers: 10},
		},
		Workers: workers,
	})
}

func newPoller(queries db.Querier, lwsClient *lws.Client, webhookSvc *webhook.Service, cfg config) *lws.Poller {
	paySvc := payment.NewService(queries)
	return lws.NewPoller(
		lwsClient,
		paySvc,
		queries,
		webhookSvc,
		lws.PollerConfig{Interval: cfg.PollInterval},
	)
}

func newRedisClient(redisURL string) (*redis.Client, error) {
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("redis: parse URL: %w", err)
	}
	return redis.NewClient(opts), nil
}

func newRouter(queries db.Querier, lwsClient *lws.Client, webhookSvc *webhook.Service, rdb *redis.Client, cfg config) http.Handler {
	orgSvc := org.NewService(queries)
	orgHandler := org.NewHandler(orgSvc)

	walletSvc := wallet.NewService(queries, &stubKMSClient{}, lwsClient)
	walletHandler := wallet.NewHandler(walletSvc)

	apiKeySvc := apikey.NewService(queries)
	apiKeyHandler := apikey.NewHandler(apiKeySvc)

	invoiceSvc := invoice.NewService(queries)
	invoiceHandler := invoice.NewHandler(invoiceSvc)

	_ = webhookSvc

	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.ClientIPFromRemoteAddr)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	r.Route("/api", func(r chi.Router) {
		r.Route("/v1", func(r chi.Router) {
			r.Use(appMiddleware.RequireAPIKey(apiKeySvc))
			r.Use(appMiddleware.RateLimit(cfg.RateLimitRPM, rdb))
			invoiceHandler.Routes(r)
		})
	})

	r.Route("/internal", func(r chi.Router) {
		r.Route("/v1", func(r chi.Router) {
			orgHandler.Routes(r)
			walletHandler.Routes(r)
			apiKeyHandler.Routes(r)
		})
	})

	return r
}

func main() {
	cfg, err := loadConfig()
	if err != nil {
		slog.Error("failed to load config", "err", err)
		os.Exit(1)
	}

	if err := runMigrations(cfg.DatabaseURL); err != nil {
		slog.Error("migrations failed", "err", err)
		os.Exit(1)
	}

	ctx := context.Background()
	pool, err := postgres.NewPool(ctx, postgres.Config{DatabaseURL: cfg.DatabaseURL})
	if err != nil {
		slog.Error("failed to connect to database", "err", err)
		os.Exit(1)
	}

	if err := runRiverMigrations(ctx, pool); err != nil {
		slog.Error("river migrations failed", "err", err)
		os.Exit(1)
	}
	if err != nil {
		slog.Error("failed to connect to database", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	queries := db.New(pool)

	riverClient, err := newRiverClient(pool, queries)
	if err != nil {
		slog.Error("failed to create River client", "err", err)
		os.Exit(1)
	}

	go func() {
		if err := riverClient.Start(ctx); err != nil {
			slog.Error("River worker exited", "err", err)
		}
	}()
	defer riverClient.Stop(ctx) //nolint:errcheck

	rdb, err := newRedisClient(cfg.RedisURL)
	if err != nil {
		slog.Error("failed to connect to Redis", "err", err)
		os.Exit(1)
	}

	lwsClient := lws.NewClient(cfg.LWSURL)
	webhookSvc := webhook.NewService(pool, queries, riverClient)
	poller := newPoller(queries, lwsClient, webhookSvc, cfg)
	go poller.Run(ctx)

	addr := ":" + cfg.Port
	slog.Info("server starting", "addr", addr)
	if err := http.ListenAndServe(addr, newRouter(queries, lwsClient, webhookSvc, rdb, cfg)); err != nil {
		slog.Error("server exited", "err", err)
		os.Exit(1)
	}
}
