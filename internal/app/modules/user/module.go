package user

import (
	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"rtc-log-analyzer/pkg/logger"
)

type Module struct {
	repo    Repository
	service Service
	handler *Handler
}

func NewModule(appName string, mongoDB *mongo.Database) *Module {
	repo := NewRepository(mongoDB, logger.ForLayer(appName, "user", "repo"))
	return NewModuleWithRepo(appName, repo)
}

func NewModuleWithRepo(appName string, repo Repository) *Module {
	svc := NewService(repo, logger.ForLayer(appName, "user", "service"))
	h := NewHandler(svc, logger.ForLayer(appName, "user", "handler"))
	return &Module{
		repo:    repo,
		service: svc,
		handler: h,
	}
}

func (m *Module) Register(api fiber.Router, authMw fiber.Handler) {
	RegisterRoutes(api, authMw, m.handler)
}
