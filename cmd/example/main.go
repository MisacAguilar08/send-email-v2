package main

import (
	"context"
	"fmt"
	"log"

	"hexagonal-service/internal/infrastructure/messaging"
	"hexagonal-service/pkg/hexagonal"
)

func main() {
	// Configuración del servicio (sin NATS para este ejemplo)
	config := hexagonal.ServiceConfig{
		UseNATS: false,
	}

	// Crear el servicio
	service, err := hexagonal.NewService(config)
	if err != nil {
		log.Fatalf("Failed to create service: %v", err)
	}
	defer service.Close()

	ctx := context.Background()

	// Ejemplo de uso del servicio internamente
	fmt.Println("=== Ejemplo de uso interno del servicio ===")

	// Crear usuarios
	user1, err := service.UserService.CreateUser(ctx, "Juan Pérez", "juan@example.com")
	if err != nil {
		log.Fatalf("Error creating user: %v", err)
	}
	fmt.Printf("Usuario creado: %+v\n", user1)

	user2, err := service.UserService.CreateUser(ctx, "María García", "maria@example.com")
	if err != nil {
		log.Fatalf("Error creating user: %v", err)
	}
	fmt.Printf("Usuario creado: %+v\n", user2)

	// Obtener usuario por ID
	foundUser, err := service.UserService.GetUser(ctx, user1.ID)
	if err != nil {
		log.Fatalf("Error getting user: %v", err)
	}
	fmt.Printf("Usuario encontrado por ID: %+v\n", foundUser)

	// Obtener usuario por email
	foundByEmail, err := service.UserService.GetUserByEmail(ctx, "maria@example.com")
	if err != nil {
		log.Fatalf("Error getting user by email: %v", err)
	}
	fmt.Printf("Usuario encontrado por email: %+v\n", foundByEmail)

	// Actualizar usuario
	updatedUser, err := service.UserService.UpdateUser(ctx, user1.ID, "Juan Carlos Pérez", "juan.carlos@example.com")
	if err != nil {
		log.Fatalf("Error updating user: %v", err)
	}
	fmt.Printf("Usuario actualizado: %+v\n", updatedUser)

	// Obtener todos los usuarios
	allUsers, err := service.UserService.GetAllUsers(ctx)
	if err != nil {
		log.Fatalf("Error getting all users: %v", err)
	}
	fmt.Printf("Todos los usuarios (%d):\n", len(allUsers))
	for i, user := range allUsers {
		fmt.Printf("  %d. %+v\n", i+1, user)
	}

	// Verificar eventos publicados (si usamos MockEventPublisher)
	if mockPublisher, ok := service.EventPublisher.(*messaging.MockEventPublisher); ok {
		events := mockPublisher.GetPublishedEvents()
		fmt.Printf("\nEventos publicados (%d):\n", len(events))
		for i, event := range events {
			fmt.Printf("  %d. Tipo: %s, Agregado: %s\n", i+1, event.Type, event.AggregateID)
		}
	}

	// Eliminar un usuario
	err = service.UserService.DeleteUser(ctx, user2.ID)
	if err != nil {
		log.Fatalf("Error deleting user: %v", err)
	}
	fmt.Printf("Usuario eliminado: %s\n", user2.ID)

	// Verificar que se eliminó
	allUsersAfterDelete, err := service.UserService.GetAllUsers(ctx)
	if err != nil {
		log.Fatalf("Error getting all users after delete: %v", err)
	}
	fmt.Printf("Usuarios restantes después de eliminar: %d\n", len(allUsersAfterDelete))

	fmt.Println("\n=== Ejemplo completado exitosamente ===")
}
