package http

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/ustithegod/warehouse-control/internal/domain"
	itemrepo "github.com/ustithegod/warehouse-control/internal/repository/item"
	authservice "github.com/ustithegod/warehouse-control/internal/service/auth"
	historyservice "github.com/ustithegod/warehouse-control/internal/service/history"
	itemservice "github.com/ustithegod/warehouse-control/internal/service/item"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/logger"
)

type tokenIssuer interface {
	IssueToken(userID string, role domain.Role) (string, error)
	ParseToken(raw string) (domain.Identity, error)
}

type itemCreator interface {
	CreateItem(ctx context.Context, identity domain.Identity, input itemservice.CreateItemInput) (domain.Item, error)
}

type itemLister interface {
	ListItems(ctx context.Context, filter itemservice.ListItemsFilter) ([]domain.Item, error)
}

type itemReader interface {
	GetItemByID(ctx context.Context, id uuid.UUID) (domain.Item, error)
}

type itemUpdater interface {
	UpdateItem(ctx context.Context, identity domain.Identity, id uuid.UUID, input itemservice.UpdateItemInput) (domain.Item, error)
}

type itemDeleter interface {
	DeleteItem(ctx context.Context, identity domain.Identity, id uuid.UUID) error
}

type historyLister interface {
	ListHistory(ctx context.Context, identity domain.Identity, filter historyservice.ListFilter) ([]domain.ItemHistory, error)
	WriteCSV(w *csv.Writer, history []domain.ItemHistory) error
}

type Handler struct {
	auth    tokenIssuer
	create  itemCreator
	list    itemLister
	read    itemReader
	update  itemUpdater
	delete  itemDeleter
	history historyLister
	log     logger.Logger
}

func NewRouter(
	auth tokenIssuer,
	create itemCreator,
	list itemLister,
	read itemReader,
	update itemUpdater,
	delete itemDeleter,
	history historyLister,
	log logger.Logger,
	env string,
) http.Handler {
	handler := &Handler{
		auth:    auth,
		create:  create,
		list:    list,
		read:    read,
		update:  update,
		delete:  delete,
		history: history,
		log:     log,
	}

	ginMode := "debug"
	if env == "prod" {
		ginMode = "release"
	}

	router := ginext.New(ginMode)
	router.Use(ginext.Logger(), ginext.Recovery(), requestIDMiddleware(), corsMiddleware())

	router.GET("/healthz", handler.healthz)
	router.POST("/auth/token", handler.issueToken)

	api := router.Group("/")
	api.Use(handler.authMiddleware())
	{
		api.POST("/items", requireRoles(domain.RoleAdmin, domain.RoleManager), handler.createItem)
		api.GET("/items", requireRoles(domain.RoleAdmin, domain.RoleManager, domain.RoleViewer), handler.listItems)
		api.GET("/items/:id", requireRoles(domain.RoleAdmin, domain.RoleManager, domain.RoleViewer), handler.getItem)
		api.PUT("/items/:id", requireRoles(domain.RoleAdmin, domain.RoleManager), handler.updateItem)
		api.DELETE("/items/:id", requireRoles(domain.RoleAdmin), handler.deleteItem)
		api.GET("/history", requireRoles(domain.RoleAdmin), handler.listHistory)
		api.GET("/history/export", requireRoles(domain.RoleAdmin), handler.exportHistoryCSV)
	}

	return router
}

func (h *Handler) healthz(c *ginext.Context) {
	c.JSON(http.StatusOK, ginext.H{"status": "ok"})
}

func (h *Handler) issueToken(c *ginext.Context) {
	var req issueTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, err.Error())
		return
	}

	role := domain.Role(strings.ToLower(strings.TrimSpace(req.Role)))
	token, err := h.auth.IssueToken(strings.TrimSpace(req.UserID), role)
	if err != nil {
		switch {
		case errors.Is(err, authservice.ErrInvalidRole), errors.Is(err, authservice.ErrInvalidToken):
			writeError(c, http.StatusBadRequest, err.Error())
		default:
			h.log.Error("failed to issue token", "error", err)
			writeError(c, http.StatusInternalServerError, "failed to issue token")
		}
		return
	}

	c.JSON(http.StatusOK, issueTokenResponse{Token: token})
}

