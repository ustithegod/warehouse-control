package item

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/ustithegod/warehouse-control/internal/domain"
	historyrepo "github.com/ustithegod/warehouse-control/internal/repository/history"
	itemrepo "github.com/ustithegod/warehouse-control/internal/repository/item"
	"github.com/wb-go/wbf/dbpg"
)

var (
	ErrInvalidName        = errors.New("name is required")
	ErrInvalidSKU         = errors.New("sku is required")
	ErrInvalidQuantity    = errors.New("quantity must be greater than or equal to zero")
	ErrInvalidLocation    = errors.New("location is required")
	ErrInvalidLimit       = errors.New("limit must be between 1 and 100")
	ErrInvalidOffset      = errors.New("offset must be greater than or equal to zero")
	ErrMissingIdentity    = errors.New("identity is required")
	ErrForbidden          = errors.New("forbidden")
	ErrWriteAccessDenied  = errors.New("write access denied")
	ErrDeleteAccessDenied = errors.New("delete access denied")
)

type itemRepository interface {
	CreateItem(ctx context.Context, q itemrepo.Queryer, item *domain.Item) (domain.Item, error)
	GetItemByID(ctx context.Context, id uuid.UUID) (domain.Item, error)
	ListItems(ctx context.Context, filter itemrepo.ListFilter) ([]domain.Item, error)
	UpdateItem(ctx context.Context, q itemrepo.Queryer, item *domain.Item) (domain.Item, error)
	DeleteItem(ctx context.Context, q itemrepo.Queryer, id uuid.UUID) error
}

type actorSetter interface {
	SetActor(ctx context.Context, tx *sql.Tx, identity domain.Identity) error
}

type CreateItemInput struct {
	Name        string
	SKU         string
	Quantity    int64
	Location    string
	Description string
}

type UpdateItemInput struct {
	Name        string
	SKU         string
	Quantity    int64
	Location    string
	Description string
}

type ListItemsFilter struct {
	Search string
	Limit  int
	Offset int
}

type Service struct {
	db          *dbpg.DB
	repo        itemRepository
	actorSetter actorSetter
}

func NewService(db *dbpg.DB, repo itemRepository, actorSetter actorSetter) *Service {
	return &Service{
		db:          db,
		repo:        repo,
		actorSetter: actorSetter,
	}
}

func (s *Service) CreateItem(ctx context.Context, identity domain.Identity, input CreateItemInput) (domain.Item, error) {
	if err := ensureWriteAccess(identity); err != nil {
		return domain.Item{}, err
	}

	item, err := normalizeItemInput(input.Name, input.SKU, input.Quantity, input.Location, input.Description)
	if err != nil {
		return domain.Item{}, err
	}

	now := time.Now().UTC()
	item.ID = uuid.New()
	item.CreatedAt = now
	item.UpdatedAt = now

	var created domain.Item
	err = s.db.WithTx(ctx, func(tx *sql.Tx) error {
		if err := s.actorSetter.SetActor(ctx, tx, identity); err != nil {
			return err
		}

		var txq txQueryer
		txq.tx = tx

		created, err = s.repo.CreateItem(ctx, txq, &item)
		return err
	})
	if err != nil {
		return domain.Item{}, err
	}

	return created, nil
}

func (s *Service) GetItemByID(ctx context.Context, id uuid.UUID) (domain.Item, error) {
	return s.repo.GetItemByID(ctx, id)
}

func (s *Service) ListItems(ctx context.Context, filter ListItemsFilter) ([]domain.Item, error) {
	if filter.Limit < 0 || filter.Limit > 100 || filter.Limit == 0 {
		if filter.Limit != 0 {
			return nil, ErrInvalidLimit
		}
		filter.Limit = 50
	}
	if filter.Offset < 0 {
		return nil, ErrInvalidOffset
	}

	return s.repo.ListItems(ctx, itemrepo.ListFilter{
		Search: strings.TrimSpace(filter.Search),
		Limit:  filter.Limit,
		Offset: filter.Offset,
	})
}

func (s *Service) UpdateItem(ctx context.Context, identity domain.Identity, id uuid.UUID, input UpdateItemInput) (domain.Item, error) {
	if err := ensureWriteAccess(identity); err != nil {
		return domain.Item{}, err
	}

	item, err := normalizeItemInput(input.Name, input.SKU, input.Quantity, input.Location, input.Description)
	if err != nil {
		return domain.Item{}, err
	}

	item.ID = id
	item.UpdatedAt = time.Now().UTC()

	var updated domain.Item
	err = s.db.WithTx(ctx, func(tx *sql.Tx) error {
		if err := s.actorSetter.SetActor(ctx, tx, identity); err != nil {
			return err
		}

		var txq txQueryer
		txq.tx = tx

		updated, err = s.repo.UpdateItem(ctx, txq, &item)
		return err
	})
	if err != nil {
		return domain.Item{}, err
	}

	return updated, nil
}

func (s *Service) DeleteItem(ctx context.Context, identity domain.Identity, id uuid.UUID) error {
	if identity.UserID == "" {
		return ErrMissingIdentity
	}
	if identity.Role != domain.RoleAdmin {
		return ErrDeleteAccessDenied
	}

	return s.db.WithTx(ctx, func(tx *sql.Tx) error {
		if err := s.actorSetter.SetActor(ctx, tx, identity); err != nil {
			return err
		}

		var txq txQueryer
		txq.tx = tx

		return s.repo.DeleteItem(ctx, txq, id)
	})
}

func ensureWriteAccess(identity domain.Identity) error {
	if identity.UserID == "" {
		return ErrMissingIdentity
	}
	if identity.Role != domain.RoleAdmin && identity.Role != domain.RoleManager {
		return ErrWriteAccessDenied
	}

	return nil
}

func normalizeItemInput(name, sku string, quantity int64, location, description string) (domain.Item, error) {
	item := domain.Item{
		Name:        strings.TrimSpace(name),
		SKU:         strings.TrimSpace(strings.ToUpper(sku)),
		Quantity:    quantity,
		Location:    strings.TrimSpace(location),
		Description: strings.TrimSpace(description),
	}

	switch {
	case item.Name == "":
		return domain.Item{}, ErrInvalidName
	case item.SKU == "":
		return domain.Item{}, ErrInvalidSKU
	case item.Quantity < 0:
		return domain.Item{}, ErrInvalidQuantity
	case item.Location == "":
		return domain.Item{}, ErrInvalidLocation
	}

	return item, nil
}

type txQueryer struct {
	tx *sql.Tx
}

func (t txQueryer) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return t.tx.QueryContext(ctx, query, args...)
}

func (t txQueryer) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return t.tx.QueryRowContext(ctx, query, args...)
}

func (t txQueryer) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return t.tx.ExecContext(ctx, query, args...)
}

var _ actorSetter = historyrepo.TxSetter{}
