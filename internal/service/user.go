package service

import (
	"api_go_ecommerce/internal/domain"
	"api_go_ecommerce/internal/storage"
	"golang.org/x/crypto/bcrypt"
	"time"
)

// UserService contiene la lógica de negocio para los usuarios.
type UserService struct {
	userStorage storage.UserStorage
}

// NewUserService crea una nueva instancia de UserService.
func NewUserService(userStorage storage.UserStorage) *UserService {
	return &UserService{
		userStorage: userStorage,
	}
}

// Register maneja la creación de un nuevo usuario.
func (s *UserService) Register(firstName, lastName, email, password string) (*domain.User, error) {
	// Aquí iría la validación de datos (por ejemplo, email válido, contraseña segura, etc.)

	// Hashear la contraseña
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Crear el objeto de dominio
	user := &domain.User{
		FirstName: firstName,
		LastName:  lastName,
		Email:     email,
		Password:  string(hashedPassword),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Guardar el usuario en el almacenamiento
	err = s.userStorage.Create(user)
	if err != nil {
		return nil, err
	}

	return user, nil
}
