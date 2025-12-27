package handlers

import (
	"strings"

	"investment-tracker-br/internal/domain"
	"investment-tracker-br/internal/repository"

	"github.com/gofiber/fiber/v2"
)

type AssetHandler struct {
	repo repository.AssetRepository
}

func NewAssetHandler(repo repository.AssetRepository) *AssetHandler {
	return &AssetHandler{repo: repo}
}

// GetAll retorna todos os assets cadastrados
// GET /api/v1/assets
func (h *AssetHandler) GetAll(c *fiber.Ctx) error {
	ctx := c.Context()

	assets, err := h.repo.FindAll(ctx)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch assets",
		})
	}

	return c.JSON(fiber.Map{
		"message": "Assets are auto-populated when fetching quotes",
		"data":    assets,
		"count":   len(assets),
	})
}

// GetByTicker retorna um asset específico
// GET /api/v1/assets/:ticker
func (h *AssetHandler) GetByTicker(c *fiber.Ctx) error {
	ctx := c.Context()
	ticker := strings.ToUpper(c.Params("ticker"))

	asset, err := h.repo.FindByTicker(ctx, ticker)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Asset not found",
			"message": "Try fetching a quote first to auto-populate this asset",
			"hint":    "GET /api/v1/quotes/" + ticker,
		})
	}

	return c.JSON(asset)
}

// GetByType retorna assets por tipo
// GET /api/v1/assets/type/:type
func (h *AssetHandler) GetByType(c *fiber.Ctx) error {
	ctx := c.Context()
	assetType := domain.AssetType(strings.ToUpper(c.Params("type")))

	// Validar tipo
	validTypes := map[domain.AssetType]bool{
		domain.AssetTypeStock: true,
		domain.AssetTypeFII:   true,
		domain.AssetTypeBDR:   true,
		domain.AssetTypeETF:   true,
	}

	if !validTypes[assetType] {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid asset type. Valid types: STOCK, FII, BDR, ETF",
		})
	}

	assets, err := h.repo.FindByType(ctx, assetType)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch assets",
		})
	}

	return c.JSON(fiber.Map{
		"type":  assetType,
		"data":  assets,
		"count": len(assets),
	})
}
