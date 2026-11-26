package app

import (
	"context"
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	fiberlogger "github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"rtc-log-analyzer/internal/app/modules/analysis"
	"rtc-log-analyzer/internal/app/modules/auth"
	"rtc-log-analyzer/internal/app/modules/health"
	"rtc-log-analyzer/internal/app/modules/meeting"
	"rtc-log-analyzer/internal/app/modules/user"
	"rtc-log-analyzer/internal/config"
	"rtc-log-analyzer/internal/db"
	"rtc-log-analyzer/internal/middlewares"
	"rtc-log-analyzer/pkg/logger"
	"rtc-log-analyzer/pkg/response"
)

// Modules groups all feature modules aggregated into the Fiber application.
type Modules struct {
	Health   *health.Module
	Auth     *auth.Module
	User     *user.Module
	Meeting  *meeting.Module
	Analysis *analysis.Module
}

// App represents the composed Fiber server and background worker lifecycle.
type App struct {
	Fiber   *fiber.App
	Modules Modules
	log     *slog.Logger
}

// New builds the Fiber v3 server, attaches global middlewares, initializes all modules, and registers routes.
func New(cfg *config.Config, dbMgr *db.Manager) *App {
	appName := logger.DefaultAppName
	meetingMod := meeting.NewModule(appName, dbMgr.Mongo, cfg.S3BucketName)

	mods := Modules{
		Health:   health.NewModule(appName),
		Auth:     auth.NewModule(appName, dbMgr.Mongo, cfg.JWTSecret, cfg.JWTTTL),
		User:     user.NewModule(appName, dbMgr.Mongo),
		Meeting:  meetingMod,
		Analysis: analysis.NewModule(appName, dbMgr, meetingMod.Repo(), cfg),
	}

	return NewWithModules(cfg, mods)
}

// NewWithModules allows wiring custom/mocked module instances for testing.
func NewWithModules(cfg *config.Config, mods Modules) *App {
	appName := logger.DefaultAppName
	appLog := logger.ForLayer(appName, "app", "bootstrap")

	fiberApp := fiber.New(fiber.Config{
		AppName:      appName,
		Immutable:    true,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
		ErrorHandler: func(c fiber.Ctx, err error) error {
			return response.HandleError(c, err)
		},
	})

	fiberApp.Use(recover.New())
	fiberApp.Use(fiberlogger.New())
	fiberApp.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization"},
	}))

	api := fiberApp.Group("/api/v1")
	authMw := middlewares.RequireAuth(
		mods.Auth.TokenValidator(),
		logger.ForLayer(appName, "middlewares", "auth"),
	)

	mods.Health.Register(api)
	mods.Auth.Register(api, authMw)
	mods.User.Register(api, authMw)
	mods.Meeting.Register(api, authMw)
	mods.Analysis.Register(api, authMw)

	return &App{
		Fiber:   fiberApp,
		Modules: mods,
		log:     appLog,
	}
}

func (a *App) StartWorkers(ctx context.Context) {
	if a.Modules.Analysis != nil {
		a.Modules.Analysis.StartWorkers(ctx)
	}
}

func (a *App) Listen(addr string, production bool) error {
	a.log.Info("starting Fiber HTTP server", "addr", addr)
	return a.Fiber.Listen(addr, fiber.ListenConfig{
		DisableStartupMessage: production,
	})
}

func (a *App) Shutdown(ctx context.Context) error {
	a.log.Info("shutting down HTTP server and worker pool")
	err := a.Fiber.ShutdownWithContext(ctx)
	if a.Modules.Analysis != nil {
		a.Modules.Analysis.StopWorkers()
	}
	return err
}
