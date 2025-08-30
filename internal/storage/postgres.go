package storage

import (
	"api_go_ecommerce/internal/domain"
	"database/sql"
	"fmt"
	_ "github.com/lib/pq" // PostgreSQL driver
)

// pgUserStorage es una implementación de UserStorage para PostgreSQL.
type pgUserStorage struct {
	db *sql.DB
}

// NewPostgresUserStorage crea una nueva instancia de pgUserStorage.
func NewPostgresUserStorage(db *sql.DB) UserStorage {
	return &pgUserStorage{db: db}
}

// Create guarda un nuevo usuario en la base de datos PostgreSQL.
func (s *pgUserStorage) Create(user *domain.User) error {
	// Verificar si el email ya existe
	var exists bool
	err := s.db.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)", user.Email).Scan(&exists)
	if err != nil {
		return fmt.Errorf("error al verificar email existente: %w", err)
	}
	if exists {
		return fmt.Errorf("el email '%s' ya está en uso", user.Email)
	}

	// Insertar el nuevo usuario
	query := `INSERT INTO users (id, first_name, last_name, email, password, created_at, updated_at)
              VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err = s.db.Exec(query, user.ID, user.FirstName, user.LastName, user.Email, user.Password, user.CreatedAt, user.UpdatedAt)
	if err != nil {
		return fmt.Errorf("error al insertar usuario: %w", err)
	}
	return nil
}
