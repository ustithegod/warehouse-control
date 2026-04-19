package history

import (
	"context"
	"encoding/csv"
	"errors"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/ustithegod/warehouse-control/internal/domain"
	historyrepo "github.com/ustithegod/warehouse-control/internal/repository/history"
)

var (
	ErrHistoryAccessDenied = errors.New("history access denied")
	ErrInvalidAction       = errors.New("invalid action")
	ErrInvalidDateRange    = errors.New("from must be less than or equal to to")
	ErrInvalidLimit        = errors.New("limit must be between 1 and 500")
	ErrInvalidOffset       = errors.New("offset must be greater than or equal to zero")
)

type historyRepository interface {
	ListHistory(ctx context.Context, filter historyrepo.ListFilter) ([]domain.ItemHistory, error)
}

type ListFilter struct {
	ItemID  *uuid.UUID
	ActorID string
	Action  string
	From    *time.Time
	To      *time.Time
	Limit   int
	Offset  int
}

type Service struct {
	repo historyRepository
}

func NewService(repo historyRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListHistory(ctx context.Context, identity domain.Identity, filter ListFilter) ([]domain.ItemHistory, error) {
	if identity.Role != domain.RoleAdmin {
		return nil, ErrHistoryAccessDenied
	}
	if err := validateFilter(filter); err != nil {
		return nil, err
	}

	return s.repo.ListHistory(ctx, historyrepo.ListFilter(filter))
}

func (s *Service) WriteCSV(w *csv.Writer, history []domain.ItemHistory) error {
	if err := w.Write([]string{"id", "item_id", "action", "actor_id", "actor_role", "changed_at", "old_data", "new_data"}); err != nil {
		return err
	}

	for _, record := range history {
		if err := w.Write([]string{
			intToString(record.ID),
			record.ItemID.String(),
			record.Action,
			record.ActorID,
			record.ActorRole.String(),
			record.ChangedAt.Format(time.RFC3339),
			string(record.OldData),
			string(record.NewData),
		}); err != nil {
			return err
		}
	}

	w.Flush()
	return w.Error()
}

func validateFilter(filter ListFilter) error {
	if filter.From != nil && filter.To != nil && filter.From.After(*filter.To) {
		return ErrInvalidDateRange
	}
	if filter.Action != "" && filter.Action != "insert" && filter.Action != "update" && filter.Action != "delete" {
		return ErrInvalidAction
	}
	if filter.Limit < 0 || filter.Limit > 500 || filter.Limit == 0 {
		if filter.Limit != 0 {
			return ErrInvalidLimit
		}
	}
	if filter.Offset < 0 {
		return ErrInvalidOffset
	}

	return nil
}

func intToString(value int64) string {
	return strconv.FormatInt(value, 10)
}
