package meeting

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

func NewModule(appName string, mongoDB *mongo.Database, defaultBucket string) *Module {
	repo := NewRepository(mongoDB, logger.ForLayer(appName, "meeting", "repo"))
	return NewModuleWithRepo(appName, repo, defaultBucket)
}

func NewModuleWithRepo(appName string, repo Repository, defaultBucket string) *Module {
	svc := NewService(repo, defaultBucket, logger.ForLayer(appName, "meeting", "service"))
	h := NewHandler(svc, logger.ForLayer(appName, "meeting", "handler"))
	return &Module{
		repo:    repo,
		service: svc,
		handler: h,
	}
}

func (m *Module) Repo() Repository {
	return m.repo
}

func (m *Module) Register(api fiber.Router, authMw fiber.Handler) {
	RegisterRoutes(api, authMw, m.handler)
}
