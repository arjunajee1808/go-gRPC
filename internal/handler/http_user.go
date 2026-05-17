package handler

import (
	"net/http"
	"strconv"

	"github.com/arjun/go-gRPC/internal/auth"
	"github.com/arjun/go-gRPC/pb"
	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog"
)

// UserHTTPHandler exposes the gRPC UserService over REST via Echo.
type UserHTTPHandler struct {
	client pb.UserServiceClient
	log    zerolog.Logger
}

func NewUserHTTPHandler(client pb.UserServiceClient, log zerolog.Logger) *UserHTTPHandler {
	return &UserHTTPHandler{client: client, log: log}
}

// Register mounts all user routes onto the given Echo group.
// The group should already have the JWT middleware applied.
func (h *UserHTTPHandler) Register(g *echo.Group) {
	g.GET("/:id", h.GetUser)
	g.GET("", h.ListUsers)
	g.POST("", h.CreateUser, auth.RequireRole("admin"))
}

// GetUser godoc
// GET /api/v1/users/:id
func (h *UserHTTPHandler) GetUser(c echo.Context) error {
	id := c.Param("id")

	resp, err := h.client.GetUser(c.Request().Context(), &pb.GetUserRequest{Id: id})
	if err != nil {
		h.log.Error().Err(err).Str("user_id", id).Msg("GetUser failed")
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, resp.User)
}

// ListUsers godoc
// GET /api/v1/users?page=1&page_size=20
func (h *UserHTTPHandler) ListUsers(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	if page < 1 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))
	if pageSize < 1 {
		pageSize = 20
	}

	resp, err := h.client.ListUsers(c.Request().Context(), &pb.ListUsersRequest{
		Page:     int32(page),
		PageSize: int32(pageSize),
	})
	if err != nil {
		h.log.Error().Err(err).Msg("ListUsers failed")
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusOK, echo.Map{"users": resp.Users, "total": resp.Total})
}

// CreateUser godoc
// POST /api/v1/users  (admin only)
func (h *UserHTTPHandler) CreateUser(c echo.Context) error {
	var req pb.CreateUserRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}
	if req.Name == "" || req.Email == "" {
		return echo.NewHTTPError(http.StatusUnprocessableEntity, "name and email are required")
	}
	if req.Role == "" {
		req.Role = "viewer"
	}

	resp, err := h.client.CreateUser(c.Request().Context(), &req)
	if err != nil {
		h.log.Error().Err(err).Msg("CreateUser failed")
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.JSON(http.StatusCreated, resp.User)
}
