package handlers

import (
	"time"

	"github.com/gofiber/fiber/v2"
)

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

type HealthResponse struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Version   string    `json:"version"`
}

// Check retorna o status de saúde da aplicação
func (h *HealthHandler) Check(c *fiber.Ctx) error {
	return c.JSON(HealthResponse{
		Status:    "ok",
		Timestamp: time.Now(),
		Version:   "1.0.0",
	})
}

// Readiness verifica se a aplicação está pronta para receber requests
func (h *HealthHandler) Readiness(c *fiber.Ctx) error {
	// Aqui você pode verificar conexões com DB, Redis, etc
	// Por enquanto, sempre retorna ok
	return c.JSON(fiber.Map{
		"status": "ready",
		"checks": fiber.Map{
			"database": "ok",
			"redis":    "ok",
		},
	})
}

// Liveness verifica se a aplicação está viva
func (h *HealthHandler) Liveness(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status": "alive",
	})
}
