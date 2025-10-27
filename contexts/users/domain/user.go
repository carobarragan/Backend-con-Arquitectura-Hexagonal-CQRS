package domain

import (
	"errors"
	"regexp"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// User representacion del usuario
type User struct {
	ID           int
	TenantID     string
	Name         string
	Email        string
	PasswordHash string
	DisplayName  string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// NewUser crea un nuevo usuario con validaciones
func NewUser(tenantID, name, email, password string) (*User, error) {
	if tenantID == "" {
		return nil, errors.New("tenant_id es requerido")
	}
	if name == "" {
		return nil, errors.New("name es requerido")
	}
	if email == "" {
		return nil, errors.New("email es requerido")
	}
	if password == "" {
		return nil, errors.New("password es requerido")
	}

	// Validar email
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(email) {
		return nil, errors.New("email inválido")
	}

	// Validar contraseña
	if len(password) < 8 {
		return nil, errors.New("contraseña debe tener al menos 8 caracteres")
	}

	// Hash password no se guarda la contraseña 
	passwordHash, err := hashPassword(password)
	if err != nil {
		return nil, err
	}

	// Creacion del nuevo usuario 
	now := time.Now()
	return &User{
		TenantID:     tenantID,
		Name:         name,
		Email:        email,
		PasswordHash: passwordHash,
		CreatedAt:    now,
		UpdatedAt:    now,
	}, nil
}

// Funcion hash password 
// utilizacion de bcrypt (algoritmo de hashing)
func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", errors.New("error al hashear contraseña")
	}
	// convertimos a string para guardar en la BD 
	return string(bytes), nil
}