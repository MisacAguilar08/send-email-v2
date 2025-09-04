# Servicio Hexagonal en Go

Este proyecto implementa un servicio de gestión de usuarios utilizando la arquitectura hexagonal (también conocida como Ports and Adapters) en Go.

## Arquitectura

La arquitectura hexagonal separa la lógica de negocio de los detalles de implementación, permitiendo que el código sea más testeable, mantenible y escalable.

### Estructura del proyecto

```
├── cmd/
│   ├── api/           # Aplicación principal (servidor HTTP)
│   └── example/       # Ejemplo de uso interno
├── internal/
│   ├── domain/        # Entidades y puertos del dominio
│   ├── application/   # Servicios de aplicación (casos de uso)
│   └── infrastructure/
│       ├── http/      # Adaptador HTTP (REST API)
│       ├── messaging/ # Adaptadores de mensajería (NATS, Mock)
│       └── persistence/ # Adaptadores de persistencia
└── pkg/
    └── hexagonal/     # API pública para uso interno
```

### Capas de la arquitectura

1. **Dominio** (`internal/domain/`): Contiene las entidades, eventos y puertos (interfaces)
2. **Aplicación** (`internal/application/`): Implementa los casos de uso y orquesta la lógica de negocio
3. **Infraestructura** (`internal/infrastructure/`): Implementa los adaptadores para tecnologías específicas
4. **API Pública** (`pkg/hexagonal/`): Expone el servicio para uso interno

## Características

- ✅ Arquitectura hexagonal completa
- ✅ Separación clara de responsabilidades
- ✅ Soporte para NATS (mensajería)
- ✅ API REST con Gin
- ✅ Repositorio en memoria (fácil de cambiar por BD)
- ✅ Eventos de dominio
- ✅ Tests unitarios
- ✅ Uso interno del servicio
- ✅ Configuración por variables de entorno

## Instalación y uso

### 1. Instalar dependencias

```bash
go mod tidy
```

### 2. Ejecutar el ejemplo interno

```bash
go run cmd/example/main.go
```

### 3. Ejecutar el servidor HTTP

```bash
go run cmd/api/main.go
```

El servidor estará disponible en `http://localhost:8080`

### 4. Usar con NATS

Primero, ejecuta NATS server:

```bash
# Con Docker
docker run -p 4222:4222 nats:latest

# O instalar NATS server localmente
```

Luego ejecuta el servidor con NATS habilitado:

```bash
USE_NATS=true NATS_URL=nats://localhost:4222 go run cmd/api/main.go
```

## API Endpoints

- `GET /health` - Health check
- `POST /api/v1/users` - Crear usuario
- `GET /api/v1/users/:id` - Obtener usuario por ID
- `GET /api/v1/users` - Obtener todos los usuarios
- `PUT /api/v1/users/:id` - Actualizar usuario
- `DELETE /api/v1/users/:id` - Eliminar usuario

### Ejemplos de uso de la API

#### Crear usuario
```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"name": "Juan Pérez", "email": "juan@example.com"}'
```

#### Obtener usuario
```bash
curl http://localhost:8080/api/v1/users/{user-id}
```

#### Obtener todos los usuarios
```bash
curl http://localhost:8080/api/v1/users
```

## Uso interno del servicio

El servicio puede ser usado internamente desde otras partes de tu aplicación:

```go
package main

import (
    "context"
    "hexagonal-service/pkg/hexagonal"
)

func main() {
    // Configurar el servicio
    config := hexagonal.ServiceConfig{
        UseNATS: false, // o true con NATS_URL
    }
    
    // Crear el servicio
    service, err := hexagonal.NewService(config)
    if err != nil {
        panic(err)
    }
    defer service.Close()
    
    // Usar el servicio
    ctx := context.Background()
    user, err := service.UserService.CreateUser(ctx, "Juan", "juan@example.com")
    if err != nil {
        panic(err)
    }
    
    // ... usar el usuario
}
```

## Variables de entorno

- `PORT`: Puerto del servidor HTTP (default: 8080)
- `USE_NATS`: Habilitar NATS (default: false)
- `NATS_URL`: URL del servidor NATS (default: nats://localhost:4222)

## Testing

Ejecutar todos los tests:

```bash
go test ./...
```

Ejecutar tests con coverage:

```bash
go test -cover ./...
```

## Extensibilidad

### Agregar nuevos adaptadores

1. **Base de datos**: Implementar `domain.UserRepository` para PostgreSQL, MongoDB, etc.
2. **Mensajería**: Implementar `domain.EventPublisher` para RabbitMQ, Kafka, etc.
3. **API**: Agregar adaptadores para gRPC, GraphQL, etc.

### Agregar nuevas entidades

1. Crear la entidad en `internal/domain/`
2. Definir los puertos necesarios
3. Implementar el servicio de aplicación
4. Crear los adaptadores de infraestructura

## Ventajas de esta arquitectura

1. **Testabilidad**: Fácil de testear con mocks
2. **Mantenibilidad**: Separación clara de responsabilidades
3. **Escalabilidad**: Fácil agregar nuevos adaptadores
4. **Flexibilidad**: Cambiar tecnologías sin afectar la lógica de negocio
5. **Reutilización**: El servicio puede usarse internamente o como API

## Próximos pasos

- [ ] Agregar logging estructurado
- [ ] Implementar métricas y observabilidad
- [ ] Agregar validaciones más robustas
- [ ] Implementar paginación
- [ ] Agregar autenticación y autorización
- [ ] Implementar circuit breaker
- [ ] Agregar cache distribuido