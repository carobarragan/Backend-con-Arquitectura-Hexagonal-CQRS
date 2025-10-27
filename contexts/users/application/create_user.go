package application

import (
	"backend-hexagonal-cqrs/contexts/users/domain"
	"errors"
)

// CreateUserCommand es el DTO que representa el comando
type CreateUserCommand struct {
	TenantID       string
	Name           string
	Email          string
	Password       string
	DisplayName    string
	CorrelationID  string
	IdempotencyKey string
}

// CreateUserResult es la respuesta del comando
type CreateUserResult struct {
	UserID        int
	Email         string
	WasCreated    bool
	CorrelationID string
}

// CreateUserUseCase orquesta el caso de uso
type CreateUserUseCase struct {
	repository   domain.UserRepository
	eventBus     domain.EventBus
	featureFlags FeatureFlagService
}

// NewCreateUserUseCase constructor con inyección de dependencias
func NewCreateUserUseCase(
	repo domain.UserRepository,
	bus domain.EventBus,
	flags FeatureFlagService,
) *CreateUserUseCase {
	return &CreateUserUseCase{
		repository:   repo,
		eventBus:     bus,
		featureFlags: flags,
	}
}

// Execute ejecuta el caso de uso
func (uc *CreateUserUseCase) Execute(cmd CreateUserCommand) (*CreateUserResult, error) {
	// Validar que email no existe
	exists, err := uc.repository.ExistsByEmail(cmd.TenantID, cmd.Email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("email ya registrado")
	}

	// Crear entidad (validaciones en dominio)
	user, err := domain.NewUser(cmd.TenantID, cmd.Name, cmd.Email, cmd.Password)
	if err != nil {
		return nil, err
	}

	// Feature flag: DisplayName
	if cmd.DisplayName != "" && uc.featureFlags.IsEnabled(cmd.TenantID, "display_name") {
		user.DisplayName = cmd.DisplayName
	}

	// Guardar en BD
	savedUser, err := uc.repository.Save(user)
	if err != nil {
		return nil, err
	}

	// Publicar evento
	event := domain.NewUserCreatedEvent(savedUser, cmd.CorrelationID)
	if err := uc.eventBus.Publish(event); err != nil {
		// Log pero no fallar (eventual consistency)
		println("Warning: failed to publish event:", err.Error())
	}

	// Retornar resultado
	return &CreateUserResult{
		UserID:        savedUser.ID,
		Email:         savedUser.Email,
		WasCreated:    true,
		CorrelationID: cmd.CorrelationID,
	}, nil
}

// FeatureFlagService verifica features por tenant
type FeatureFlagService interface {
	IsEnabled(tenantID, featureName string) bool
}