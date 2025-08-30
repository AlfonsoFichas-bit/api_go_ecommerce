package storage

import (
	"api_go_ecommerce/internal/domain"
	"fmt"
	"sync"
)

// inMemoryUserStorage es una implementación en memoria de UserStorage.
type inMemoryUserStorage struct {
	users     map[string]*domain.User
	mutex     sync.RWMutex
	currentID int
}

// newInMemoryUserStorage crea una nueva instancia del almacenamiento de usuarios en memoria.
func newInMemoryUserStorage() *inMemoryUserStorage {
	return &inMemoryUserStorage{
		users:     make(map[string]*domain.User),
		currentID: 0,
	}
}

// Create guarda un nuevo usuario en el almacenamiento.
func (s *inMemoryUserStorage) Create(user *domain.User) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// Verificar si el email ya existe
	for _, existingUser := range s.users {
		if existingUser.Email == user.Email {
			return fmt.Errorf("el email '%s' ya está en uso", user.Email)
		}
	}

	// Generar un nuevo ID
	s.currentID++
	user.ID = fmt.Sprintf("%d", s.currentID)

	s.users[user.ID] = user
	return nil
}
