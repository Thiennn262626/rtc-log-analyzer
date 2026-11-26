package middlewares

import (
	"log/slog"
	"strings"

	"github.com/gofiber/fiber/v3"
	"rtc-log-analyzer/pkg/response"
)

type localKey string

const (
	keyUserID localKey = "auth_user_id"
	keyEmail  localKey = "auth_email"
	keyRole   localKey = "auth_role"
)

// TokenIdentity holds authenticated claims extracted by a TokenValidator.
type TokenIdentity struct {
	UserID string
	Email  string
	Role   string
}

// TokenValidator abstracts token verification so middlewares stay decoupled from the auth module implementation.
type TokenValidator interface {
	ValidateToken(tokenStr string) (*TokenIdentity, error)
}

// RequireAuth validates the Bearer JWT token and injects identity locals into Fiber ctx.
func RequireAuth(validator TokenValidator, log *slog.Logger) fiber.Handler {
	return func(c fiber.Ctx) error {
		header := c.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			return response.Fail(c, fiber.StatusUnauthorized, "missing or invalid Authorization header")
		}
		tokenStr := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		identity, err := validator.ValidateToken(tokenStr)
		if err != nil {
			log.Warn("token validation failed", "error", err)
			return response.HandleError(c, err)
		}

		c.Locals(keyUserID, identity.UserID)
		c.Locals(keyEmail, identity.Email)
		c.Locals(keyRole, identity.Role)
		return c.Next()
	}
}

// RequireRoles restricts access to users holding one of the permitted roles.
func RequireRoles(roles ...string) fiber.Handler {
	allowed := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		allowed[r] = struct{}{}
	}
	return func(c fiber.Ctx) error {
		role := GetUserRole(c)
		if _, ok := allowed[role]; !ok {
			return response.Fail(c, fiber.StatusForbidden, "insufficient permissions")
		}
		return c.Next()
	}
}

func GetUserID(c fiber.Ctx) string {
	val, _ := c.Locals(keyUserID).(string)
	return val
}

func GetUserRole(c fiber.Ctx) string {
	val, _ := c.Locals(keyRole).(string)
	return val
}
