package messaging

import (
	"context"
	"hexagonal-service/internal/domain"
)

// MockEventPublisher implementa EventPublisher para testing
type MockEventPublisher struct {
	PublishedEvents []domain.DomainEvent
}

// NewMockEventPublisher crea una nueva instancia del mock
func NewMockEventPublisher() domain.EventPublisher {
	return &MockEventPublisher{
		PublishedEvents: make([]domain.DomainEvent, 0),
	}
}

// PublishUserCreated simula la publicación de un evento de usuario creado
func (m *MockEventPublisher) PublishUserCreated(ctx context.Context, user *domain.User) error {
	event := domain.DomainEvent{
		Type:        "user.created",
		AggregateID: user.ID,
		Data: domain.UserCreatedEvent{
			User: user,
		},
	}
	m.PublishedEvents = append(m.PublishedEvents, event)
	return nil
}

// PublishUserUpdated simula la publicación de un evento de usuario actualizado
func (m *MockEventPublisher) PublishUserUpdated(ctx context.Context, user *domain.User) error {
	event := domain.DomainEvent{
		Type:        "user.updated",
		AggregateID: user.ID,
		Data: domain.UserUpdatedEvent{
			User: user,
		},
	}
	m.PublishedEvents = append(m.PublishedEvents, event)
	return nil
}

// PublishUserDeleted simula la publicación de un evento de usuario eliminado
func (m *MockEventPublisher) PublishUserDeleted(ctx context.Context, userID string) error {
	event := domain.DomainEvent{
		Type:        "user.deleted",
		AggregateID: userID,
		Data: domain.UserDeletedEvent{
			UserID: userID,
		},
	}
	m.PublishedEvents = append(m.PublishedEvents, event)
	return nil
}

// GetPublishedEvents retorna todos los eventos publicados
func (m *MockEventPublisher) GetPublishedEvents() []domain.DomainEvent {
	return m.PublishedEvents
}

// Reset limpia todos los eventos publicados
func (m *MockEventPublisher) Reset() {
	m.PublishedEvents = make([]domain.DomainEvent, 0)
}
