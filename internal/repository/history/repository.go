package history

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/ustithegod/warehouse-control/internal/domain"
	"github.com/wb-go/wbf/dbpg"
)

type ListFilter struct {
	ItemID  *uuid.UUID
	ActorID string
	Action  string
	From    *time.Time
	To      *time.Time
	Limit   int
	Offset  int
}

type Repository struct {
	db *dbpg.DB
}

func NewRepository(db *dbpg.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) ListHistory(ctx context.Context, filter ListFilter) ([]domain.ItemHistory, error) {
	query := `
		SELECT id, item_id, action, actor_id, actor_role, changed_at, old_data, new_data
		FROM item_history
	`

	var (
		args       []any
		conditions []string
	)

	addCondition := func(condition string, value any) {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf(condition, len(args)))
	}

	if filter.ItemID != nil {
		addCondition("item_id = $%d", *filter.ItemID)
	}
	if filter.ActorID != "" {
		addCondition("actor_id = $%d", filter.ActorID)
	}
	if filter.Action != "" {
		addCondition("action = $%d", filter.Action)
	}
	if filter.From != nil {
		addCondition("changed_at >= $%d", filter.From.UTC())
	}
	if filter.To != nil {
		addCondition("changed_at <= $%d", filter.To.UTC())
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	query += " ORDER BY changed_at DESC, id DESC"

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
		return nil, fmt.Errorf("failed to list history: %w", err)
	}
	defer rows.Close()

	var history []domain.ItemHistory
	for rows.Next() {
		var (
			record    domain.ItemHistory
			oldData   []byte
			newData   []byte
			actorRole string
		)

		if err := rows.Scan(
			&record.ID,
			&record.ItemID,
			&record.Action,
			&record.ActorID,
			&actorRole,
			&record.ChangedAt,
			&oldData,
			&newData,
		); err != nil {
			return nil, fmt.Errorf("failed to scan history row: %w", err)
		}

		record.ActorRole = domain.Role(actorRole)
		record.OldData = oldData
		record.NewData = newData
		history = append(history, record)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate history rows: %w", err)
	}

	return history, nil
}

type TxSetter struct{}

func (TxSetter) SetActor(ctx context.Context, tx *sql.Tx, identity domain.Identity) error {
	const query = "SELECT set_config($1, $2, true)"

	if _, err := tx.ExecContext(ctx, query, "app.user_id", identity.UserID); err != nil {
		return fmt.Errorf("failed to set actor id: %w", err)
	}

	if _, err := tx.ExecContext(ctx, query, "app.user_role", identity.Role.String()); err != nil {
		return fmt.Errorf("failed to set actor role: %w", err)
	}

	return nil
}
