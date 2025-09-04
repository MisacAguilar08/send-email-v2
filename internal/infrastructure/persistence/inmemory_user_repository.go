package persistence

import (
	"context"
	"errors"
	"hexagonal-service/internal/domain"
	"sync"
)

// InMemoryUserRepository implementa UserRepository usando memoria
type InMemoryUserRepository struct {
	users map[string]*domain.User
	mutex sync.RWMutex
}

// NewInMemoryUserRepository crea una nueva instancia del repositorio en memoria
func NewInMemoryUserRepository() domain.UserRepository {
	return &InMemoryUserRepository{
		users: make(map[string]*domain.User),
	}
}

// Save guarda un usuario en memoria
func (r *InMemoryUserRepository) Save(ctx context.Context, user *domain.User) error {
	if user == nil {
		return errors.New("user cannot be nil")
	}

	r.mutex.Lock()
	defer r.mutex.Unlock()

	r.users[user.ID] = user
	return nil
}

// FindByID busca un usuario por ID
func (r *InMemoryUserRepository) FindByID(ctx context.Context, id string) (*domain.User, error) {
	if id == "" {
		return nil, errors.New("id cannot be empty")
	}

	r.mutex.RLock()
	defer r.mutex.RUnlock()

	user, exists := r.users[id]
	if !exists {
		return nil, errors.New("user not found")
	}

	return user, nil
}

// FindByEmail busca un usuario por email
func (r *InMemoryUserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	if email == "" {
		return nil, errors.New("email cannot be empty")
	}

	r.mutex.RLock()
	defer r.mutex.RUnlock()

	for _, user := range r.users {
		if user.Email == email {
			return user, nil
		}
	}

	return nil, errors.New("user not found")
}

// FindAll obtiene todos los usuarios
func (r *InMemoryUserRepository) FindAll(ctx context.Context) ([]*domain.User, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	users := make([]*domain.User, 0, len(r.users))
	for _, user := range r.users {
		users = append(users, user)
	}

	return users, nil
}

// Delete elimina un usuario por ID
func (r *InMemoryUserRepository) Delete(ctx context.Context, id string) error {
	if id == "" {
		return errors.New("id cannot be empty")
	}

	r.mutex.Lock()
	defer r.mutex.Unlock()

	if _, exists := r.users[id]; !exists {
		return errors.New("user not found")
	}

	delete(r.users, id)
	return nil
}
