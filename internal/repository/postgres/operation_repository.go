package postgres

import (
	"context"
	"errors"
	"fmt"

	"investment-tracker-br/internal/domain"
	"investment-tracker-br/internal/repository"

	"github.com/jackc/pgx/v5"
)

type operationRepository struct {
	db *DB
}

func NewOperationRepository(db *DB) repository.OperationRepository {
	return &operationRepository{db: db}
}

// Create insere uma nova operação
func (r *operationRepository) Create(ctx context.Context, operation *domain.Operation) error {
	// Calcular total_value antes de inserir
	operation.CalculateTotalValue()

	query := `
		INSERT INTO operations (ticker, type, quantity, price, total_value, fees, executed_at, description)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at
	`

	err := r.db.Pool.QueryRow(
		ctx, query,
		operation.Ticker, operation.Type, operation.Quantity,
		operation.Price, operation.TotalValue, operation.Fees,
		operation.ExecutedAt, operation.Description,
	).Scan(&operation.ID, &operation.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create operation: %w", err)
	}

	r.db.logger.Info("Operation created: %s %s %d @ %.2f",
		operation.Type, operation.Ticker, operation.Quantity, operation.Price)
	return nil
}

// FindByID busca uma operação por ID
func (r *operationRepository) FindByID(ctx context.Context, id int64) (*domain.Operation, error) {
	query := `
		SELECT id, ticker, type, quantity, price, total_value, fees, executed_at, description, created_at
		FROM operations
		WHERE id = $1
	`

	var op domain.Operation
	err := r.db.Pool.QueryRow(ctx, query, id).Scan(
		&op.ID, &op.Ticker, &op.Type, &op.Quantity, &op.Price,
		&op.TotalValue, &op.Fees, &op.ExecutedAt, &op.Description, &op.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("operation not found with id %d", id)
		}
		return nil, fmt.Errorf("failed to find operation: %w", err)
	}

	return &op, nil
}

// FindByTicker retorna todas as operações de um ticker
func (r *operationRepository) FindByTicker(ctx context.Context, ticker string) ([]domain.Operation, error) {
	query := `
		SELECT id, ticker, type, quantity, price, total_value, fees, executed_at, description, created_at
		FROM operations
		WHERE ticker = $1
		ORDER BY executed_at DESC
	`

	rows, err := r.db.Pool.Query(ctx, query, ticker)
	if err != nil {
		return nil, fmt.Errorf("failed to query operations: %w", err)
	}
	defer rows.Close()

	var operations []domain.Operation
	for rows.Next() {
		var op domain.Operation
		err := rows.Scan(
			&op.ID, &op.Ticker, &op.Type, &op.Quantity, &op.Price,
			&op.TotalValue, &op.Fees, &op.ExecutedAt, &op.Description, &op.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan operation: %w", err)
		}
		operations = append(operations, op)
	}

	return operations, nil
}

// FindAll retorna todas as operações
func (r *operationRepository) FindAll(ctx context.Context) ([]domain.Operation, error) {
	query := `
		SELECT id, ticker, type, quantity, price, total_value, fees, executed_at, description, created_at
		FROM operations
		ORDER BY executed_at DESC
	`

	rows, err := r.db.Pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query operations: %w", err)
	}
	defer rows.Close()

	var operations []domain.Operation
	for rows.Next() {
		var op domain.Operation
		err := rows.Scan(
			&op.ID, &op.Ticker, &op.Type, &op.Quantity, &op.Price,
			&op.TotalValue, &op.Fees, &op.ExecutedAt, &op.Description, &op.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan operation: %w", err)
		}
		operations = append(operations, op)
	}

	return operations, nil
}

// FindByDateRange retorna operações em um intervalo de datas
func (r *operationRepository) FindByDateRange(ctx context.Context, start, end string) ([]domain.Operation, error) {
	query := `
		SELECT id, ticker, type, quantity, price, total_value, fees, executed_at, description, created_at
		FROM operations
		WHERE DATE(executed_at) BETWEEN $1 AND $2
		ORDER BY executed_at DESC
	`

	rows, err := r.db.Pool.Query(ctx, query, start, end)
	if err != nil {
		return nil, fmt.Errorf("failed to query operations by date range: %w", err)
	}
	defer rows.Close()

	var operations []domain.Operation
	for rows.Next() {
		var op domain.Operation
		err := rows.Scan(
			&op.ID, &op.Ticker, &op.Type, &op.Quantity, &op.Price,
			&op.TotalValue, &op.Fees, &op.ExecutedAt, &op.Description, &op.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan operation: %w", err)
		}
		operations = append(operations, op)
	}

	return operations, nil
}

// Update atualiza uma operação
func (r *operationRepository) Update(ctx context.Context, operation *domain.Operation) error {
	operation.CalculateTotalValue()

	query := `
		UPDATE operations
		SET quantity = $1, price = $2, total_value = $3, fees = $4, 
		    executed_at = $5, description = $6
		WHERE id = $7
	`

	result, err := r.db.Pool.Exec(
		ctx, query,
		operation.Quantity, operation.Price, operation.TotalValue,
		operation.Fees, operation.ExecutedAt, operation.Description,
		operation.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update operation: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("operation not found with id %d", operation.ID)
	}

	r.db.logger.Info("Operation updated: id=%d", operation.ID)
	return nil
}

// Delete remove uma operação
func (r *operationRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM operations WHERE id = $1`

	result, err := r.db.Pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete operation: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("operation not found with id %d", id)
	}

	r.db.logger.Info("Operation deleted: id=%d", id)
	return nil
}
