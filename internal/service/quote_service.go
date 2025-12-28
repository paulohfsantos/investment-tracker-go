package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"investment-tracker-br/internal/domain"
	"investment-tracker-br/internal/integration/brapi"
	"investment-tracker-br/internal/repository"
	"investment-tracker-br/pkg/cache"
	"investment-tracker-br/pkg/logger"
)

const (
	quoteCacheTTL = 15 * time.Minute
	quoteCacheKey = "quote:%s" // quote:PETR4
)

type QuoteService struct {
	brapiClient *brapi.Client
	assetRepo   repository.AssetRepository
	quoteRepo   repository.QuoteRepository
	cache       *cache.Redis
	logger      *logger.Logger
}

func NewQuoteService(
	brapiClient *brapi.Client,
	assetRepo repository.AssetRepository,
	quoteRepo repository.QuoteRepository,
	cache *cache.Redis,
	logger *logger.Logger,
) *QuoteService {
	return &QuoteService{
		brapiClient: brapiClient,
		assetRepo:   assetRepo,
		quoteRepo:   quoteRepo,
		cache:       cache,
		logger:      logger,
	}
}

// GetQuote busca cotação (cache → banco → API)
func (s *QuoteService) GetQuote(ctx context.Context, ticker string) (*domain.Quote, error) {
	ticker = strings.ToUpper(ticker) // Ex: petr4 → PETR4

	// 1. Tentar buscar do cache (Redis)
	cacheKey := fmt.Sprintf(quoteCacheKey, ticker)
	var cachedQuote domain.Quote

	err := s.cache.Get(ctx, cacheKey, &cachedQuote)
	if err == nil {
		s.logger.Debug("Cache HIT: %s", ticker)
		return &cachedQuote, nil
	}

	s.logger.Debug("Cache MISS: %s", ticker)

	// 2. Buscar da API (brapi.dev)
	brapiResp, err := s.brapiClient.GetQuote(ctx, ticker)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch quote from brapi: %w", err)
	}

	if len(brapiResp.Results) == 0 {
		return nil, fmt.Errorf("ticker %s not found", ticker)
	}

	result := brapiResp.Results[0]

	// 3. Garantir que o asset existe no banco (auto-populate)
	asset, err := s.ensureAssetExists(ctx, &result)
	if err != nil {
		return nil, fmt.Errorf("failed to ensure asset exists: %w", err)
	}

	// 4. Criar objeto Quote
	quote := &domain.Quote{
		AssetID:   asset.ID,
		Ticker:    ticker,
		Price:     result.RegularMarketPrice,
		Change:    result.RegularMarketChangePercent,
		Volume:    result.RegularMarketVolume,
		MarketCap: result.MarketCap,
		High:      result.RegularMarketDayHigh,
		Low:       result.RegularMarketDayLow,
		Open:      result.RegularMarketOpen,
		Close:     result.RegularMarketPreviousClose,
		Source:    "brapi",
		FetchedAt: time.Now(),
		QuotedAt:  result.RegularMarketTime,
	}

	// 5. Salvar no banco (histórico)
	if err := s.quoteRepo.Create(ctx, quote); err != nil {
		s.logger.Warn("Failed to save quote to database: %v", err)
		// Não falha a request por isso
	}

	// 6. Salvar no cache (15 min)
	if err := s.cache.Set(ctx, cacheKey, quote, quoteCacheTTL); err != nil {
		s.logger.Warn("Failed to cache quote: %v", err)
		// Não falha a request por isso
	}

	return quote, nil
}

