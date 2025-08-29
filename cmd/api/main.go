package main

import (
	"api_go_ecommerce/internal/config"
	"api_go_ecommerce/internal/handler"
	"api_go_ecommerce/internal/service"
	"api_go_ecommerce/internal/storage"
	"fmt"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"log"
)

func main() {
	// --- Cargar Configuración ---
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Error al cargar la configuración: %v", err)
	}

	// --- Dependencias ---
	// Usamos el almacenamiento en memoria por ahora
	memStorage := storage.NewMemoryStorage()
	userService := service.NewUserService(memStorage.User)
	userHandler := handler.NewUserHandler(userService)

	// --- Instancia de Echo ---
	e := echo.New()

	// --- Middleware ---
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// --- Rutas ---
	apiV1 := e.Group("/api/v1")
	{
		apiV1.POST("/users/register", userHandler.Register)
	}


	// --- Iniciar Servidor ---
	address := fmt.Sprintf(":%s", cfg.Server.Port)
	e.Logger.Infof("Iniciando servidor en %s", address)
	e.Logger.Fatal(e.Start(address))
}
