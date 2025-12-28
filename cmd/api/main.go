package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"investment-tracker-br/config"
	"investment-tracker-br/internal/api"
	"investment-tracker-br/internal/integration/brapi"
	"investment-tracker-br/internal/repository/postgres"
	"investment-tracker-br/internal/service"
	"investment-tracker-br/pkg/cache"
	"investment-tracker-br/pkg/logger"
)

func main() {
	// Carregar configurações
	cfg, err := config.Load()
	if err != nil {
		panic("Failed to load config: " + err.Error())
	}

	// Inicializar logger
	log := logger.New(cfg.Server.Env)
	log.Info("🔧 Starting Investment Tracker BR")
	log.Info("📝 Environment: %s", cfg.Server.Env)

	// Conectar PostgreSQL
	dbConfig := postgres.Config{
		Host:            cfg.Database.Host,
		Port:            cfg.Database.Port,
		User:            cfg.Database.User,
		Password:        cfg.Database.Password,
		DBName:          cfg.Database.DBName,
		SSLMode:         cfg.Database.SSLMode,
		MaxConns:        cfg.Database.MaxConns,
		MinConns:        cfg.Database.MinConns,
		MaxConnLifetime: cfg.Database.MaxConnLifetime,
		MaxConnIdleTime: cfg.Database.MaxConnIdleTime,
	}

	db, err := postgres.New(dbConfig, log)
	if err != nil {
		log.Fatal("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Conectar Redis
	redisConfig := cache.Config{
		Host:     cfg.Redis.Host,
		Port:     cfg.Redis.Port,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	}

	redis, err := cache.New(redisConfig, log)
	if err != nil {
		log.Fatal("Failed to connect to Redis: %v", err)
	}
	defer redis.Close()

	// Criar repositories
	assetRepo := postgres.NewAssetRepository(db)
	quoteRepo := postgres.NewQuoteRepository(db)

	// Criar client brapi
	brapiClient := brapi.New(cfg.API.BrapiKey, log)

	// Criar services
	quoteService := service.NewQuoteService(brapiClient, assetRepo, quoteRepo, redis, log)

	// Criar servidor e injetar dependencies
	server := api.NewServer(log)
	server.SetRepositories(&api.Repositories{
		Asset: assetRepo,
		Quote: quoteRepo,
	})
	server.SetServices(&api.Services{
		Quote: quoteService,
	})
	server.SetupRoutes()

	// Canal para graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// Goroutine para iniciar o servidor
	go func() {
		if err := server.Start(cfg.Server.Port); err != nil {
			log.Fatal("Failed to start server: %v", err)
		}
	}()

	log.Info("✅ Server is running on port %s", cfg.Server.Port)
	log.Info("📍 Health check: http://localhost:%s/health", cfg.Server.Port)
	log.Info("📍 API v1: http://localhost:%s/api/v1", cfg.Server.Port)
	log.Info("Press CTRL+C to stop")

	// Aguardar sinal de shutdown
	<-quit
	log.Info("Received shutdown signal")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(); err != nil {
		log.Error("Server shutdown error: %v", err)
	}

	<-ctx.Done()
	log.Info("👋 Server stopped gracefully")
}
