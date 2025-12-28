package handlers

import (
	"strings"

	"investment-tracker-br/internal/service"

	"github.com/gofiber/fiber/v2"
)

type QuoteHandler struct {
	quoteService *service.QuoteService
}

func NewQuoteHandler(quoteService *service.QuoteService) *QuoteHandler {
	return &QuoteHandler{
		quoteService: quoteService,
	}
}

// GetQuote busca cotação de um ticker
// GET /api/v1/quotes/:ticker
func (h *QuoteHandler) GetQuote(c *fiber.Ctx) error {
	ctx := c.Context()
	ticker := strings.ToUpper(c.Params("ticker"))

	if ticker == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Ticker is required",
		})
	}

	quote, err := h.quoteService.GetQuote(ctx, ticker)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "Quote not found",
			"message": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"ticker": ticker,
		"quote":  quote,
		"cache":  "Cached for 15 minutes",
	})
}

// GetMultipleQuotes busca cotações de múltiplos tickers
// GET /api/v1/quotes?tickers=PETR4,VALE3,MXRF11
func (h *QuoteHandler) GetMultipleQuotes(c *fiber.Ctx) error {
	ctx := c.Context()
	tickersParam := c.Query("tickers")

	if tickersParam == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Query parameter 'tickers' is required",
			"example": "/api/v1/quotes?tickers=PETR4,VALE3,MXRF11",
		})
	}

	tickers := strings.Split(tickersParam, ",")

	// Limitar a 20 tickers por request
	if len(tickers) > 20 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Maximum 20 tickers per request",
		})
	}

	quotes, err := h.quoteService.GetMultipleQuotes(ctx, tickers)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to fetch quotes",
			"message": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"count":  len(quotes),
		"quotes": quotes,
		"cache":  "Cached for 15 minutes",
	})
}

// GetHistory retorna histórico de cotações
// GET /api/v1/quotes/:ticker/history?limit=30
func (h *QuoteHandler) GetHistory(c *fiber.Ctx) error {
	ctx := c.Context()
	ticker := strings.ToUpper(c.Params("ticker"))

	limit := c.QueryInt("limit", 30)
	if limit > 365 {
		limit = 365 // Máximo 1 ano
	}

	history, err := h.quoteService.GetHistory(ctx, ticker, limit)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "History not found",
		})
	}

	return c.JSON(fiber.Map{
		"ticker":  ticker,
		"count":   len(history),
		"history": history,
	})
}
