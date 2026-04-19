package http

import (
	"net/http"
	"strings"

	"github.com/ustithegod/warehouse-control/internal/domain"
	authservice "github.com/ustithegod/warehouse-control/internal/service/auth"
	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/logger"
)

const identityContextKey = "identity"

func requestIDMiddleware() ginext.HandlerFunc {
	return func(c *ginext.Context) {
		requestID := logger.GenerateRequestID()
		ctx := logger.SetRequestID(c.Request.Context(), requestID)
		c.Request = c.Request.WithContext(ctx)
		c.Writer.Header().Set("X-Request-ID", requestID)
		c.Next()
	}
}

func (h *Handler) authMiddleware() ginext.HandlerFunc {
	return func(c *ginext.Context) {
		header := strings.TrimSpace(c.GetHeader("Authorization"))
		if header == "" {
			writeError(c, http.StatusUnauthorized, "missing authorization header")
			c.Abort()
			return
		}

		token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		if token == "" || token == header {
			writeError(c, http.StatusUnauthorized, "invalid authorization header")
			c.Abort()
			return
		}

		identity, err := h.auth.ParseToken(token)
		if err != nil {
			if err == authservice.ErrInvalidToken {
				writeError(c, http.StatusUnauthorized, err.Error())
				c.Abort()
				return
			}

			h.log.Error("failed to parse token", "error", err)
			writeError(c, http.StatusUnauthorized, "invalid token")
			c.Abort()
			return
		}

		c.Set(identityContextKey, identity)
		c.Next()
	}
}

func requireRoles(roles ...domain.Role) ginext.HandlerFunc {
	allowed := make(map[domain.Role]struct{}, len(roles))
	for _, role := range roles {
		allowed[role] = struct{}{}
	}

	return func(c *ginext.Context) {
		identity := mustIdentity(c)
		if _, ok := allowed[identity.Role]; !ok {
			writeError(c, http.StatusForbidden, "forbidden")
			c.Abort()
			return
		}

		c.Next()
	}
}

func mustIdentity(c *ginext.Context) domain.Identity {
	raw, _ := c.Get(identityContextKey)
	identity, _ := raw.(domain.Identity)
	return identity
}

func corsMiddleware() ginext.HandlerFunc {
	return func(c *ginext.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
