package service

import (
	"auth-service/config"
	"auth-service/internal/model"
	"auth-service/internal/storage"
	"errors"
	"log/slog"
	"strconv"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// BrokerInterface defines the methods for a message broker
type BrokerInterface interface {
	Publish(exchange, routingKey string, body []byte, persistent bool) error
	Close() error
}

var (
	idMutex sync.Mutex
	nextId  int = 1
)

type AuthService struct {
	userStorage *storage.UserStorage
	jwtService  *JWTService
	rmq         BrokerInterface
	cfg         *config.Config
}

func NewAuthService(userStorage *storage.UserStorage, jwtService *JWTService, rmq BrokerInterface, cfg *config.Config) *AuthService {
	return &AuthService{
		userStorage: userStorage,
		jwtService:  jwtService,
		rmq:         rmq,
		cfg:         cfg,
	}
}

func (a *AuthService) RegisterUser(u *model.User) (*model.UserRegisterResponse, error) {
	idMutex.Lock()
	u.ID = strconv.Itoa(nextId)
	nextId++
	idMutex.Unlock()

	u.CreatedAt = time.Now()
	u.UpdatedAt = time.Now()

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		slog.Error("auth_service: failed to hash password", "error", err, "email", u.Email)
		return nil, errors.New("failed to hash password")
	}
	u.Password = string(hashedPassword)

	u, err = a.userStorage.SaveUser(u)
	if err != nil {
		slog.Error("auth_service: failed to save user", "error", err, "email", u.Email)
		return nil, err
	}

	token, err := a.jwtService.GenerateJWT(u.ID)
	if err != nil {
		slog.Error("auth_service: failed to generate JWT token", "error", err, "user_id", u.ID)
		return nil, err
	}

	userResponse := &model.User{
		ID:        u.ID,
		Email:     u.Email,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}

	slog.Debug("auth_service: publishing user registration event", "email", u.Email, "user_id", u.ID)
	if err := a.rmq.Publish("notifications", "user.registered", []byte(u.Email), true); err != nil {
		slog.Error("auth_service: failed to publish registration event", "error", err, "email", u.Email, "user_id", u.ID)
	}

	return &model.UserRegisterResponse{User: userResponse, Token: token}, nil
}

func (a *AuthService) LoginUser(u *model.User) (*model.UserLoginResponse, error) {
	storedUser, err := a.userStorage.GetUserByEmail(u.Email)
	if err != nil {
		slog.Warn("auth_service: user not found during login", "email", u.Email)
		return nil, errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(storedUser.Password), []byte(u.Password)); err != nil {
		slog.Warn("auth_service: password verification failed", "email", u.Email, "user_id", storedUser.ID)
		return nil, errors.New("invalid credentials")
	}

	token, err := a.jwtService.GenerateJWT(storedUser.ID)
	if err != nil {
		slog.Error("auth_service: failed to generate JWT token on login", "error", err, "user_id", storedUser.ID)
		return nil, err
	}

	userResponse := &model.User{
		ID:        storedUser.ID,
		Email:     storedUser.Email,
		CreatedAt: storedUser.CreatedAt,
		UpdatedAt: storedUser.UpdatedAt,
	}

	return &model.UserLoginResponse{User: userResponse, Token: token}, nil
}
