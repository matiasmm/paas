package projects

import "time"

// Project represents a project in the system
type Project struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	UserID      int       `json:"user_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ProjectEnvVar represents an environment variable for a project
type ProjectEnvVar struct {
	ID        int       `json:"id"`
	ProjectID int       `json:"project_id"`
	Key       string    `json:"key"`
	Value     string    `json:"value"`
	CreatedAt time.Time `json:"created_at"`
}

// Container represents a Docker container configuration
type Container struct {
	ID                int       `json:"id"`
	ProjectID         int       `json:"project_id"`
	Name              string    `json:"name"`
	DockerRepository  string    `json:"docker_repository"`
	Image             string    `json:"image"`
	Tag               string    `json:"tag"`
	Port              int       `json:"port,omitempty"`
	TargetServer      string    `json:"target_server,omitempty"`
	Status            string    `json:"status"`
	DeploymentStatus  string    `json:"deployment_status,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// ContainerEnvVar represents an environment variable for a container
type ContainerEnvVar struct {
	ID          int       `json:"id"`
	ContainerID int       `json:"container_id"`
	Key         string    `json:"key"`
	Value       string    `json:"value"`
	CreatedAt   time.Time `json:"created_at"`
}

// CreateProjectRequest represents the request body for creating a project
type CreateProjectRequest struct {
	Name        string              `json:"name" binding:"required" example:"my-project"`
	Description string              `json:"description" example:"My awesome project"`
	EnvVars     []EnvVarRequest     `json:"env_vars,omitempty"`
}

// UpdateProjectRequest represents the request body for updating a project
type UpdateProjectRequest struct {
	Name        string          `json:"name" example:"my-project"`
	Description string          `json:"description" example:"My awesome project"`
}

// EnvVarRequest represents an environment variable in a request
type EnvVarRequest struct {
	Key   string `json:"key" binding:"required" example:"DATABASE_URL"`
	Value string `json:"value" binding:"required" example:"postgres://localhost:5432/db"`
}

// CreateContainerRequest represents the request body for creating a container
type CreateContainerRequest struct {
	Name             string          `json:"name" binding:"required" example:"web-server"`
	DockerRepository string          `json:"docker_repository" binding:"required" example:"docker.io"`
	Image            string          `json:"image" binding:"required" example:"nginx"`
	Tag              string          `json:"tag" example:"latest"`
	Port             int             `json:"port" example:"80"`
	TargetServer     string          `json:"target_server" example:"server-1"`
	EnvVars          []EnvVarRequest `json:"env_vars,omitempty"`
}

// UpdateContainerRequest represents the request body for updating a container
type UpdateContainerRequest struct {
	Name             string `json:"name" example:"web-server"`
	DockerRepository string `json:"docker_repository" example:"docker.io"`
	Image            string `json:"image" example:"nginx"`
	Tag              string `json:"tag" example:"latest"`
	Port             int    `json:"port" example:"80"`
	TargetServer     string `json:"target_server" example:"server-1"`
}

// DeployContainerRequest represents the request body for deploying a container
type DeployContainerRequest struct {
	TargetServer string `json:"target_server" binding:"required" example:"server-1"`
}

// ProjectWithEnvVars includes project with its environment variables
type ProjectWithEnvVars struct {
	Project
	EnvVars []ProjectEnvVar `json:"env_vars"`
}

// ContainerWithEnvVars includes container with its environment variables
type ContainerWithEnvVars struct {
	Container
	EnvVars []ContainerEnvVar `json:"env_vars"`
}

// ProjectDetail includes project with containers and all environment variables
type ProjectDetail struct {
	Project
	EnvVars    []ProjectEnvVar        `json:"env_vars"`
	Containers []ContainerWithEnvVars `json:"containers"`
}
