package storage

import "api_go_ecommerce/internal/domain"

// UserStorage define los métodos para interactuar con el almacenamiento de usuarios.
type UserStorage interface {
	Create(user *domain.User) error
}

// Storage agrupa todas las interfaces de almacenamiento.
type Storage struct {
	User UserStorage
}

// NewMemoryStorage inicializa y devuelve un nuevo almacenamiento en memoria.
// (La implementación estará en memory.go, pero la declaramos aquí para visibilidad)
func NewMemoryStorage() *Storage {
	return &Storage{
		User: newInMemoryUserStorage(),
	}
}
