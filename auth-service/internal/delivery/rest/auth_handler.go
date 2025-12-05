package rest

import (
	"auth-service/internal/model"
	"auth-service/internal/service"
	"auth-service/pkg/response"
	"log/slog"

	"github.com/labstack/echo/v4"
)

type AuthHandler struct {
	AuthService *service.AuthService
}

func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{AuthService: svc}
}

func (a *AuthHandler) Register(ctx echo.Context) error {
	var req model.UserRegisterRequest
	if err := ctx.Bind(&req); err != nil {
		slog.Error("register: invalid request payload", "error", err, "email", req.Email)
		return ctx.JSON(400, echo.Map{
			"error": "Invalid request payload: " + err.Error(),
		})
	}

	slog.Info("register: request received", "email", req.Email)

	registerResponse, err := a.AuthService.RegisterUser(&model.User{
		Email:    req.Email,
		Password: req.Password,
	})

	if err != nil {
		slog.Error("register: failed to register user", "error", err, "email", req.Email)
		return ctx.JSON(500, echo.Map{
			"error": "Failed to register user",
		})
	}

	slog.Info("register: user registered successfully", "user_id", registerResponse.User.ID, "email", req.Email)
	return ctx.JSON(201, response.Success{
		Data: registerResponse,
	})
}

func (a *AuthHandler) Login(ctx echo.Context) error {
	var req model.UserLoginRequest
	if err := ctx.Bind(&req); err != nil {
		slog.Error("login: invalid request payload", "error", err, "email", req.Email)
		return ctx.JSON(400, echo.Map{
			"error": "Invalid request payload: " + err.Error(),
		})
	}

	slog.Info("login: request received", "email", req.Email)

	loginResponse, err := a.AuthService.LoginUser(&model.User{
		Email:    req.Email,
		Password: req.Password,
	})

	if err != nil {
		slog.Warn("login: invalid credentials", "email", req.Email, "error", err)
		return ctx.JSON(401, echo.Map{
			"error": "Invalid email or password",
		})
	}

	slog.Info("login: user authenticated successfully", "user_id", loginResponse.User.ID, "email", req.Email)
	return ctx.JSON(200, response.Success{
		Data: loginResponse,
	})
}
