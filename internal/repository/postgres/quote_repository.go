package postgres

import (
	"context"
	"errors"
	"fmt"

	"investment-tracker-br/internal/domain"
	"investment-tracker-br/internal/repository"

	"github.com/jackc/pgx/v5"
)

type quoteRepository struct {
	db *DB
}

func NewQuoteRepository(db *DB) repository.QuoteRepository {
	return &quoteRepository{db: db}
}

// Create insere uma nova cotação
func (r *quoteRepository) Create(ctx context.Context, quote *domain.Quote) error {
	query := `
		INSERT INTO quotes (asset_id, ticker, price, change, volume, market_cap, 
			high, low, open, close, source, fetched_at, quoted_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		ON CONFLICT (ticker, quoted_at, source) DO NOTHING
		RETURNING id, created_at
	`

	err := r.db.Pool.QueryRow(
		ctx, query,
		quote.AssetID, quote.Ticker, quote.Price, quote.Change,
		quote.Volume, quote.MarketCap, quote.High, quote.Low,
		quote.Open, quote.Close, quote.Source,
		quote.FetchedAt, quote.QuotedAt,
	).Scan(&quote.ID, &quote.CreatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Duplicate - não é erro
			return nil
		}
		return fmt.Errorf("failed to create quote: %w", err)
	}

	return nil
}

// FindLatestByTicker retorna a cotação mais recente de um ticker
func (r *quoteRepository) FindLatestByTicker(ctx context.Context, ticker string) (*domain.Quote, error) {
	query := `
		SELECT id, asset_id, ticker, price, change, volume, market_cap,
			high, low, open, close, source, fetched_at, quoted_at, created_at
		FROM quotes
		WHERE ticker = $1
		ORDER BY quoted_at DESC
		LIMIT 1
	`

	var quote domain.Quote
	err := r.db.Pool.QueryRow(ctx, query, ticker).Scan(
		&quote.ID, &quote.AssetID, &quote.Ticker, &quote.Price,
		&quote.Change, &quote.Volume, &quote.MarketCap,
		&quote.High, &quote.Low, &quote.Open, &quote.Close,
		&quote.Source, &quote.FetchedAt, &quote.QuotedAt, &quote.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("no quotes found for ticker %s", ticker)
		}
		return nil, fmt.Errorf("failed to find quote: %w", err)
	}

	return &quote, nil
}

// FindHistoryByTicker retorna o histórico de cotações
func (r *quoteRepository) FindHistoryByTicker(ctx context.Context, ticker string, limit int) ([]domain.Quote, error) {
	query := `
		SELECT id, asset_id, ticker, price, change, volume, market_cap,
			high, low, open, close, source, fetched_at, quoted_at, created_at
		FROM quotes
		WHERE ticker = $1
		ORDER BY quoted_at DESC
		LIMIT $2
	`

	rows, err := r.db.Pool.Query(ctx, query, ticker, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query quotes: %w", err)
	}
	defer rows.Close()

	var quotes []domain.Quote
	for rows.Next() {
		var quote domain.Quote
		err := rows.Scan(
			&quote.ID, &quote.AssetID, &quote.Ticker, &quote.Price,
			&quote.Change, &quote.Volume, &quote.MarketCap,
			&quote.High, &quote.Low, &quote.Open, &quote.Close,
			&quote.Source, &quote.FetchedAt, &quote.QuotedAt, &quote.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan quote: %w", err)
		}
		quotes = append(quotes, quote)
	}

	return quotes, nil
}

// FindByTickerAndDate busca cotação em uma data específica
func (r *quoteRepository) FindByTickerAndDate(ctx context.Context, ticker string, date string) (*domain.Quote, error) {
	query := `
		SELECT id, asset_id, ticker, price, change, volume, market_cap,
			high, low, open, close, source, fetched_at, quoted_at, created_at
		FROM quotes
		WHERE ticker = $1 AND DATE(quoted_at) = $2
		ORDER BY quoted_at DESC
		LIMIT 1
	`

	var quote domain.Quote
	err := r.db.Pool.QueryRow(ctx, query, ticker, date).Scan(
		&quote.ID, &quote.AssetID, &quote.Ticker, &quote.Price,
		&quote.Change, &quote.Volume, &quote.MarketCap,
		&quote.High, &quote.Low, &quote.Open, &quote.Close,
		&quote.Source, &quote.FetchedAt, &quote.QuotedAt, &quote.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("no quote found for %s on %s", ticker, date)
		}
		return nil, fmt.Errorf("failed to find quote: %w", err)
	}

	return &quote, nil
}

// DeleteOlderThan remove cotações antigas (manutenção)
func (r *quoteRepository) DeleteOlderThan(ctx context.Context, days int) error {
	query := `
		DELETE FROM quotes
		WHERE quoted_at < NOW() - INTERVAL '1 day' * $1
	`

	result, err := r.db.Pool.Exec(ctx, query, days)
	if err != nil {
		return fmt.Errorf("failed to delete old quotes: %w", err)
	}

	r.db.logger.Info("Deleted %d old quotes (older than %d days)", result.RowsAffected(), days)
	return nil
}
