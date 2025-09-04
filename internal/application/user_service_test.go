package application

import (
	"context"
	"testing"

	"hexagonal-service/internal/infrastructure/messaging"
	"hexagonal-service/internal/infrastructure/persistence"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserService_CreateUser(t *testing.T) {
	// Arrange
	userRepo := persistence.NewInMemoryUserRepository()
	eventPublisher := messaging.NewMockEventPublisher()
	userService := NewUserService(userRepo, eventPublisher)
	ctx := context.Background()

	// Act
	user, err := userService.CreateUser(ctx, "Test User", "test@example.com")

	// Assert
	require.NoError(t, err)
	assert.NotEmpty(t, user.ID)
	assert.Equal(t, "Test User", user.Name)
	assert.Equal(t, "test@example.com", user.Email)
	assert.False(t, user.CreatedAt.IsZero())
	assert.False(t, user.UpdatedAt.IsZero())

	// Verificar que se publicó el evento
	mockPublisher := eventPublisher.(*messaging.MockEventPublisher)
	events := mockPublisher.GetPublishedEvents()
	assert.Len(t, events, 1)
	assert.Equal(t, "user.created", events[0].Type)
}

func TestUserService_CreateUser_DuplicateEmail(t *testing.T) {
	// Arrange
	userRepo := persistence.NewInMemoryUserRepository()
	eventPublisher := messaging.NewMockEventPublisher()
	userService := NewUserService(userRepo, eventPublisher)
	ctx := context.Background()

	// Crear primer usuario
	_, err := userService.CreateUser(ctx, "User 1", "test@example.com")
	require.NoError(t, err)

	// Act - intentar crear usuario con el mismo email
	_, err = userService.CreateUser(ctx, "User 2", "test@example.com")

	// Assert
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already exists")
}

func TestUserService_GetUser(t *testing.T) {
	// Arrange
	userRepo := persistence.NewInMemoryUserRepository()
	eventPublisher := messaging.NewMockEventPublisher()
	userService := NewUserService(userRepo, eventPublisher)
	ctx := context.Background()

	// Crear usuario
	createdUser, err := userService.CreateUser(ctx, "Test User", "test@example.com")
	require.NoError(t, err)

	// Act
	foundUser, err := userService.GetUser(ctx, createdUser.ID)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, createdUser.ID, foundUser.ID)
	assert.Equal(t, createdUser.Name, foundUser.Name)
	assert.Equal(t, createdUser.Email, foundUser.Email)
}

func TestUserService_UpdateUser(t *testing.T) {
	// Arrange
	userRepo := persistence.NewInMemoryUserRepository()
	eventPublisher := messaging.NewMockEventPublisher()
	userService := NewUserService(userRepo, eventPublisher)
	ctx := context.Background()

	// Crear usuario
	createdUser, err := userService.CreateUser(ctx, "Test User", "test@example.com")
	require.NoError(t, err)

	// Act
	updatedUser, err := userService.UpdateUser(ctx, createdUser.ID, "Updated User", "updated@example.com")

	// Assert
	require.NoError(t, err)
	assert.Equal(t, createdUser.ID, updatedUser.ID)
	assert.Equal(t, "Updated User", updatedUser.Name)
	assert.Equal(t, "updated@example.com", updatedUser.Email)
	assert.True(t, updatedUser.UpdatedAt.After(createdUser.UpdatedAt))

	// Verificar eventos
	mockPublisher := eventPublisher.(*messaging.MockEventPublisher)
	events := mockPublisher.GetPublishedEvents()
	assert.Len(t, events, 2) // created + updated
	assert.Equal(t, "user.updated", events[1].Type)
}

func TestUserService_DeleteUser(t *testing.T) {
	// Arrange
	userRepo := persistence.NewInMemoryUserRepository()
	eventPublisher := messaging.NewMockEventPublisher()
	userService := NewUserService(userRepo, eventPublisher)
	ctx := context.Background()

	// Crear usuario
	createdUser, err := userService.CreateUser(ctx, "Test User", "test@example.com")
	require.NoError(t, err)

	// Act
	err = userService.DeleteUser(ctx, createdUser.ID)

	// Assert
	require.NoError(t, err)

	// Verificar que el usuario ya no existe
	_, err = userService.GetUser(ctx, createdUser.ID)
	assert.Error(t, err)

	// Verificar eventos
	mockPublisher := eventPublisher.(*messaging.MockEventPublisher)
	events := mockPublisher.GetPublishedEvents()
	assert.Len(t, events, 2) // created + deleted
	assert.Equal(t, "user.deleted", events[1].Type)
}
