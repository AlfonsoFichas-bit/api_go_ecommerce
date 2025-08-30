package storage

import (
	"api_go_ecommerce/internal/domain"
	"database/sql"
)

// UserStorage define los métodos para interactuar con el almacenamiento de usuarios.
type UserStorage interface {
	Create(user *domain.User) error
}

// Storage agrupa todas las interfaces de almacenamiento.
type Storage struct {
	User UserStorage
}

// NewMemoryStorage inicializa y devuelve un nuevo almacenamiento en memoria.
func NewMemoryStorage() *Storage {
	return &Storage{
		User: newInMemoryUserStorage(),
	}
}

// NewPostgresStorage inicializa y devuelve un nuevo almacenamiento de PostgreSQL.
func NewPostgresStorage(db *sql.DB) *Storage {
	return &Storage{
		User: NewPostgresUserStorage(db),
	}
}
