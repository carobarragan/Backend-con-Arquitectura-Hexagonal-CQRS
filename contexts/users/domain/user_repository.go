package domain

// UserRepository es un PUERTO (interface) en arquitectura hexagonal
// Define que operaciones necesita el dominio, no cómo se implementan
type UserRepository interface {
	Save(user *User) (*User, error)
	FindByEmail(tenantID, email string) (*User, error)
	ExistsByEmail(tenantID, email string) (bool, error)
	FindByID(tenantID string, id int) (*User, error)
}