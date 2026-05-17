package handler

import (
	"net/http"

	"github.com/arjun/go-gRPC/internal/auth"
	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog"
)

type AuthHandler struct {
	jwt auth.Config
	log zerolog.Logger
}

func NewAuthHandler(jwt auth.Config, log zerolog.Logger) *AuthHandler {
	return &AuthHandler{jwt: jwt, log: log}
}

func (h *AuthHandler) Register(g *echo.Group) {
	g.POST("/login", h.Login)
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Login godoc
// POST /api/v1/auth/login
func (h *AuthHandler) Login(c echo.Context) error {
	var req loginRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	// TODO: replace with real credential check against DB
	if req.Email == "" || req.Password == "" {
		return echo.NewHTTPError(http.StatusUnprocessableEntity, "email and password are required")
	}

	// Hardcoded for demo — swap with repo.FindByEmail + bcrypt.CompareHashAndPassword
	userID := "usr_1"
	role := "admin"

	token, err := h.jwt.GenerateToken(userID, role)
	if err != nil {
		h.log.Error().Err(err).Msg("token generation failed")
		return echo.NewHTTPError(http.StatusInternalServerError, "could not generate token")
	}

	return c.JSON(http.StatusOK, echo.Map{"token": token})
}
