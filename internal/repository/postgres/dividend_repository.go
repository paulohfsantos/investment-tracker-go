package postgres

import (
	"context"
	"errors"
	"fmt"

	"investment-tracker-br/internal/domain"
	"investment-tracker-br/internal/repository"

	"github.com/jackc/pgx/v5"
)

type dividendRepository struct {
	db *DB
}

func NewDividendRepository(db *DB) repository.DividendRepository {
	return &dividendRepository{db: db}
}

// Create insere um novo dividendo
func (r *dividendRepository) Create(ctx context.Context, dividend *domain.Dividend) error {
	query := `
		INSERT INTO dividends (asset_id, ticker, type, value, payment_date, ex_date)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (ticker, ex_date, type) DO NOTHING
		RETURNING id, created_at
	`

	err := r.db.Pool.QueryRow(
		ctx, query,
		dividend.AssetID, dividend.Ticker, dividend.Type,
		dividend.Value, dividend.PaymentDate, dividend.ExDate,
	).Scan(&dividend.ID, &dividend.CreatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Duplicate - não é erro
			return nil
		}
		return fmt.Errorf("failed to create dividend: %w", err)
	}

	return nil
}

// FindByTicker retorna todos os dividendos de um ticker
func (r *dividendRepository) FindByTicker(ctx context.Context, ticker string) ([]domain.Dividend, error) {
	query := `
		SELECT id, asset_id, ticker, type, value, payment_date, ex_date, created_at
		FROM dividends
		WHERE ticker = $1
		ORDER BY payment_date DESC
	`

	rows, err := r.db.Pool.Query(ctx, query, ticker)
	if err != nil {
		return nil, fmt.Errorf("failed to query dividends: %w", err)
	}
	defer rows.Close()

	var dividends []domain.Dividend
	for rows.Next() {
		var div domain.Dividend
		err := rows.Scan(
			&div.ID, &div.AssetID, &div.Ticker, &div.Type,
			&div.Value, &div.PaymentDate, &div.ExDate, &div.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan dividend: %w", err)
		}
		dividends = append(dividends, div)
	}

	return dividends, nil
}

// FindUpcoming retorna dividendos com pagamento futuro
func (r *dividendRepository) FindUpcoming(ctx context.Context) ([]domain.Dividend, error) {
	query := `
		SELECT id, asset_id, ticker, type, value, payment_date, ex_date, created_at
		FROM dividends
		WHERE payment_date >= CURRENT_DATE
		ORDER BY payment_date ASC
		LIMIT 100
	`

	rows, err := r.db.Pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query upcoming dividends: %w", err)
	}
	defer rows.Close()

	var dividends []domain.Dividend
	for rows.Next() {
		var div domain.Dividend
		err := rows.Scan(
			&div.ID, &div.AssetID, &div.Ticker, &div.Type,
			&div.Value, &div.PaymentDate, &div.ExDate, &div.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan dividend: %w", err)
		}
		dividends = append(dividends, div)
	}

	return dividends, nil
}

// FindByYear retorna dividendos de um ticker em um ano específico
func (r *dividendRepository) FindByYear(ctx context.Context, ticker string, year int) ([]domain.Dividend, error) {
	query := `
		SELECT id, asset_id, ticker, type, value, payment_date, ex_date, created_at
		FROM dividends
		WHERE ticker = $1 AND EXTRACT(YEAR FROM payment_date) = $2
		ORDER BY payment_date DESC
	`

	rows, err := r.db.Pool.Query(ctx, query, ticker, year)
	if err != nil {
		return nil, fmt.Errorf("failed to query dividends by year: %w", err)
	}
	defer rows.Close()

	var dividends []domain.Dividend
	for rows.Next() {
		var div domain.Dividend
		err := rows.Scan(
			&div.ID, &div.AssetID, &div.Ticker, &div.Type,
			&div.Value, &div.PaymentDate, &div.ExDate, &div.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan dividend: %w", err)
		}
		dividends = append(dividends, div)
	}

	return dividends, nil
}