// GetMultipleQuotes busca múltiplas cotações de uma vez
func (s *QuoteService) GetMultipleQuotes(ctx context.Context, tickers []string) (map[string]*domain.Quote, error) {
	result := make(map[string]*domain.Quote)
	var tickersToFetch []string

	// Verificar cache primeiro
	for _, ticker := range tickers {
		ticker = strings.ToUpper(ticker)
		cacheKey := fmt.Sprintf(quoteCacheKey, ticker)

		var cachedQuote domain.Quote
		if err := s.cache.Get(ctx, cacheKey, &cachedQuote); err == nil {
			result[ticker] = &cachedQuote
			s.logger.Debug("Cache HIT: %s", ticker)
		} else {
			tickersToFetch = append(tickersToFetch, ticker)
		}
	}

	// Se todos estavam no cache, retorna
	if len(tickersToFetch) == 0 {
		return result, nil
	}

	// Buscar os que faltam da API
	tickersStr := strings.Join(tickersToFetch, ",")
	brapiResp, err := s.brapiClient.GetQuote(ctx, tickersStr)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch quotes from brapi: %w", err)
	}

	// Processar cada resultado
	for _, brapiResult := range brapiResp.Results {
		asset, err := s.ensureAssetExists(ctx, &brapiResult)
		if err != nil {
			s.logger.Warn("Failed to ensure asset %s exists: %v", brapiResult.Symbol, err)
			continue
		}

		quote := &domain.Quote{
			AssetID:   asset.ID,
			Ticker:    brapiResult.Symbol,
			Price:     brapiResult.RegularMarketPrice,
			Change:    brapiResult.RegularMarketChangePercent,
			Volume:    brapiResult.RegularMarketVolume,
			MarketCap: brapiResult.MarketCap,
			High:      brapiResult.RegularMarketDayHigh,
			Low:       brapiResult.RegularMarketDayLow,
			Open:      brapiResult.RegularMarketOpen,
			Close:     brapiResult.RegularMarketPreviousClose,
			Source:    "brapi",
			FetchedAt: time.Now(),
			QuotedAt:  brapiResult.RegularMarketTime,
		}

		// Salvar no banco
		if err := s.quoteRepo.Create(ctx, quote); err != nil {
			s.logger.Warn("Failed to save quote %s: %v", quote.Ticker, err)
		}

		// Cachear
		cacheKey := fmt.Sprintf(quoteCacheKey, quote.Ticker)
		if err := s.cache.Set(ctx, cacheKey, quote, quoteCacheTTL); err != nil {
			s.logger.Warn("Failed to cache quote %s: %v", quote.Ticker, err)
		}

		result[brapiResult.Symbol] = quote
	}

	return result, nil
}

// ensureAssetExists garante que o asset existe no banco, criando se necessário
func (s *QuoteService) ensureAssetExists(ctx context.Context, result *brapi.QuoteResult) (*domain.Asset, error) {
	// Tentar buscar
	asset, err := s.assetRepo.FindByTicker(ctx, result.Symbol)
	if err == nil {
		return asset, nil
	}

	// Não existe, criar
	assetType := determineAssetType(result.Symbol)

	newAsset := &domain.Asset{
		Ticker:      result.Symbol,
		Name:        result.ShortName,
		Type:        assetType,
		Description: result.LongName,
	}

	if err := s.assetRepo.Create(ctx, newAsset); err != nil {
		return nil, fmt.Errorf("failed to create asset: %w", err)
	}

	s.logger.Info("📦 Auto-created asset: %s (%s)", newAsset.Ticker, newAsset.Name)
	return newAsset, nil
}

// determineAssetType determina o tipo do ativo pelo ticker
func determineAssetType(ticker string) domain.AssetType {
	ticker = strings.ToUpper(ticker)

	// FIIs terminam com 11
	if strings.HasSuffix(ticker, "11") {
		return domain.AssetTypeFII
	}

	// BDRs terminam com 32, 33, 34, 35
	if strings.HasSuffix(ticker, "32") || strings.HasSuffix(ticker, "33") ||
		strings.HasSuffix(ticker, "34") || strings.HasSuffix(ticker, "35") {
		return domain.AssetTypeBDR
	}

	// ETFs conhecidos
	etfs := map[string]bool{
		"BOVA11": true, "SMAL11": true, "IVVB11": true,
		"DIVO11": true, "HASH11": true, "PIBB11": true,
	}
	if etfs[ticker] {
		return domain.AssetTypeETF
	}

	// Default: ação
	return domain.AssetTypeStock
}

// GetHistory retorna histórico de cotações
func (s *QuoteService) GetHistory(ctx context.Context, ticker string, limit int) ([]domain.Quote, error) {
	ticker = strings.ToUpper(ticker)
	return s.quoteRepo.FindHistoryByTicker(ctx, ticker, limit)
}
