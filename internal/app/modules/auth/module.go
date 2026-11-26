package auth

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"rtc-log-analyzer/internal/middlewares"
	"rtc-log-analyzer/pkg/logger"
)

type Module struct {
	repo    Repository
	service Service
	handler *Handler
}

func NewModule(appName string, mongoDB *mongo.Database, jwtSecret string, jwtTTL time.Duration) *Module {
	repo := NewRepository(mongoDB, logger.ForLayer(appName, "auth", "repo"))
	return NewModuleWithRepo(appName, repo, jwtSecret, jwtTTL)
}

func NewModuleWithRepo(appName string, repo Repository, jwtSecret string, jwtTTL time.Duration) *Module {
	svc := NewService(repo, jwtSecret, jwtTTL, logger.ForLayer(appName, "auth", "service"))
	h := NewHandler(svc, logger.ForLayer(appName, "auth", "handler"))
	return &Module{
		repo:    repo,
		service: svc,
		handler: h,
	}
}

func (m *Module) TokenValidator() middlewares.TokenValidator {
	return m.service
}

func (m *Module) Register(api fiber.Router, authMw fiber.Handler) {
	RegisterRoutes(api, authMw, m.handler)
}
