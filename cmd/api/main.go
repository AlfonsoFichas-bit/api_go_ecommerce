package main

import (
	"api_go_ecommerce/internal/config"
	"api_go_ecommerce/internal/handler"
	"api_go_ecommerce/internal/service"
	"api_go_ecommerce/internal/storage"
	"database/sql"
	"fmt"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	_ "github.com/lib/pq" // PostgreSQL driver
	"log"
)

func main() {
	// --- Cargar Configuración ---
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Error al cargar la configuración: %v", err)
	}

	// --- Conexión a PostgreSQL ---
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Database.Host, cfg.Database.Port, cfg.Database.User, cfg.Database.Password, cfg.Database.DBName, cfg.Database.SSLMode)
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("Error al conectar a la base de datos: %v", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("Error al cerrar la conexión a la base de datos: %v", err)
		}
	}()

	err = db.Ping()
	if err != nil {
		log.Fatalf("Error al hacer ping a la base de datos: %v", err)
	}
	log.Println("Conexión a PostgreSQL exitosa!")

	// --- Dependencias ---
	pgStorage := storage.NewPostgresStorage(db)
	userService := service.NewUserService(pgStorage.User)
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
