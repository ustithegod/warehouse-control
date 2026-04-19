package item

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/ustithegod/warehouse-control/internal/domain"
	"github.com/wb-go/wbf/dbpg"
)

var ErrItemNotFound = errors.New("item not found")

type Queryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

type ListFilter struct {
	Search string
	Limit  int
	Offset int
}

type Repository struct {
	db *dbpg.DB
}

func NewRepository(db *dbpg.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateItem(ctx context.Context, q Queryer, item *domain.Item) (domain.Item, error) {
	const query = `
		INSERT INTO items (id, name, sku, quantity, location, description, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, name, sku, quantity, location, description, created_at, updated_at
	`

	var created domain.Item
	err := q.QueryRowContext(
		ctx,
		query,
		item.ID,
		item.Name,
		item.SKU,
		item.Quantity,
		item.Location,
		item.Description,
		item.CreatedAt,
		item.UpdatedAt,
	).Scan(
		&created.ID,
		&created.Name,
		&created.SKU,
		&created.Quantity,
		&created.Location,
		&created.Description,
		&created.CreatedAt,
		&created.UpdatedAt,
	)
	if err != nil {
		return domain.Item{}, fmt.Errorf("failed to create item: %w", err)
	}

	return created, nil
}

func (r *Repository) GetItemByID(ctx context.Context, id uuid.UUID) (domain.Item, error) {
	const query = `
		SELECT id, name, sku, quantity, location, description, created_at, updated_at
		FROM items
		WHERE id = $1
	`

	var item domain.Item
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&item.ID,
		&item.Name,
		&item.SKU,
		&item.Quantity,
		&item.Location,
		&item.Description,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Item{}, ErrItemNotFound
		}

		return domain.Item{}, fmt.Errorf("failed to get item by id: %w", err)
	}

	return item, nil
}

func (r *Repository) ListItems(ctx context.Context, filter ListFilter) ([]domain.Item, error) {
	query := `
		SELECT id, name, sku, quantity, location, description, created_at, updated_at
		FROM items
	`

	var (
		args       []any
		conditions []string
	)

	if filter.Search != "" {
		args = append(args, "%"+filter.Search+"%")
		conditions = append(conditions, fmt.Sprintf("(name ILIKE $%d OR sku ILIKE $%d OR location ILIKE $%d)", len(args), len(args), len(args)))
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	query += " ORDER BY created_at DESC"

	if filter.Limit > 0 {
		args = append(args, filter.Limit)
		query += fmt.Sprintf(" LIMIT $%d", len(args))
	}

	if filter.Offset > 0 {
		args = append(args, filter.Offset)
		query += fmt.Sprintf(" OFFSET $%d", len(args))
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list items: %w", err)
	}
	defer rows.Close()

	var items []domain.Item
	for rows.Next() {
		var item domain.Item
		if err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.SKU,
			&item.Quantity,
			&item.Location,
			&item.Description,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan item: %w", err)
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate items: %w", err)
	}

	return items, nil
}

func (r *Repository) UpdateItem(ctx context.Context, q Queryer, item *domain.Item) (domain.Item, error) {
	const query = `
		UPDATE items
		SET name = $2,
		    sku = $3,
		    quantity = $4,
		    location = $5,
		    description = $6,
		    updated_at = $7
		WHERE id = $1
		RETURNING id, name, sku, quantity, location, description, created_at, updated_at
	`

	var updated domain.Item
	err := q.QueryRowContext(
		ctx,
		query,
		item.ID,
		item.Name,
		item.SKU,
		item.Quantity,
		item.Location,
		item.Description,
		item.UpdatedAt,
	).Scan(
		&updated.ID,
		&updated.Name,
		&updated.SKU,
		&updated.Quantity,
		&updated.Location,
		&updated.Description,
		&updated.CreatedAt,
		&updated.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Item{}, ErrItemNotFound
		}

		return domain.Item{}, fmt.Errorf("failed to update item: %w", err)
	}

	return updated, nil
}

func (r *Repository) DeleteItem(ctx context.Context, q Queryer, id uuid.UUID) error {
	const query = `
		DELETE FROM items
		WHERE id = $1
	`

	res, err := q.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete item: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return ErrItemNotFound
	}

	return nil
}
