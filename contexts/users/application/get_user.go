package application

import (
	"errors"

	"backend-hexagonal-cqrs/contexts/users/domain"
)

// GetUserQuery representa la consulta
type GetUserQuery struct {
	TenantID string
	UserID   int
}

// GetUserResult es el DTO de respuesta
type GetUserResult struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	DisplayName string `json:"display_name,omitempty"`
}

// GetUserQueryHandler maneja las consultas
type GetUserQueryHandler struct {
	repository domain.UserRepository
}

// NewGetUserQueryHandler constructor
func NewGetUserQueryHandler(repo domain.UserRepository) *GetUserQueryHandler {
	return &GetUserQueryHandler{
		repository: repo,
	}
}

// Handle ejecuta la query
func (h *GetUserQueryHandler) Handle(query GetUserQuery) (*GetUserResult, error) {
	// Buscar en el repositorio
	user, err := h.repository.FindByID(query.TenantID, query.UserID)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, errors.New("usuario no encontrado")
	}

	// Mapear a DTO de respuesta
	return &GetUserResult{
		ID:          user.ID,
		Name:        user.Name,
		Email:       user.Email,
		DisplayName: user.DisplayName,
	}, nil
}