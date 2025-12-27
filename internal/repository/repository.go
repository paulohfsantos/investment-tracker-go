package repository

import (
	"context"
	"investment-tracker-br/internal/domain"
)

// AssetRepository define operações com assets
type AssetRepository interface {
	Create(ctx context.Context, asset *domain.Asset) error
	FindByID(ctx context.Context, id int64) (*domain.Asset, error)
	FindByTicker(ctx context.Context, ticker string) (*domain.Asset, error)
	FindAll(ctx context.Context) ([]domain.Asset, error)
	FindByType(ctx context.Context, assetType domain.AssetType) ([]domain.Asset, error)
	Update(ctx context.Context, asset *domain.Asset) error
	Delete(ctx context.Context, id int64) error
}

// QuoteRepository define operações com cotações
type QuoteRepository interface {
	Create(ctx context.Context, quote *domain.Quote) error
	FindLatestByTicker(ctx context.Context, ticker string) (*domain.Quote, error)
	FindHistoryByTicker(ctx context.Context, ticker string, limit int) ([]domain.Quote, error)
	FindByTickerAndDate(ctx context.Context, ticker string, date string) (*domain.Quote, error)
	DeleteOlderThan(ctx context.Context, days int) error
}

// DividendRepository define operações com dividendos
type DividendRepository interface {
	Create(ctx context.Context, dividend *domain.Dividend) error
	FindByTicker(ctx context.Context, ticker string) ([]domain.Dividend, error)
	FindUpcoming(ctx context.Context) ([]domain.Dividend, error)
	FindByYear(ctx context.Context, ticker string, year int) ([]domain.Dividend, error)
}

// OperationRepository define operações com compras/vendas
type OperationRepository interface {
	Create(ctx context.Context, operation *domain.Operation) error
	FindByID(ctx context.Context, id int64) (*domain.Operation, error)
	FindByTicker(ctx context.Context, ticker string) ([]domain.Operation, error)
	FindAll(ctx context.Context) ([]domain.Operation, error)
	FindByDateRange(ctx context.Context, start, end string) ([]domain.Operation, error)
	Update(ctx context.Context, operation *domain.Operation) error
	Delete(ctx context.Context, id int64) error
}

// PositionRepository define operações com posições
type PositionRepository interface {
	Upsert(ctx context.Context, position *domain.Position) error
	FindByTicker(ctx context.Context, ticker string) (*domain.Position, error)
	FindAll(ctx context.Context) ([]domain.Position, error)
	UpdatePrices(ctx context.Context, ticker string, currentPrice float64) error
	Delete(ctx context.Context, ticker string) error
}

// IPCARepository define operações com IPCA
type IPCARepository interface {
	Create(ctx context.Context, ipca *domain.IPCAHistory) error
	FindByYearMonth(ctx context.Context, year, month int) (*domain.IPCAHistory, error)
	FindByDateRange(ctx context.Context, start, end string) ([]domain.IPCAHistory, error)
	FindLast12Months(ctx context.Context) ([]domain.IPCAHistory, error)
}
