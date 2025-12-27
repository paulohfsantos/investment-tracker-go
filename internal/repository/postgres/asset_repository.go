package postgres

import (
	"context"
	"errors"
	"fmt"

	"investment-tracker-br/internal/domain"
	"investment-tracker-br/internal/repository"

	"github.com/jackc/pgx/v5"
)

type assetRepository struct {
	db *DB
}

// NewAssetRepository cria uma nova instância do repository
func NewAssetRepository(db *DB) repository.AssetRepository {
	return &assetRepository{db: db}
}

// Create insere um novo asset no banco
func (r *assetRepository) Create(ctx context.Context, asset *domain.Asset) error {
	query := `
		INSERT INTO assets (ticker, name, type, sector, description)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`

	err := r.db.Pool.QueryRow(
		ctx,
		query,
		asset.Ticker,
		asset.Name,
		asset.Type,
		asset.Sector,
		asset.Description,
	).Scan(&asset.ID, &asset.CreatedAt, &asset.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create asset: %w", err)
	}

	r.db.logger.Info("Asset created: %s (%s)", asset.Ticker, asset.Name)
	return nil
}

// FindByID busca um asset por ID
func (r *assetRepository) FindByID(ctx context.Context, id int64) (*domain.Asset, error) {
	query := `
		SELECT id, ticker, name, type, sector, description, created_at, updated_at
		FROM assets
		WHERE id = $1
	`

	var asset domain.Asset
	err := r.db.Pool.QueryRow(ctx, query, id).Scan(
		&asset.ID,
		&asset.Ticker,
		&asset.Name,
		&asset.Type,
		&asset.Sector,
		&asset.Description,
		&asset.CreatedAt,
		&asset.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("asset not found with id %d", id)
		}
		return nil, fmt.Errorf("failed to find asset: %w", err)
	}

	return &asset, nil
}

// FindByTicker busca um asset por ticker
func (r *assetRepository) FindByTicker(ctx context.Context, ticker string) (*domain.Asset, error) {
	query := `
		SELECT id, ticker, name, type, sector, description, created_at, updated_at
		FROM assets
		WHERE ticker = $1
	`

	var asset domain.Asset
	err := r.db.Pool.QueryRow(ctx, query, ticker).Scan(
		&asset.ID,
		&asset.Ticker,
		&asset.Name,
		&asset.Type,
		&asset.Sector,
		&asset.Description,
		&asset.CreatedAt,
		&asset.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("asset not found with ticker %s", ticker)
		}
		return nil, fmt.Errorf("failed to find asset: %w", err)
	}

	return &asset, nil
}

// FindAll retorna todos os assets
func (r *assetRepository) FindAll(ctx context.Context) ([]domain.Asset, error) {
	query := `
		SELECT id, ticker, name, type, sector, description, created_at, updated_at
		FROM assets
		ORDER BY ticker
	`

	rows, err := r.db.Pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query assets: %w", err)
	}
	defer rows.Close()

	var assets []domain.Asset
	for rows.Next() {
		var asset domain.Asset
		err := rows.Scan(
			&asset.ID,
			&asset.Ticker,
			&asset.Name,
			&asset.Type,
			&asset.Sector,
			&asset.Description,
			&asset.CreatedAt,
			&asset.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan asset: %w", err)
		}
		assets = append(assets, asset)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating assets: %w", err)
	}

	return assets, nil
}

// FindByType busca assets por tipo (STOCK, FII, BDR, ETF)
func (r *assetRepository) FindByType(ctx context.Context, assetType domain.AssetType) ([]domain.Asset, error) {
	query := `
		SELECT id, ticker, name, type, sector, description, created_at, updated_at
		FROM assets
		WHERE type = $1
		ORDER BY ticker
	`

	rows, err := r.db.Pool.Query(ctx, query, assetType)
	if err != nil {
		return nil, fmt.Errorf("failed to query assets by type: %w", err)
	}
	defer rows.Close()

	var assets []domain.Asset
	for rows.Next() {
		var asset domain.Asset
		err := rows.Scan(
			&asset.ID,
			&asset.Ticker,
			&asset.Name,
			&asset.Type,
			&asset.Sector,
			&asset.Description,
			&asset.CreatedAt,
			&asset.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan asset: %w", err)
		}
		assets = append(assets, asset)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating assets: %w", err)
	}

	return assets, nil
}

// Update atualiza um asset
func (r *assetRepository) Update(ctx context.Context, asset *domain.Asset) error {
	query := `
		UPDATE assets
		SET name = $1, type = $2, sector = $3, description = $4
		WHERE id = $5
		RETURNING updated_at
	`

	err := r.db.Pool.QueryRow(
		ctx,
		query,
		asset.Name,
		asset.Type,
		asset.Sector,
		asset.Description,
		asset.ID,
	).Scan(&asset.UpdatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("asset not found with id %d", asset.ID)
		}
		return fmt.Errorf("failed to update asset: %w", err)
	}

	r.db.logger.Info("Asset updated: %s", asset.Ticker)
	return nil
}

// Delete remove um asset
func (r *assetRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM assets WHERE id = $1`

	result, err := r.db.Pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete asset: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("asset not found with id %d", id)
	}

	r.db.logger.Info("Asset deleted: id=%d", id)
	return nil
}
