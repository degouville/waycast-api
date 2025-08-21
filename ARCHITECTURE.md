# Waycast Go API - Senior Architecture

## Overview

This codebase has been refactored to follow senior-level Go development practices, implementing clean architecture principles, proper separation of concerns, and production-ready patterns.

## Architecture Layers

### 1. **Domain Layer** (`internal/domain/`)
- Contains business entities and core domain logic
- Pure Go structs with no external dependencies
- Defines interfaces and business rules
- Files: `chart.go`, `image.go`

### 2. **Service Layer** (`internal/service/`)
- Implements business logic and orchestrates domain operations
- Contains interfaces for dependency injection
- Handles complex business workflows
- Files: `chart_service.go`, `image_service.go`

### 3. **Handler Layer** (`internal/handler/`)
- HTTP handlers implementing clean architecture patterns
- Thin layer focused on HTTP concerns
- Delegates business logic to services
- Files: `chart_handler.go`, `image_handler.go`, `health_handler.go`, `root_handler.go`

### 4. **Configuration** (`internal/config/`)
- Environment-based configuration management
- Type-safe configuration with defaults
- Supports environment variables
- Files: `config.go`

### 5. **Middleware** (`internal/middleware/`)
- Cross-cutting concerns (logging, recovery, CORS, rate limiting)
- Reusable middleware components
- Production-ready implementations
- Files: `middleware.go`

### 6. **Packages** (`pkg/`)
- Reusable packages that could be shared across applications
- `response/` - Standardized HTTP response handling
- `validation/` - Input validation and parsing utilities

## Key Improvements

### **1. Separation of Concerns**
- Clear boundaries between layers
- Each package has a single responsibility
- Dependencies flow inward (dependency inversion)

### **2. Dependency Injection**
- Services are injected into handlers
- Enables easy testing and mocking
- Configuration is injected into services

### **3. Error Handling**
- Structured error responses
- Custom error types with context
- Proper error propagation through layers

### **4. Configuration Management**
- Environment-based configuration
- Type-safe defaults
- Easy to extend and modify

### **5. Middleware Stack**
- Logging with structured format
- Panic recovery with graceful responses
- CORS support for web clients
- Rate limiting infrastructure

### **6. Interface-Based Design**
- Services implement interfaces
- Enables easy testing and swapping implementations
- Follows Go interface best practices

## Project Structure

```
waycast-go/
├── cmd/
│   └── server/           # Application entry point
│       └── main.go
├── internal/             # Private application code
│   ├── config/           # Configuration management
│   ├── domain/           # Business entities
│   ├── handler/          # HTTP handlers
│   ├── middleware/       # HTTP middleware
│   └── service/          # Business logic
├── pkg/                  # Public/reusable packages
│   ├── response/         # HTTP response utilities
│   └── validation/       # Input validation
├── main.go              # Simple launcher
├── go.mod
└── go.sum
```

## Development Benefits

### **For Senior Developers:**
- Clean, testable code that follows Go idioms
- Easy to extend with new features
- Production-ready error handling and logging
- Configuration management for different environments

### **For Team Collaboration:**
- Clear package boundaries make code ownership obvious
- Interfaces enable parallel development
- Consistent error handling across the application
- Self-documenting code structure

### **For Maintenance:**
- Easy to add new chart types or image features
- Simple to swap out implementations
- Configuration changes don't require code changes
- Comprehensive error context for debugging

## Running the Application

```bash
# Development
go run ./cmd/server

# Build
go build ./cmd/server

# Using the launcher
go run main.go
```

## Environment Configuration

The application supports the following environment variables:

- `PORT` - Server port (default: 8080)
- `READ_TIMEOUT` - Read timeout (default: 10s)
- `WRITE_TIMEOUT` - Write timeout (default: 10s)
- `MAX_IMAGE_WIDTH` - Maximum image width (default: 2000)
- `MAX_IMAGE_HEIGHT` - Maximum image height (default: 2000)
- `DEFAULT_FONT` - Font path (default: /System/Library/Fonts/Arial.ttf)

## API Endpoints

All original endpoints remain functional:

- `GET /` - API documentation
- `GET /health` - Health check with version
- `POST /generate-image` - Image generation
- `GET /chart/{type}` - Chart generation (bar, line, pie, scatter, area)

## Testing Strategy

The refactored architecture enables comprehensive testing:

- **Unit tests** for domain logic
- **Service tests** with mocked dependencies  
- **Handler tests** with test servers
- **Integration tests** for full workflows

This architecture provides a solid foundation for building scalable, maintainable Go applications following industry best practices.