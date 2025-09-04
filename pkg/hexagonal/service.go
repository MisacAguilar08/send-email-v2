package hexagonal

import (
	"hexagonal-service/internal/application"
	"hexagonal-service/internal/domain"
	"hexagonal-service/internal/infrastructure/messaging"
	"hexagonal-service/internal/infrastructure/persistence"
)

// ServiceConfig contiene la configuración del servicio
type ServiceConfig struct {
	NATSUrl string
	UseNATS bool
}

// Service representa el servicio hexagonal completo
type Service struct {
	UserService    domain.UserService
	UserRepository domain.UserRepository
	EventPublisher domain.EventPublisher
}

// NewService crea una nueva instancia del servicio con todas sus dependencias
func NewService(config ServiceConfig) (*Service, error) {
	// Crear el repositorio
	userRepo := persistence.NewInMemoryUserRepository()

	// Crear el publicador de eventos
	var eventPublisher domain.EventPublisher
	var err error

	if config.UseNATS && config.NATSUrl != "" {
		eventPublisher, err = messaging.NewNATSEventPublisher(config.NATSUrl)
		if err != nil {
			return nil, err
		}
	} else {
		eventPublisher = messaging.NewMockEventPublisher()
	}

	// Crear el servicio de aplicación
	userService := application.NewUserService(userRepo, eventPublisher)

	return &Service{
		UserService:    userService,
		UserRepository: userRepo,
		EventPublisher: eventPublisher,
	}, nil
}

// Close cierra las conexiones del servicio
func (s *Service) Close() error {
	if natsPublisher, ok := s.EventPublisher.(*messaging.NATSEventPublisher); ok {
		return natsPublisher.Close()
	}
	return nil
}