func (h *Handler) createItem(c *ginext.Context) {
	var req createItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, err.Error())
		return
	}

	item, err := h.create.CreateItem(c.Request.Context(), mustIdentity(c), itemservice.CreateItemInput{
		Name:        req.Name,
		SKU:         req.SKU,
		Quantity:    req.Quantity,
		Location:    req.Location,
		Description: req.Description,
	})
	if err != nil {
		handleItemWriteError(c, h.log, "create item", err)
		return
	}

	c.JSON(http.StatusCreated, newItemResponse(item))
}

func (h *Handler) listItems(c *ginext.Context) {
	limit, offset, err := parseLimitOffset(c)
	if err != nil {
		writeError(c, http.StatusBadRequest, err.Error())
		return
	}

	items, err := h.list.ListItems(c.Request.Context(), itemservice.ListItemsFilter{
		Search: c.Query("search"),
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		switch {
		case errors.Is(err, itemservice.ErrInvalidLimit), errors.Is(err, itemservice.ErrInvalidOffset):
			writeError(c, http.StatusBadRequest, err.Error())
		default:
			h.log.Error("failed to list items", "error", err)
			writeError(c, http.StatusInternalServerError, "failed to list items")
		}
		return
	}

	response := itemListResponse{Items: make([]itemResponse, 0, len(items))}
	for _, item := range items {
		response.Items = append(response.Items, newItemResponse(item))
	}

	c.JSON(http.StatusOK, response)
}

func (h *Handler) getItem(c *ginext.Context) {
	itemID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid item id")
		return
	}

	item, err := h.read.GetItemByID(c.Request.Context(), itemID)
	if err != nil {
		switch {
		case errors.Is(err, itemrepo.ErrItemNotFound):
			writeError(c, http.StatusNotFound, "item not found")
		default:
			h.log.Error("failed to get item", "error", err)
			writeError(c, http.StatusInternalServerError, "failed to get item")
		}
		return
	}

	c.JSON(http.StatusOK, newItemResponse(item))
}

func (h *Handler) updateItem(c *ginext.Context) {
	itemID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid item id")
		return
	}

	var req updateItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, err.Error())
		return
	}

	item, err := h.update.UpdateItem(c.Request.Context(), mustIdentity(c), itemID, itemservice.UpdateItemInput{
		Name:        req.Name,
		SKU:         req.SKU,
		Quantity:    req.Quantity,
		Location:    req.Location,
		Description: req.Description,
	})
	if err != nil {
		handleItemWriteError(c, h.log, "update item", err)
		return
	}

	c.JSON(http.StatusOK, newItemResponse(item))
}

func (h *Handler) deleteItem(c *ginext.Context) {
	itemID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid item id")
		return
	}

	if err := h.delete.DeleteItem(c.Request.Context(), mustIdentity(c), itemID); err != nil {
		switch {
		case errors.Is(err, itemrepo.ErrItemNotFound):
			writeError(c, http.StatusNotFound, "item not found")
		case errors.Is(err, itemservice.ErrDeleteAccessDenied), errors.Is(err, itemservice.ErrMissingIdentity):
			writeError(c, http.StatusForbidden, err.Error())
		default:
			h.log.Error("failed to delete item", "error", err)
			writeError(c, http.StatusInternalServerError, "failed to delete item")
		}
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *Handler) listHistory(c *ginext.Context) {
	filter, err := buildHistoryFilter(c)
	if err != nil {
		writeError(c, http.StatusBadRequest, err.Error())
		return
	}

	history, err := h.history.ListHistory(c.Request.Context(), mustIdentity(c), filter)
	if err != nil {
		handleHistoryError(c, h.log, "list history", err)
		return
	}

	response := historyListResponse{
		History: make([]historyResponse, 0, len(history)),
	}
	for _, record := range history {
		response.History = append(response.History, newHistoryResponse(record))
	}

	c.JSON(http.StatusOK, response)
}

func (h *Handler) exportHistoryCSV(c *ginext.Context) {
	filter, err := buildHistoryFilter(c)
	if err != nil {
		writeError(c, http.StatusBadRequest, err.Error())
		return
	}

	history, err := h.history.ListHistory(c.Request.Context(), mustIdentity(c), filter)
	if err != nil {
		handleHistoryError(c, h.log, "export history", err)
		return
	}

	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", `attachment; filename="history.csv"`)

	writer := csv.NewWriter(c.Writer)
	if err := h.history.WriteCSV(writer, history); err != nil {
		h.log.Error("failed to write csv", "error", err)
		writeError(c, http.StatusInternalServerError, "failed to export history")
		return
	}
}

