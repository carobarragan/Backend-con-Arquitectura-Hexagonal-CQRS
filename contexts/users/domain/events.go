package domain

import "time"

// DomainEvent es la interface base para eventos
type DomainEvent interface {
	EventName() string
	OccurredAt() time.Time
}

// UserCreatedEvent se emite cuando un usuario es creado
type UserCreatedEvent struct {
	UserID        int
	TenantID      string
	Name          string
	Email         string
	DisplayName   string
	Timestamp     time.Time
	CorrelationID string
}

// EventName retorna el nombre único del evento
// Se usa para routing en sistemas de mensajería y deserialización
func (e UserCreatedEvent) EventName() string {
	return "user.created"
}

// OccurredAt retorna el timestamp de cuándo ocurrió el evento
// Útil para auditoría, ordenamiento y procesamiento temporal
func (e UserCreatedEvent) OccurredAt() time.Time {
	return e.Timestamp
}

// NewUserCreatedEvent constructor del evento
func NewUserCreatedEvent(user *User, correlationID string) UserCreatedEvent {
	return UserCreatedEvent{
		UserID:        user.ID,
		TenantID:      user.TenantID,
		Name:          user.Name,
		Email:         user.Email,
		DisplayName:   user.DisplayName,
		Timestamp:     time.Now(),
		CorrelationID: correlationID,
	}
}

// EventBus es el puerto para publicar eventos
type EventBus interface {
	Publish(event DomainEvent) error
}