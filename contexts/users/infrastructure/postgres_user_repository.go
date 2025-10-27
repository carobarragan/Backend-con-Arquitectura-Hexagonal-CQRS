package infrastructure

import (
	"backend-hexagonal-cqrs/contexts/users/domain"
	"database/sql"
)

// PostgresUserRepository implementa UserRepository usando PostgreSQL.
type PostgresUserRepository struct {
	db *sql.DB // Conexion a la base de datos
}

// NewPostgresUserRepository crea una nueva instancia del repositorio.
func NewPostgresUserRepository(db *sql.DB) *PostgresUserRepository {
	return &PostgresUserRepository{db: db}
}

// Save guarda un usuario en la base de datos.
func (r *PostgresUserRepository) Save(user *domain.User) (*domain.User, error) {
	query := `
		INSERT INTO users (tenant_id, name, email, password_hash, display_name, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`
	
	err := r.db.QueryRow(
		query,
		user.TenantID,
		user.Name,
		user.Email,
		user.PasswordHash,
		user.DisplayName,
		user.CreatedAt,
		user.UpdatedAt,
	).Scan(&user.ID)
	
	if err != nil {
		return nil, err
	}
	
	return user, nil
}

// FindByEmail busca un usuario por tenantID y email.
func (r *PostgresUserRepository) FindByEmail(tenantID, email string) (*domain.User, error) {
	// Definir la query SQQuery SQL con WHERE por tenant Y email
	query := `
		SELECT id, tenant_id, name, email, password_hash, display_name, created_at, updated_at
		FROM users
		WHERE tenant_id = $1 AND email = $2
	`
	// Crear un User vacío para llenar con los datos
	user := &domain.User{}
	// Ejecutar query y mapear columnas a campos del struct
	err := r.db.QueryRow(query, tenantID, email).Scan(
		&user.ID,
		&user.TenantID,
		&user.Name,
		&user.Email,
		&user.PasswordHash,
		&user.DisplayName,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	
	// Caso especial: si no encuentra nada, NO es error
	if err == sql.ErrNoRows {
		return nil, nil
	}
	// Si hay otro error (BD caída, timeout, etc), propagar
	if err != nil {
		return nil, err
	}
	// Usuario encontrado
	return user, nil
}

// ExistsByEmail verifica si un email existe para un tenantID.
func (r *PostgresUserRepository) ExistsByEmail(tenantID, email string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE tenant_id = $1 AND email = $2)`
	
	// Variable para guardar el resultado (true o false)
	var exists bool
	// Ejecutar y leer el resultado
	err := r.db.QueryRow(query, tenantID, email).Scan(&exists)
	if err != nil {
		return false, err
	}
	// Retornar si existe o no
	return exists, nil
}

// FindByID busca un usuario por tenantID y ID.
func (r *PostgresUserRepository) FindByID(tenantID string, id int) (*domain.User, error) {
	query := `
		SELECT id, tenant_id, name, email, password_hash, display_name, created_at, updated_at
		FROM users
		WHERE tenant_id = $1 AND id = $2
	`
	// Crear User vacío
	user := &domain.User{}
	// Ejecutar y mapear
	err := r.db.QueryRow(query, tenantID, id).Scan(
		&user.ID,
		&user.TenantID,
		&user.Name,
		&user.Email,
		&user.PasswordHash,
		&user.DisplayName,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	// No encontrado vs error
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	
	return user, nil
}