func buildHistoryFilter(c *ginext.Context) (historyservice.ListFilter, error) {
	limit, offset, err := parseLimitOffset(c)
	if err != nil {
		return historyservice.ListFilter{}, err
	}

	var itemID *uuid.UUID
	if rawItemID := strings.TrimSpace(c.Query("item_id")); rawItemID != "" {
		parsed, err := uuid.Parse(rawItemID)
		if err != nil {
			return historyservice.ListFilter{}, errors.New("invalid item_id")
		}
		itemID = &parsed
	}

	from, err := parseOptionalTime(c.Query("from"))
	if err != nil {
		return historyservice.ListFilter{}, errors.New("invalid from")
	}
	to, err := parseOptionalTime(c.Query("to"))
	if err != nil {
		return historyservice.ListFilter{}, errors.New("invalid to")
	}

	return historyservice.ListFilter{
		ItemID:  itemID,
		ActorID: strings.TrimSpace(c.Query("actor_id")),
		Action:  strings.TrimSpace(strings.ToLower(c.Query("action"))),
		From:    from,
		To:      to,
		Limit:   limit,
		Offset:  offset,
	}, nil
}

func parseOptionalTime(value string) (*time.Time, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}

	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, err
	}

	return &parsed, nil
}

func parseLimitOffset(c *ginext.Context) (int, int, error) {
	limit := 0
	offset := 0

	if rawLimit := c.Query("limit"); rawLimit != "" {
		value, err := strconv.Atoi(rawLimit)
		if err != nil {
			return 0, 0, errors.New("invalid limit")
		}
		limit = value
	}

	if rawOffset := c.Query("offset"); rawOffset != "" {
		value, err := strconv.Atoi(rawOffset)
		if err != nil {
			return 0, 0, errors.New("invalid offset")
		}
		offset = value
	}

	return limit, offset, nil
}

func writeError(c *ginext.Context, status int, message string) {
	c.JSON(status, errorResponse{Error: message})
}

func handleItemWriteError(c *ginext.Context, log logger.Logger, operation string, err error) {
	switch {
	case errors.Is(err, itemrepo.ErrItemNotFound):
		writeError(c, http.StatusNotFound, "item not found")
	case errors.Is(err, itemservice.ErrInvalidName),
		errors.Is(err, itemservice.ErrInvalidSKU),
		errors.Is(err, itemservice.ErrInvalidQuantity),
		errors.Is(err, itemservice.ErrInvalidLocation),
		errors.Is(err, itemservice.ErrMissingIdentity),
		errors.Is(err, itemservice.ErrWriteAccessDenied),
		errors.Is(err, itemservice.ErrDeleteAccessDenied):
		status := http.StatusBadRequest
		if errors.Is(err, itemservice.ErrWriteAccessDenied) || errors.Is(err, itemservice.ErrDeleteAccessDenied) || errors.Is(err, itemservice.ErrMissingIdentity) {
			status = http.StatusForbidden
		}
		writeError(c, status, err.Error())
	default:
		log.Error(fmt.Sprintf("failed to %s", operation), "error", err)
		writeError(c, http.StatusInternalServerError, fmt.Sprintf("failed to %s", operation))
	}
}

func handleHistoryError(c *ginext.Context, log logger.Logger, operation string, err error) {
	switch {
	case errors.Is(err, historyservice.ErrHistoryAccessDenied):
		writeError(c, http.StatusForbidden, err.Error())
	case errors.Is(err, historyservice.ErrInvalidAction),
		errors.Is(err, historyservice.ErrInvalidDateRange),
		errors.Is(err, historyservice.ErrInvalidLimit),
		errors.Is(err, historyservice.ErrInvalidOffset):
		writeError(c, http.StatusBadRequest, err.Error())
	default:
		log.Error(fmt.Sprintf("failed to %s", operation), "error", err)
		writeError(c, http.StatusInternalServerError, fmt.Sprintf("failed to %s", operation))
	}
}
