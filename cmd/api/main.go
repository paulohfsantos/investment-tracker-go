package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"investment-tracker-br/config"
	"investment-tracker-br/internal/api"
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

	// Criar servidor
	server := api.NewServer(log)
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
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.WriteTimeout)
	defer cancel()

	if err := server.Shutdown(); err != nil {
		log.Error("Server shutdown error: %v", err)
	}

	<-ctx.Done()
	log.Info("👋 Server stopped gracefully")
}
