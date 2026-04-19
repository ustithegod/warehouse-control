package http

import (
	"encoding/json"
	"time"

	"github.com/ustithegod/warehouse-control/internal/domain"
)

type issueTokenRequest struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
}

type issueTokenResponse struct {
	Token string `json:"token"`
}

type createItemRequest struct {
	Name        string `json:"name"`
	SKU         string `json:"sku"`
	Quantity    int64  `json:"quantity"`
	Location    string `json:"location"`
	Description string `json:"description"`
}

type updateItemRequest struct {
	Name        string `json:"name"`
	SKU         string `json:"sku"`
	Quantity    int64  `json:"quantity"`
	Location    string `json:"location"`
	Description string `json:"description"`
}

type errorResponse struct {
	Error string `json:"error"`
}

type itemResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	SKU         string `json:"sku"`
	Quantity    int64  `json:"quantity"`
	Location    string `json:"location"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

type itemListResponse struct {
	Items []itemResponse `json:"items"`
}

type historyResponse struct {
	ID        int64           `json:"id"`
	ItemID    string          `json:"item_id"`
	Action    string          `json:"action"`
	ActorID   string          `json:"actor_id"`
	ActorRole string          `json:"actor_role"`
	ChangedAt string          `json:"changed_at"`
	OldData   json.RawMessage `json:"old_data,omitempty"`
	NewData   json.RawMessage `json:"new_data,omitempty"`
}

type historyListResponse struct {
	History []historyResponse `json:"history"`
}

func newItemResponse(item domain.Item) itemResponse {
	return itemResponse{
		ID:          item.ID.String(),
		Name:        item.Name,
		SKU:         item.SKU,
		Quantity:    item.Quantity,
		Location:    item.Location,
		Description: item.Description,
		CreatedAt:   item.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   item.UpdatedAt.Format(time.RFC3339),
	}
}

func newHistoryResponse(record domain.ItemHistory) historyResponse {
	return historyResponse{
		ID:        record.ID,
		ItemID:    record.ItemID.String(),
		Action:    record.Action,
		ActorID:   record.ActorID,
		ActorRole: record.ActorRole.String(),
		ChangedAt: record.ChangedAt.Format(time.RFC3339),
		OldData:   json.RawMessage(record.OldData),
		NewData:   json.RawMessage(record.NewData),
	}
}
