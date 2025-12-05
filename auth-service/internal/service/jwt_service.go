package service

import (
	"auth-service/config"
	"auth-service/internal/model"
	"log/slog"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTService struct {
	cfg *config.Config
}

func NewJWTService(cfg *config.Config) *JWTService {
	if cfg.JWT.SecretKey == "" {
		slog.Error("JWT secret key is null! Set it in config/config.yaml")
	}

	return &JWTService{
		cfg: cfg,
	}
}

func (js *JWTService) GenerateJWT(userID string) (string, error) {
	expirationTime := time.Now().Add(time.Hour * 24)
	slog.Debug("jwt_service: creating claims", "user_id", userID, "expires_at", expirationTime)

	claims := &model.Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	slog.Debug("jwt_service: signing token", "user_id", userID)

	tokenString, err := token.SignedString([]byte(js.cfg.JWT.SecretKey))
	if err != nil {
		slog.Error("jwt_service: failed to sign token", "error", err, "user_id", userID)
		return "", err
	}
	slog.Debug("jwt_service: token generated successfully", "user_id", userID)

	return tokenString, nil
}
