package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"rtc-log-analyzer/internal/app"
	"rtc-log-analyzer/internal/app/modules/analysis"
	"rtc-log-analyzer/internal/app/modules/auth"
	"rtc-log-analyzer/internal/app/modules/health"
	"rtc-log-analyzer/internal/app/modules/meeting"
	"rtc-log-analyzer/internal/app/modules/user"
	"rtc-log-analyzer/internal/config"
	"rtc-log-analyzer/internal/model"
	"rtc-log-analyzer/pkg/logger"
)

type memUserRepo struct {
	mu    sync.Mutex
	users map[string]*model.User
}

func newMemUserRepo() *memUserRepo {
	return &memUserRepo{users: make(map[string]*model.User)}
}

func (r *memUserRepo) CreateUser(_ context.Context, u *model.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.users {
		if existing.Email == u.Email {
			return model.ErrConflict
		}
	}
	if u.ID == "" {
		u.ID = "user-1"
	}
	cp := *u
	r.users[u.ID] = &cp
	return nil
}
func (r *memUserRepo) FindByID(_ context.Context, id string) (*model.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.users[id]
	if !ok {
		return nil, model.ErrNotFound
	}
	cp := *u
	return &cp, nil
}
func (r *memUserRepo) FindByEmail(_ context.Context, email string) (*model.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, u := range r.users {
		if u.Email == email {
			cp := *u
			return &cp, nil
		}
	}
	return nil, model.ErrNotFound
}
func (r *memUserRepo) List(context.Context, int64, int64) ([]model.User, int64, error) {
	return nil, 0, nil
}
func (r *memUserRepo) Update(context.Context, *model.User) error { return nil }
func (r *memUserRepo) Delete(context.Context, string) error       { return nil }

type stubDispatcher struct {
	queuedMeeting string
}

func (d *stubDispatcher) Start(context.Context) {}
func (d *stubDispatcher) StopWait()             {}
func (d *stubDispatcher) EnqueueLogFile(context.Context, string, bool) error {
	return nil
}
func (d *stubDispatcher) EnqueueMeeting(_ context.Context, meetingID string, _ bool) error {
	d.queuedMeeting = meetingID
	return nil
}

func TestApp_AuthFlowAndModuleWiring(t *testing.T) {
	userRepo := newMemUserRepo()
	disp := &stubDispatcher{}

	authMod := auth.NewModuleWithRepo(logger.DefaultAppName, userRepo, "test-secret", time.Hour)
	userMod := user.NewModuleWithRepo(logger.DefaultAppName, userRepo)
	meetingMod := meeting.NewModuleWithRepo(logger.DefaultAppName, nil, "rtc-logs")
	analysisMod := analysis.NewModuleWithDispatcher(logger.DefaultAppName, nil, disp)

	application := app.NewWithModules(&config.Config{}, app.Modules{
		Health:   health.NewModule(logger.DefaultAppName),
		Auth:     authMod,
		User:     userMod,
		Meeting:  meetingMod,
		Analysis: analysisMod,
	})

	// 1. Health check
	resp, err := application.Fiber.Test(httptest.NewRequest(http.MethodGet, "/api/v1/health", nil))
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on health, got status=%d err=%v", resp.StatusCode, err)
	}

	// 2. Register user
	regBody := []byte(`{"email":"alice@example.com","fullName":"Alice","password":"password123"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(regBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err = application.Fiber.Test(req)
	if err != nil || resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 on register, got status=%d err=%v", resp.StatusCode, err)
	}

	// 3. Login & obtain JWT
	loginBody := []byte(`{"email":"alice@example.com","password":"password123"}`)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(loginBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err = application.Fiber.Test(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on login, got status=%d err=%v", resp.StatusCode, err)
	}

	var loginResp struct {
		Data struct {
			AccessToken string `json:"accessToken"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&loginResp); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	if loginResp.Data.AccessToken == "" {
		t.Fatalf("expected non-empty accessToken")
	}

	// 4. Protected route without token -> 401
	resp, _ = application.Fiber.Test(httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil))
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", resp.StatusCode)
	}

	// 5. Protected route with valid JWT -> 200
	req = httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+loginResp.Data.AccessToken)
	resp, err = application.Fiber.Test(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on /auth/me, got status=%d err=%v", resp.StatusCode, err)
	}

	// 6. Trigger analyze -> 202 Accepted & delegates to dispatcher
	req = httptest.NewRequest(http.MethodPost, "/api/v1/meetings/meet-99/analyze", bytes.NewReader([]byte(`{}`)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+loginResp.Data.AccessToken)
	resp, err = application.Fiber.Test(req)
	if err != nil || resp.StatusCode != http.StatusAccepted {
		t.Fatalf("expected 202 on analyze, got status=%d err=%v", resp.StatusCode, err)
	}
	if disp.queuedMeeting != "meet-99" {
		t.Errorf("expected dispatcher queued meet-99, got %q", disp.queuedMeeting)
	}
}
