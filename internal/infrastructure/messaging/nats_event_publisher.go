package messaging

import (
	"context"
	"encoding/json"
	"hexagonal-service/internal/domain"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
)

// NATSEventPublisher implementa EventPublisher usando NATS
type NATSEventPublisher struct {
	conn *nats.Conn
}

// NewNATSEventPublisher crea una nueva instancia del publicador de eventos NATS
func NewNATSEventPublisher(natsURL string) (domain.EventPublisher, error) {
	conn, err := nats.Connect(natsURL)
	if err != nil {
		return nil, err
	}

	return &NATSEventPublisher{
		conn: conn,
	}, nil
}

// Close cierra la conexión NATS
func (p *NATSEventPublisher) Close() error {
	if p.conn != nil {
		p.conn.Close()
	}
	return nil
}

// PublishUserCreated publica un evento de usuario creado
func (p *NATSEventPublisher) PublishUserCreated(ctx context.Context, user *domain.User) error {
	event := domain.DomainEvent{
		ID:          uuid.New().String(),
		Type:        "user.created",
		AggregateID: user.ID,
		Data: domain.UserCreatedEvent{
			User: user,
		},
		OccurredAt: time.Now(),
	}

	return p.publishEvent("user.created", event)
}

// PublishUserUpdated publica un evento de usuario actualizado
func (p *NATSEventPublisher) PublishUserUpdated(ctx context.Context, user *domain.User) error {
	event := domain.DomainEvent{
		ID:          uuid.New().String(),
		Type:        "user.updated",
		AggregateID: user.ID,
		Data: domain.UserUpdatedEvent{
			User: user,
		},
		OccurredAt: time.Now(),
	}

	return p.publishEvent("user.updated", event)
}

// PublishUserDeleted publica un evento de usuario eliminado
func (p *NATSEventPublisher) PublishUserDeleted(ctx context.Context, userID string) error {
	event := domain.DomainEvent{
		ID:          uuid.New().String(),
		Type:        "user.deleted",
		AggregateID: userID,
		Data: domain.UserDeletedEvent{
			UserID: userID,
		},
		OccurredAt: time.Now(),
	}

	return p.publishEvent("user.deleted", event)
}

// publishEvent publica un evento en NATS
func (p *NATSEventPublisher) publishEvent(subject string, event domain.DomainEvent) error {
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}

	return p.conn.Publish(subject, data)
}
