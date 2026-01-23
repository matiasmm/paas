package projects

import (
	"database/sql"
	"fmt"
	"time"
)

type Repository interface {
	// Project operations
	CreateProject(project *Project) error
	GetProjectByID(id int, userID int) (*Project, error)
	GetProjectsByUserID(userID int) ([]Project, error)
	UpdateProject(project *Project) error
	DeleteProject(id int, userID int) error

	// Project environment variables
	CreateProjectEnvVar(envVar *ProjectEnvVar) error
	GetProjectEnvVars(projectID int) ([]ProjectEnvVar, error)
	UpdateProjectEnvVar(envVar *ProjectEnvVar) error
	DeleteProjectEnvVar(id int, projectID int) error

	// Container operations
	CreateContainer(container *Container) error
	GetContainerByID(id int) (*Container, error)
	GetContainersByProjectID(projectID int) ([]Container, error)
	UpdateContainer(container *Container) error
	DeleteContainer(id int) error

	// Container environment variables
	CreateContainerEnvVar(envVar *ContainerEnvVar) error
	GetContainerEnvVars(containerID int) ([]ContainerEnvVar, error)
	UpdateContainerEnvVar(envVar *ContainerEnvVar) error
	DeleteContainerEnvVar(id int, containerID int) error

	// Combined operations
	GetProjectDetail(projectID int, userID int) (*ProjectDetail, error)
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

// CreateProject creates a new project
func (r *repository) CreateProject(project *Project) error {
	query := `INSERT INTO projects (name, description, user_id, created_at, updated_at)
			  VALUES (?, ?, ?, ?, ?)`

	now := time.Now()
	result, err := r.db.Exec(query, project.Name, project.Description, project.UserID, now, now)
	if err != nil {
		return fmt.Errorf("failed to create project: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}

	project.ID = int(id)
	project.CreatedAt = now
	project.UpdatedAt = now
	return nil
}

// GetProjectByID retrieves a project by ID and user ID
func (r *repository) GetProjectByID(id int, userID int) (*Project, error) {
	query := `SELECT id, name, description, user_id, created_at, updated_at
			  FROM projects WHERE id = ? AND user_id = ?`

	project := &Project{}
	err := r.db.QueryRow(query, id, userID).Scan(
		&project.ID, &project.Name, &project.Description, &project.UserID,
		&project.CreatedAt, &project.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("project not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get project: %w", err)
	}

	return project, nil
}

// GetProjectsByUserID retrieves all projects for a user
func (r *repository) GetProjectsByUserID(userID int) ([]Project, error) {
	query := `SELECT id, name, description, user_id, created_at, updated_at
			  FROM projects WHERE user_id = ? ORDER BY created_at DESC`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get projects: %w", err)
	}
	defer rows.Close()

	projects := []Project{}
	for rows.Next() {
		var project Project
		err := rows.Scan(&project.ID, &project.Name, &project.Description, &project.UserID,
			&project.CreatedAt, &project.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan project: %w", err)
		}
		projects = append(projects, project)
	}

	return projects, nil
}

// UpdateProject updates a project
func (r *repository) UpdateProject(project *Project) error {
	query := `UPDATE projects SET name = ?, description = ?, updated_at = ?
			  WHERE id = ? AND user_id = ?`

	result, err := r.db.Exec(query, project.Name, project.Description, time.Now(),
		project.ID, project.UserID)
	if err != nil {
		return fmt.Errorf("failed to update project: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("project not found")
	}

	return nil
}

// DeleteProject deletes a project
func (r *repository) DeleteProject(id int, userID int) error {
	query := `DELETE FROM projects WHERE id = ? AND user_id = ?`

	result, err := r.db.Exec(query, id, userID)
	if err != nil {
		return fmt.Errorf("failed to delete project: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("project not found")
	}

	return nil
}

// CreateProjectEnvVar creates a new project environment variable
func (r *repository) CreateProjectEnvVar(envVar *ProjectEnvVar) error {
	query := `INSERT INTO project_env_vars (project_id, key, value, created_at)
			  VALUES (?, ?, ?, ?)`

	now := time.Now()
	result, err := r.db.Exec(query, envVar.ProjectID, envVar.Key, envVar.Value, now)
	if err != nil {
		return fmt.Errorf("failed to create env var: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}

	envVar.ID = int(id)
	envVar.CreatedAt = now
	return nil
}

// GetProjectEnvVars retrieves all environment variables for a project
func (r *repository) GetProjectEnvVars(projectID int) ([]ProjectEnvVar, error) {
	query := `SELECT id, project_id, key, value, created_at
			  FROM project_env_vars WHERE project_id = ? ORDER BY key`

	rows, err := r.db.Query(query, projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to get env vars: %w", err)
	}
	defer rows.Close()

	envVars := []ProjectEnvVar{}
	for rows.Next() {
		var envVar ProjectEnvVar
		err := rows.Scan(&envVar.ID, &envVar.ProjectID, &envVar.Key, &envVar.Value, &envVar.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan env var: %w", err)
		}
		envVars = append(envVars, envVar)
	}

	return envVars, nil
}

// UpdateProjectEnvVar updates a project environment variable
func (r *repository) UpdateProjectEnvVar(envVar *ProjectEnvVar) error {
	query := `UPDATE project_env_vars SET key = ?, value = ?
			  WHERE id = ? AND project_id = ?`

	result, err := r.db.Exec(query, envVar.Key, envVar.Value, envVar.ID, envVar.ProjectID)
	if err != nil {
		return fmt.Errorf("failed to update env var: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("env var not found")
	}

	return nil
}

// DeleteProjectEnvVar deletes a project environment variable
func (r *repository) DeleteProjectEnvVar(id int, projectID int) error {
	query := `DELETE FROM project_env_vars WHERE id = ? AND project_id = ?`

	result, err := r.db.Exec(query, id, projectID)
	if err != nil {
		return fmt.Errorf("failed to delete env var: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("env var not found")
	}

	return nil
}

// CreateContainer creates a new container
func (r *repository) CreateContainer(container *Container) error {
	query := `INSERT INTO containers (project_id, name, docker_repository, image, tag, port,
			  target_server, status, deployment_status, created_at, updated_at)
			  VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	now := time.Now()
	if container.Tag == "" {
		container.Tag = "latest"
	}
	if container.Status == "" {
		container.Status = "created"
	}

	result, err := r.db.Exec(query, container.ProjectID, container.Name, container.DockerRepository,
		container.Image, container.Tag, container.Port, container.TargetServer, container.Status,
		container.DeploymentStatus, now, now)
	if err != nil {
		return fmt.Errorf("failed to create container: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}

	container.ID = int(id)
	container.CreatedAt = now
	container.UpdatedAt = now
	return nil
}

// GetContainerByID retrieves a container by ID
func (r *repository) GetContainerByID(id int) (*Container, error) {
	query := `SELECT id, project_id, name, docker_repository, image, tag, port, target_server,
			  status, deployment_status, created_at, updated_at
			  FROM containers WHERE id = ?`

	container := &Container{}
	var targetServer, deploymentStatus sql.NullString
	var portInt sql.NullInt64

	err := r.db.QueryRow(query, id).Scan(
		&container.ID, &container.ProjectID, &container.Name, &container.DockerRepository,
		&container.Image, &container.Tag, &portInt, &targetServer, &container.Status,
		&deploymentStatus, &container.CreatedAt, &container.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("container not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get container: %w", err)
	}

	if portInt.Valid {
		container.Port = int(portInt.Int64)
	}
	if targetServer.Valid {
		container.TargetServer = targetServer.String
	}
	if deploymentStatus.Valid {
		container.DeploymentStatus = deploymentStatus.String
	}

	return container, nil
}

// GetContainersByProjectID retrieves all containers for a project
func (r *repository) GetContainersByProjectID(projectID int) ([]Container, error) {
	query := `SELECT id, project_id, name, docker_repository, image, tag, port, target_server,
			  status, deployment_status, created_at, updated_at
			  FROM containers WHERE project_id = ? ORDER BY created_at DESC`

	rows, err := r.db.Query(query, projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to get containers: %w", err)
	}
	defer rows.Close()

	containers := []Container{}
	for rows.Next() {
		var container Container
		var portInt sql.NullInt64
		var targetServer, deploymentStatus sql.NullString

		err := rows.Scan(&container.ID, &container.ProjectID, &container.Name, &container.DockerRepository,
			&container.Image, &container.Tag, &portInt, &targetServer, &container.Status,
			&deploymentStatus, &container.CreatedAt, &container.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan container: %w", err)
		}

		if portInt.Valid {
			container.Port = int(portInt.Int64)
		}
		if targetServer.Valid {
			container.TargetServer = targetServer.String
		}
		if deploymentStatus.Valid {
			container.DeploymentStatus = deploymentStatus.String
		}

		containers = append(containers, container)
	}

	return containers, nil
}

// UpdateContainer updates a container
func (r *repository) UpdateContainer(container *Container) error {
	query := `UPDATE containers SET name = ?, docker_repository = ?, image = ?, tag = ?,
			  port = ?, target_server = ?, status = ?, deployment_status = ?, updated_at = ?
			  WHERE id = ?`

	result, err := r.db.Exec(query, container.Name, container.DockerRepository, container.Image,
		container.Tag, container.Port, container.TargetServer, container.Status,
		container.DeploymentStatus, time.Now(), container.ID)
	if err != nil {
		return fmt.Errorf("failed to update container: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("container not found")
	}

	return nil
}

// DeleteContainer deletes a container
func (r *repository) DeleteContainer(id int) error {
	query := `DELETE FROM containers WHERE id = ?`

	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete container: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("container not found")
	}

	return nil
}

// CreateContainerEnvVar creates a new container environment variable
func (r *repository) CreateContainerEnvVar(envVar *ContainerEnvVar) error {
	query := `INSERT INTO container_env_vars (container_id, key, value, created_at)
			  VALUES (?, ?, ?, ?)`

	now := time.Now()
	result, err := r.db.Exec(query, envVar.ContainerID, envVar.Key, envVar.Value, now)
	if err != nil {
		return fmt.Errorf("failed to create env var: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}

	envVar.ID = int(id)
	envVar.CreatedAt = now
	return nil
}

// GetContainerEnvVars retrieves all environment variables for a container
func (r *repository) GetContainerEnvVars(containerID int) ([]ContainerEnvVar, error) {
	query := `SELECT id, container_id, key, value, created_at
			  FROM container_env_vars WHERE container_id = ? ORDER BY key`

	rows, err := r.db.Query(query, containerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get env vars: %w", err)
	}
	defer rows.Close()

	envVars := []ContainerEnvVar{}
	for rows.Next() {
		var envVar ContainerEnvVar
		err := rows.Scan(&envVar.ID, &envVar.ContainerID, &envVar.Key, &envVar.Value, &envVar.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan env var: %w", err)
		}
		envVars = append(envVars, envVar)
	}

	return envVars, nil
}

// UpdateContainerEnvVar updates a container environment variable
func (r *repository) UpdateContainerEnvVar(envVar *ContainerEnvVar) error {
	query := `UPDATE container_env_vars SET key = ?, value = ?
			  WHERE id = ? AND container_id = ?`

	result, err := r.db.Exec(query, envVar.Key, envVar.Value, envVar.ID, envVar.ContainerID)
	if err != nil {
		return fmt.Errorf("failed to update env var: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("env var not found")
	}

	return nil
}

// DeleteContainerEnvVar deletes a container environment variable
func (r *repository) DeleteContainerEnvVar(id int, containerID int) error {
	query := `DELETE FROM container_env_vars WHERE id = ? AND container_id = ?`

	result, err := r.db.Exec(query, id, containerID)
	if err != nil {
		return fmt.Errorf("failed to delete env var: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("env var not found")
	}

	return nil
}

// GetProjectDetail retrieves a project with all its containers and environment variables
func (r *repository) GetProjectDetail(projectID int, userID int) (*ProjectDetail, error) {
	// Get project
	project, err := r.GetProjectByID(projectID, userID)
	if err != nil {
		return nil, err
	}

	// Get project env vars
	projectEnvVars, err := r.GetProjectEnvVars(projectID)
	if err != nil {
		return nil, err
	}

	// Get containers
	containers, err := r.GetContainersByProjectID(projectID)
	if err != nil {
		return nil, err
	}

	// Get env vars for each container
	containersWithEnvVars := []ContainerWithEnvVars{}
	for _, container := range containers {
		envVars, err := r.GetContainerEnvVars(container.ID)
		if err != nil {
			return nil, err
		}
		containersWithEnvVars = append(containersWithEnvVars, ContainerWithEnvVars{
			Container: container,
			EnvVars:   envVars,
		})
	}

	return &ProjectDetail{
		Project:    *project,
		EnvVars:    projectEnvVars,
		Containers: containersWithEnvVars,
	}, nil
}
