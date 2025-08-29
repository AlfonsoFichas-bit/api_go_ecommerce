# API de E-commerce en Go

Esta es una API RESTful para una plataforma de e-commerce construida con Go y el framework [Echo](https://echo.labstack.com/).

## Primeros Pasos

### Prerrequisitos

- Go (versión 1.21 o superior)

### Instalación

1. Clona el repositorio:
   ```sh
   git clone https://github.com/AlfonsoFichas-bit/api_go_ecommerce.git
   ```
2. Navega al directorio del proyecto:
   ```sh
   cd api_go_ecommerce
   ```
3. Instala las dependencias:
   ```sh
   go mod tidy
   ```
4. Ejecuta la aplicación:
   ```sh
   go run cmd/api/main.go
   ```

## Endpoints de la API

- `GET /products`
- `GET /products/{id}`
- ...

## Estructura del Proyecto

El proyecto sigue una estructura estándar para aplicaciones escalables en Go:

```
.
├── cmd/api/          # Punto de entrada principal de la aplicación
├── configs/          # Archivos de configuración
├── internal/
│   ├── domain/       # Modelos de dominio principales
│   ├── handler/      # Manejadores de peticiones HTTP
│   ├── service/      # Lógica de negocio
│   └── storage/      # Lógica de almacenamiento y recuperación de datos
├── pkg/              # Librerías públicas (si las hay)
├── .gitignore        # Archivo para ignorar en Git
├── go.mod            # Archivo de módulos de Go
├── go.sum            # Checksums de los módulos de Go
└── README.md         # README del proyecto
```