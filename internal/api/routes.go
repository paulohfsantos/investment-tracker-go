package api

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"

	"investment-tracker-br/internal/api/handlers"
	"investment-tracker-br/internal/repository"
	"investment-tracker-br/internal/service"
	"investment-tracker-br/pkg/logger"
)

type Server struct {
	app      *fiber.App
	logger   *logger.Logger
	repos    *Repositories
	services *Services
}

type Repositories struct {
	Asset repository.AssetRepository
	Quote repository.QuoteRepository
	// Adicionar outros repositories conforme criar
}

type Services struct {
	Quote *service.QuoteService
}

func NewServer(log *logger.Logger) *Server {
	app := fiber.New(fiber.Config{
		AppName:      "Investment Tracker BR",
		ServerHeader: "Fiber",
		ErrorHandler: customErrorHandler,
	})

	// Middlewares globais
	app.Use(recover.New())
	app.Use(requestid.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization",
	}))

	// Logger middleware customizado
	app.Use(func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		duration := time.Since(start)
		
		log.Info(
			"%s %s - %d - %s",
			c.Method(),
			c.Path(),
			c.Response().StatusCode(),
			duration,
		)
		
		return err
	})

	return &Server{
		app:      app,
		logger:   log,
		repos:    &Repositories{},
		services: &Services{},
	}
}

// SetRepositories configura os repositories
func (s *Server) SetRepositories(repos *Repositories) {
	s.repos = repos
}

// SetServices configura os services
func (s *Server) SetServices(services *Services) {
	s.services = services
}

func (s *Server) SetupRoutes() {
	// Health checks
	healthHandler := handlers.NewHealthHandler()
	s.app.Get("/health", healthHandler.Check)
	s.app.Get("/health/ready", healthHandler.Readiness)
	s.app.Get("/health/live", healthHandler.Liveness)

	// API v1
	v1 := s.app.Group("/api/v1")
	
	// Root endpoint
	v1.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Investment Tracker BR API v1",
			"endpoints": fiber.Map{
				"health":     "/health",
				"readiness":  "/health/ready",
				"liveness":   "/health/live",
				"assets":     "/api/v1/assets",
			},
		})
	})

	// Assets routes (só se repository estiver configurado)
	if s.repos.Asset != nil {
		assetHandler := handlers.NewAssetHandler(s.repos.Asset)
		assets := v1.Group("/assets")
		assets.Get("/", assetHandler.GetAll)              // Listar todos
		assets.Get("/:ticker", assetHandler.GetByTicker)  // Buscar por ticker
		assets.Get("/type/:type", assetHandler.GetByType) // Buscar por tipo
		// Nota: Assets são criados automaticamente ao buscar cotações
	}

	// Quotes routes (principais endpoints!)
	// Quotes routes (principais endpoints!)
	if s.services.Quote != nil {
		quoteHandler := handlers.NewQuoteHandler(s.services.Quote)
		quotes := v1.Group("/quotes")
		quotes.Get("/:ticker", quoteHandler.GetQuote)            // Buscar cotação
		quotes.Get("/", quoteHandler.GetMultipleQuotes)          // Buscar múltiplas
		quotes.Get("/:ticker/history", quoteHandler.GetHistory)  // Histórico
	}

	// 404 handler
	s.app.Use(func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Route not found",
			"path":  c.Path(),
		})
	})
}

func (s *Server) Start(port string) error {
	s.logger.Info("🚀 Server starting on port %s", port)
	return s.app.Listen(":" + port)
}

func (s *Server) Shutdown() error {
	s.logger.Info("🛑 Server shutting down...")
	return s.app.Shutdown()
}

// customErrorHandler é um error handler global
func customErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}

	return c.Status(code).JSON(fiber.Map{
		"error":   err.Error(),
		"code":    code,
		"request": c.Path(),
	})
}