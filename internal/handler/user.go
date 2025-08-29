package handler

import (
	"api_go_ecommerce/internal/service"
	"github.com/labstack/echo/v4"
	"net/http"
)

// UserHandler maneja las peticiones HTTP relacionadas con usuarios.
type UserHandler struct {
	userService *service.UserService
}

// NewUserHandler crea una nueva instancia de UserHandler.
func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// UserRegisterRequest define la estructura para la petición de registro.
type UserRegisterRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Password  string `json:"password"`
}

// Register es el manejador para el endpoint de registro de usuarios.
func (h *UserHandler) Register(c echo.Context) error {
	var req UserRegisterRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Petición inválida")
	}

	// Aquí iría la validación de la petición (ej. campos no vacíos)

	user, err := h.userService.Register(req.FirstName, req.LastName, req.Email, req.Password)
	if err != nil {
		// En un caso real, se debería diferenciar el tipo de error.
		// Por ejemplo, si el email ya existe, devolver un 409 Conflict.
		return echo.NewHTTPError(http.StatusInternalServerError, "No se pudo registrar el usuario")
	}

	return c.JSON(http.StatusCreated, user)
}
