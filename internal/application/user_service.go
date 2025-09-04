package application

import (
	"context"
	"errors"
	"hexagonal-service/internal/domain"
)

// UserServiceImpl implementa el servicio de usuarios
type UserServiceImpl struct {
	userRepo       domain.UserRepository
	eventPublisher domain.EventPublisher
}

// NewUserService crea una nueva instancia del servicio de usuarios
func NewUserService(userRepo domain.UserRepository, eventPublisher domain.EventPublisher) domain.UserService {
	return &UserServiceImpl{
		userRepo:       userRepo,
		eventPublisher: eventPublisher,
	}
}

// CreateUser crea un nuevo usuario
func (s *UserServiceImpl) CreateUser(ctx context.Context, name, email string) (*domain.User, error) {
	// Verificar si el email ya existe
	existingUser, err := s.userRepo.FindByEmail(ctx, email)
	if err == nil && existingUser != nil {
		return nil, errors.New("user with this email already exists")
	}

	// Crear el usuario
	user, err := domain.NewUser(name, email)
	if err != nil {
		return nil, err
	}

	// Guardar en el repositorio
	if err := s.userRepo.Save(ctx, user); err != nil {
		return nil, err
	}

	// Publicar evento
	if err := s.eventPublisher.PublishUserCreated(ctx, user); err != nil {
		// Log error but don't fail the operation
		// En un caso real, podrías usar un logger aquí
	}

	return user, nil
}

// GetUser obtiene un usuario por ID
func (s *UserServiceImpl) GetUser(ctx context.Context, id string) (*domain.User, error) {
	if id == "" {
		return nil, errors.New("user ID cannot be empty")
	}

	return s.userRepo.FindByID(ctx, id)
}

// GetUserByEmail obtiene un usuario por email
func (s *UserServiceImpl) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	if email == "" {
		return nil, errors.New("email cannot be empty")
	}

	return s.userRepo.FindByEmail(ctx, email)
}

// GetAllUsers obtiene todos los usuarios
func (s *UserServiceImpl) GetAllUsers(ctx context.Context) ([]*domain.User, error) {
	return s.userRepo.FindAll(ctx)
}

// UpdateUser actualiza un usuario existente
func (s *UserServiceImpl) UpdateUser(ctx context.Context, id, name, email string) (*domain.User, error) {
	if id == "" {
		return nil, errors.New("user ID cannot be empty")
	}

	// Obtener el usuario existente
	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}

	// Verificar si el nuevo email ya existe (si es diferente al actual)
	if email != user.Email {
		existingUser, err := s.userRepo.FindByEmail(ctx, email)
		if err == nil && existingUser != nil {
			return nil, errors.New("user with this email already exists")
		}
	}

	// Actualizar los campos
	if name != "" {
		if err := user.UpdateName(name); err != nil {
			return nil, err
		}
	}

	if email != "" {
		if err := user.UpdateEmail(email); err != nil {
			return nil, err
		}
	}

	// Guardar cambios
	if err := s.userRepo.Save(ctx, user); err != nil {
		return nil, err
	}

	// Publicar evento
	if err := s.eventPublisher.PublishUserUpdated(ctx, user); err != nil {
		// Log error but don't fail the operation
	}

	return user, nil
}

// DeleteUser elimina un usuario
func (s *UserServiceImpl) DeleteUser(ctx context.Context, id string) error {
	if id == "" {
		return errors.New("user ID cannot be empty")
	}

	// Verificar que el usuario existe
	user, err := s.userRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if user == nil {
		return errors.New("user not found")
	}

	// Eliminar el usuario
	if err := s.userRepo.Delete(ctx, id); err != nil {
		return err
	}

	// Publicar evento
	if err := s.eventPublisher.PublishUserDeleted(ctx, id); err != nil {
		// Log error but don't fail the operation
	}

	return nil
}
