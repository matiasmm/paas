# PaaS Platform

A Platform-as-a-Service (PaaS) system with JWT authentication, project management, and Docker container deployment capabilities.

## Features

### Authentication
- JWT-based authentication with secure token management
- User registration and login
- Protected routes with middleware

### Project Management
- Create and manage multiple projects
- Project-level environment variables that apply to all containers
- Full CRUD operations for projects

### Container Management
- Create Docker containers within projects
- Configure container specifications:
  - Docker repository (e.g., docker.io, ghcr.io)
  - Image name and tag
  - Port mappings
  - Target server for deployment
- Container-specific environment variables (in addition to project variables)
- Deploy containers to any server with Docker installed

### Environment Variables
- **Project-level variables**: Shared across all containers in a project
- **Container-level variables**: Specific to individual containers, override project variables
- Secure storage and management

### Kubernetes Integration
- Execute read-only kubectl commands
- View cluster information
- List namespaces
- View logs and describe resources

## Technology Stack

### Backend
- **Go 1.25** with Gin web framework
- **SQLite** database for data persistence
- **JWT** for authentication
- **Swagger/OpenAPI** for API documentation
- **Docker** for container deployment

### Frontend
- **React 19.2.0**
- **React Router DOM 7.2.1**
- **Bootstrap 5.3.2** for UI styling
- **Vite 7.2.4** for build tooling

## API Endpoints

### Authentication
- `POST /api/login` - Authenticate and receive JWT token

### Projects
- `POST /api/projects` - Create a new project
- `GET /api/projects` - List all projects
- `GET /api/projects/:id` - Get project details with containers
- `PUT /api/projects/:id` - Update project
- `DELETE /api/projects/:id` - Delete project

### Project Environment Variables
- `POST /api/projects/:id/env-vars` - Add environment variable
- `GET /api/projects/:id/env-vars` - List environment variables
- `PUT /api/projects/:id/env-vars/:envId` - Update environment variable
- `DELETE /api/projects/:id/env-vars/:envId` - Delete environment variable

### Containers
- `POST /api/projects/:id/containers` - Create container in project
- `GET /api/projects/:id/containers` - List containers in project
- `GET /api/containers/:containerId` - Get container details
- `PUT /api/containers/:containerId` - Update container
- `DELETE /api/containers/:containerId` - Delete container
- `POST /api/containers/:containerId/deploy` - Deploy container

### Container Environment Variables
- `POST /api/containers/:containerId/env-vars` - Add environment variable
- `GET /api/containers/:containerId/env-vars` - List environment variables
- `PUT /api/containers/:containerId/env-vars/:envId` - Update environment variable
- `DELETE /api/containers/:containerId/env-vars/:envId` - Delete environment variable

### Kubernetes
- `POST /api/kubectl` - Execute kubectl command
- `GET /api/cluster-info` - Get cluster information
- `GET /api/namespaces` - List namespaces

## Getting Started

### Prerequisites
- Docker and Docker Compose
- Go 1.25+ (for local development)
- Node.js 18+ (for local development)

### Running with Docker Compose

```bash
docker-compose up
```

This will start:
- API server on `http://localhost:9001`
- UI server on `http://localhost:9000`

### Running Locally

#### API
```bash
cd api
go run main.go
```

#### UI
```bash
cd ui
npm install
npm run dev
```

### Default Credentials
- Username: `admin`
- Password: `admin123`

## API Documentation

Interactive Swagger documentation is available at:
```
http://localhost:9001/swagger/index.html
```

## Project Structure

```
.
├── api/                      # Go backend
│   ├── main.go              # Entry point
│   ├── internal/
│   │   ├── kubernetes/      # Kubernetes integration
│   │   └── projects/        # Projects & containers module
│   │       ├── types.go     # Data models
│   │       ├── repository.go # Database layer
│   │       ├── service.go   # Business logic
│   │       ├── handler.go   # HTTP handlers
│   │       └── database.go  # Database initialization
│   └── docs/                # Swagger documentation
├── ui/                      # React frontend
│   ├── src/
│   │   ├── components/      # React components
│   │   │   ├── Landing.jsx
│   │   │   ├── Login.jsx
│   │   │   ├── Console.jsx
│   │   │   ├── Projects.jsx
│   │   │   └── ProjectDetail.jsx
│   │   └── context/         # React context
│   │       └── AuthContext.jsx
│   └── public/              # Static assets
└── docker-compose.yaml      # Docker orchestration
```

## How Container Deployment Works

1. **Create a Project**: Set up a project with shared environment variables
2. **Add Containers**: Define containers with:
   - Docker repository location
   - Image name and tag
   - Port mappings
   - Container-specific environment variables
3. **Deploy**: Click deploy to:
   - Pull the Docker image from the specified repository
   - Start the container with all environment variables (project + container)
   - Monitor deployment status

### Environment Variable Hierarchy
- Project variables are applied first
- Container variables override project variables with the same key
- This allows you to set defaults at the project level and customize per container

## Database Schema

### Projects
- `id`, `name`, `description`, `user_id`, `created_at`, `updated_at`

### Project Environment Variables
- `id`, `project_id`, `key`, `value`, `created_at`

### Containers
- `id`, `project_id`, `name`, `docker_repository`, `image`, `tag`, `port`, `target_server`, `status`, `deployment_status`, `created_at`, `updated_at`

### Container Environment Variables
- `id`, `container_id`, `key`, `value`, `created_at`

## Security Notes

- All project and container operations require authentication
- Users can only access their own projects
- JWT tokens expire after 24 hours
- Passwords are hashed using bcrypt
- Environment variables are stored securely in the database

## Development

### Regenerate Swagger Documentation
```bash
cd api
go run github.com/swaggo/swag/cmd/swag@latest init
```

### Build API
```bash
cd api
go build -o main .
```

### Build UI
```bash
cd ui
npm run build
```

## Future Enhancements

- [ ] Multi-user role-based access control
- [ ] Container health monitoring
- [ ] Automated container updates
- [ ] Integration with CI/CD pipelines
- [ ] Support for container orchestration (Kubernetes deployment)
- [ ] Real-time container logs viewing
- [ ] Resource usage metrics and monitoring
- [ ] Webhook support for deployment notifications

## License

MIT License
