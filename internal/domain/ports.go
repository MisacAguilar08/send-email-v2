package domain

import "context"

// UserRepository define el puerto para la persistencia de usuarios
type UserRepository interface {
	Save(ctx context.Context, user *User) error
	FindByID(ctx context.Context, id string) (*User, error)
	FindByEmail(ctx context.Context, email string) (*User, error)
	FindAll(ctx context.Context) ([]*User, error)
	Delete(ctx context.Context, id string) error
}

// EventPublisher define el puerto para publicar eventos
type EventPublisher interface {
	PublishUserCreated(ctx context.Context, user *User) error
	PublishUserUpdated(ctx context.Context, user *User) error
	PublishUserDeleted(ctx context.Context, userID string) error
}

// UserService define el puerto para el servicio de usuarios
type UserService interface {
	CreateUser(ctx context.Context, name, email string) (*User, error)
	GetUser(ctx context.Context, id string) (*User, error)
	GetUserByEmail(ctx context.Context, email string) (*User, error)
	GetAllUsers(ctx context.Context) ([]*User, error)
	UpdateUser(ctx context.Context, id, name, email string) (*User, error)
	DeleteUser(ctx context.Context, id string) error
}
