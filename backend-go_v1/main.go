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
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	"server_v1/db"
	"server_v1/internal/apikey"
	"server_v1/internal/lws"
	appMiddleware "server_v1/internal/middleware"
	"server_v1/internal/org"
	"server_v1/internal/postgres"
	"server_v1/internal/wallet"
)

type config struct {
	DatabaseURL string `env:"DATABASE_URL,required"`
	Port        string `env:"PORT"            envDefault:"3000"`
	LWSURL      string `env:"LWS_URL,required"`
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

func newRouter(pool *pgxpool.Pool, cfg config) http.Handler {
	queries := db.New(pool)

	orgSvc := org.NewService(queries)
	orgHandler := org.NewHandler(orgSvc)

	lwsClient := lws.NewClient(cfg.LWSURL)
	walletSvc := wallet.NewService(queries, &stubKMSClient{}, lwsClient)
	walletHandler := wallet.NewHandler(walletSvc)

	apiKeySvc := apikey.NewService(queries)
	apiKeyHandler := apikey.NewHandler(apiKeySvc)

	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.ClientIPFromRemoteAddr)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	r.Route("/api", func(r chi.Router) {
		r.Route("/v1", func(r chi.Router) {
			r.Use(appMiddleware.RequireAPIKey(apiKeySvc))
			r.Get("/hello", func(w http.ResponseWriter, r *http.Request) {
				w.Write([]byte("Hello"))
			})
		})
	})

	r.Route("/internal", func(r chi.Router) {
		r.Route("/v1", func(r chi.Router) {
			r.Post("/organisation", orgHandler.CreateOrganisation)
			r.Post("/wallet", walletHandler.CreateWallet)
			r.Get("/wallet/{id}", walletHandler.GetWallet)
			r.Get("/wallets/{orgID}", walletHandler.ListWalletsByOrg)
			r.Post("/apikey", apiKeyHandler.CreateAPIKey)
			r.Delete("/apikey/{id}", apiKeyHandler.RevokeAPIKey)
			r.Get("/apikeys/{orgID}", apiKeyHandler.ListAPIKeys)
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
	defer pool.Close()

	addr := ":" + cfg.Port
	slog.Info("server starting", "addr", addr)
	if err := http.ListenAndServe(addr, newRouter(pool, cfg)); err != nil {
		slog.Error("server exited", "err", err)
		os.Exit(1)
	}
}
