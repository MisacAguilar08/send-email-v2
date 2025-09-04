package domain

import "time"

// DomainEvent representa un evento del dominio
type DomainEvent struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"`
	AggregateID string    `json:"aggregate_id"`
	Data        any       `json:"data"`
	OccurredAt  time.Time `json:"occurred_at"`
}

// UserCreatedEvent evento que se dispara cuando se crea un usuario
type UserCreatedEvent struct {
	User *User `json:"user"`
}

// UserUpdatedEvent evento que se dispara cuando se actualiza un usuario
type UserUpdatedEvent struct {
	User *User `json:"user"`
}

// UserDeletedEvent evento que se dispara cuando se elimina un usuario
type UserDeletedEvent struct {
	UserID string `json:"user_id"`
}
