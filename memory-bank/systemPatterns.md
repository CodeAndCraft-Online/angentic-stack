# System Patterns

## System Architecture
The portfolio website follows a clean architecture pattern with clear separation between:
- Backend: Go Gin framework handling HTTP requests and business logic
- Frontend: HTML templates with HTMX for dynamic interactions
- Deployment: Docker container running in Kubernetes cluster

## Key Technical Decisions
- Go Gin framework for its performance and simplicity
- HTMX for progressive enhancement without complex JavaScript
- Static file serving for CSS, JS, and assets
- Single binary deployment for ease of containerization
- Kubernetes manifests for production deployment

## Design Patterns in Use
- MVC-like separation with templates for views
- Middleware pattern for request handling
- Dependency injection for configuration management
- RESTful routing patterns for endpoints

## Component Relationships
```
[Client Browser] --> [Go Gin Server] --> [HTML Templates + HTMX]
                              |
                              v
                     [Static Assets] (CSS, JS, Images)
```

## Critical Implementation Paths
1. Core HTTP server setup with Gin
2. Template rendering system
3. Static asset serving
4. Docker containerization
5. Kubernetes deployment manifests
6. HTMX integration for dynamic content

## Data Flow
1. HTTP requests received by Gin router
2. Request processed through middleware
3. Templates rendered with data context
4. Response sent to client browser
5. HTMX handles dynamic interactions client-side
