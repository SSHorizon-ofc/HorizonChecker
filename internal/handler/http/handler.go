package http

import (
	"embed"
	"net/http"

	"github.com/SSHorizon-ofc/HorizonChecker/internal/service"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

//go:embed assets/*
var assets embed.FS

type Handler struct {
	svc *service.HorizonService
}

func NewHandler(svc *service.HorizonService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(e *echo.Echo) {
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	e.GET("/", h.handleIndex)
	e.GET("/device", h.handleDevice)
	e.GET("/api/check/:username", h.handleCheck)
	
	e.GET("/details/:username", h.handleCheck)
}

func (h *Handler) handleIndex(c echo.Context) error {
	content, err := assets.ReadFile("assets/index.html")
	if err != nil {
		return c.String(http.StatusInternalServerError, "Error loading UI")
	}
	return c.HTML(http.StatusOK, string(content))
}

func (h *Handler) handleDevice(c echo.Context) error {
	content, err := assets.ReadFile("assets/device.html")
	if err != nil {
		return c.String(http.StatusInternalServerError, "Error loading UI")
	}
	return c.HTML(http.StatusOK, string(content))
}

func (h *Handler) handleCheck(c echo.Context) error {
	username := c.Param("username")
	if username == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "username required"})
	}

	status, err := h.svc.CheckSubscriber(c.Request().Context(), username)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "User not found or error checking status"})
	}

	return c.JSON(http.StatusOK, status)
}
