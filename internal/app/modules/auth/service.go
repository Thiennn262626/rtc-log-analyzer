package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"rtc-log-analyzer/internal/middlewares"
	"rtc-log-analyzer/internal/model"
)

type jwtClaims struct {
	UserID string `json:"userId"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

type Service interface {
	Register(ctx context.Context, req RegisterRequest) (UserDTO, error)
	Login(ctx context.Context, req LoginRequest) (AuthResponse, error)
	GetMe(ctx context.Context, userID string) (UserDTO, error)
	ValidateToken(tokenStr string) (*middlewares.TokenIdentity, error)
}

type service struct {
	repo      Repository
	jwtSecret []byte
	jwtTTL    time.Duration
	log       *slog.Logger
}

func NewService(repo Repository, jwtSecret string, jwtTTL time.Duration, log *slog.Logger) Service {
	return &service{
		repo:      repo,
		jwtSecret: []byte(jwtSecret),
		jwtTTL:    jwtTTL,
		log:       log,
	}
}

func (s *service) Register(ctx context.Context, req RegisterRequest) (UserDTO, error) {
	email := strings.TrimSpace(strings.ToLower(req.Email))
	fullName := strings.TrimSpace(req.FullName)
	if email == "" || len(req.Password) < 6 || fullName == "" {
		return UserDTO{}, fmt.Errorf("%w: email, fullName and password (>=6 chars) are required", model.ErrBadRequest)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return UserDTO{}, fmt.Errorf("hash password: %w", err)
	}

	user := &model.User{
		Email:        email,
		FullName:     fullName,
		PasswordHash: string(hash),
		Role:         model.RoleMember,
		IsActive:     true,
	}
	if err := s.repo.CreateUser(ctx, user); err != nil {
		return UserDTO{}, err
	}

	s.log.Info("user registered", "userId", user.ID, "email", user.Email)
	return ToUserDTO(user), nil
}

func (s *service) Login(ctx context.Context, req LoginRequest) (AuthResponse, error) {
	email := strings.TrimSpace(strings.ToLower(req.Email))
	user, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return AuthResponse{}, fmt.Errorf("%w: invalid email or password", model.ErrUnauthorized)
		}
		return AuthResponse{}, err
	}
	if !user.IsActive {
		return AuthResponse{}, fmt.Errorf("%w: account is disabled", model.ErrForbidden)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return AuthResponse{}, fmt.Errorf("%w: invalid email or password", model.ErrUnauthorized)
	}

	now := time.Now().UTC()
	claims := jwtClaims{
		UserID: user.ID,
		Email:  user.Email,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.ID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.jwtTTL)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return AuthResponse{}, fmt.Errorf("sign jwt: %w", err)
	}

	s.log.Info("user logged in", "userId", user.ID)
	return AuthResponse{
		AccessToken: signed,
		TokenType:   "Bearer",
		User:        ToUserDTO(user),
	}, nil
}

func (s *service) GetMe(ctx context.Context, userID string) (UserDTO, error) {
	user, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		return UserDTO{}, err
	}
	return ToUserDTO(user), nil
}

func (s *service) ValidateToken(tokenStr string) (*middlewares.TokenIdentity, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &jwtClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return s.jwtSecret, nil
	})
	if err != nil {
		return nil, fmt.Errorf("%w: invalid token", model.ErrUnauthorized)
	}
	claims, ok := token.Claims.(*jwtClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("%w: invalid token claims", model.ErrUnauthorized)
	}
	return &middlewares.TokenIdentity{
		UserID: claims.UserID,
		Email:  claims.Email,
		Role:   claims.Role,
	}, nil
}
