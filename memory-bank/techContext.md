# Technical Context

## Technologies Used
- **Go**: Programming language for backend services
- **Gin**: High-performance web framework for Go
- **HTMX**: Vanilla JavaScript library for modern web interactions
- **Docker**: Containerization platform
- **Kubernetes**: Container orchestration platform
- **HTML/CSS**: Frontend markup and styling

## Development Setup
- Go 1.21+ installed
- Docker Desktop or equivalent container runtime
- Kubernetes cluster access (minikube or cloud provider)
- Code editor (VSCode recommended)

## Technical Constraints
- Single binary deployment for Docker container
- Static asset serving through Gin framework
- Production-grade resource limits in Kubernetes
- No external database required (static content)

## Dependencies
- github.com/gin-gonic/gin (Gin web framework)
- HTML templates for view rendering
- HTMX library for frontend interactions
- Standard Go libraries only

## Tool Usage Patterns
- Go modules for dependency management
- Dockerfile for container build process
- Kubernetes YAML manifests for deployment
- Gin's template engine for HTML rendering
- HTMX for AJAX-like interactions without JS frameworks

## Build and Deployment Process
1. Build Go binary with `go build`
2. Create Docker image with multi-stage build
3. Deploy to Kubernetes cluster using kubectl
4. Expose service via NodePort for external access
