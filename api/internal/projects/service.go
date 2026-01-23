package projects

import (
	"context"
	"fmt"
	"log"
	"os/exec"
	"strings"
	"time"
)

type Service interface {
	// Project operations
	CreateProject(req *CreateProjectRequest, userID int) (*ProjectWithEnvVars, error)
	GetProject(id int, userID int) (*Project, error)
	GetProjects(userID int) ([]Project, error)
	GetProjectDetail(id int, userID int) (*ProjectDetail, error)
	UpdateProject(id int, req *UpdateProjectRequest, userID int) (*Project, error)
	DeleteProject(id int, userID int) error

	// Project environment variables
	AddProjectEnvVar(projectID int, req *EnvVarRequest, userID int) (*ProjectEnvVar, error)
	GetProjectEnvVars(projectID int, userID int) ([]ProjectEnvVar, error)
	UpdateProjectEnvVar(projectID int, envVarID int, req *EnvVarRequest, userID int) (*ProjectEnvVar, error)
	DeleteProjectEnvVar(projectID int, envVarID int, userID int) error

	// Container operations
	CreateContainer(projectID int, req *CreateContainerRequest, userID int) (*ContainerWithEnvVars, error)
	GetContainer(id int, userID int) (*ContainerWithEnvVars, error)
	GetContainersByProject(projectID int, userID int) ([]ContainerWithEnvVars, error)
	UpdateContainer(id int, req *UpdateContainerRequest, userID int) (*Container, error)
	DeleteContainer(id int, userID int) error

	// Container environment variables
	AddContainerEnvVar(containerID int, req *EnvVarRequest, userID int) (*ContainerEnvVar, error)
	GetContainerEnvVars(containerID int, userID int) ([]ContainerEnvVar, error)
	UpdateContainerEnvVar(containerID int, envVarID int, req *EnvVarRequest, userID int) (*ContainerEnvVar, error)
	DeleteContainerEnvVar(containerID int, envVarID int, userID int) error

	// Deployment operations
	DeployContainer(containerID int, targetServer string, userID int) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

// CreateProject creates a new project with optional environment variables
func (s *service) CreateProject(req *CreateProjectRequest, userID int) (*ProjectWithEnvVars, error) {
	project := &Project{
		Name:        req.Name,
		Description: req.Description,
		UserID:      userID,
	}

	if err := s.repo.CreateProject(project); err != nil {
		return nil, err
	}

	// Add environment variables if provided
	envVars := []ProjectEnvVar{}
	for _, envVarReq := range req.EnvVars {
		envVar := &ProjectEnvVar{
			ProjectID: project.ID,
			Key:       envVarReq.Key,
			Value:     envVarReq.Value,
		}
		if err := s.repo.CreateProjectEnvVar(envVar); err != nil {
			log.Printf("Warning: failed to create env var %s: %v", envVarReq.Key, err)
			continue
		}
		envVars = append(envVars, *envVar)
	}

	return &ProjectWithEnvVars{
		Project: *project,
		EnvVars: envVars,
	}, nil
}

// GetProject retrieves a project by ID
func (s *service) GetProject(id int, userID int) (*Project, error) {
	return s.repo.GetProjectByID(id, userID)
}

// GetProjects retrieves all projects for a user
func (s *service) GetProjects(userID int) ([]Project, error) {
	return s.repo.GetProjectsByUserID(userID)
}

// GetProjectDetail retrieves a project with all its containers and environment variables
func (s *service) GetProjectDetail(id int, userID int) (*ProjectDetail, error) {
	return s.repo.GetProjectDetail(id, userID)
}

// UpdateProject updates a project
func (s *service) UpdateProject(id int, req *UpdateProjectRequest, userID int) (*Project, error) {
	project, err := s.repo.GetProjectByID(id, userID)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		project.Name = req.Name
	}
	if req.Description != "" {
		project.Description = req.Description
	}

	if err := s.repo.UpdateProject(project); err != nil {
		return nil, err
	}

	return project, nil
}

// DeleteProject deletes a project
func (s *service) DeleteProject(id int, userID int) error {
	return s.repo.DeleteProject(id, userID)
}

// AddProjectEnvVar adds an environment variable to a project
func (s *service) AddProjectEnvVar(projectID int, req *EnvVarRequest, userID int) (*ProjectEnvVar, error) {
	// Verify project ownership
	if _, err := s.repo.GetProjectByID(projectID, userID); err != nil {
		return nil, err
	}

	envVar := &ProjectEnvVar{
		ProjectID: projectID,
		Key:       req.Key,
		Value:     req.Value,
	}

	if err := s.repo.CreateProjectEnvVar(envVar); err != nil {
		return nil, err
	}

	return envVar, nil
}

// GetProjectEnvVars retrieves all environment variables for a project
func (s *service) GetProjectEnvVars(projectID int, userID int) ([]ProjectEnvVar, error) {
	// Verify project ownership
	if _, err := s.repo.GetProjectByID(projectID, userID); err != nil {
		return nil, err
	}

	return s.repo.GetProjectEnvVars(projectID)
}

// UpdateProjectEnvVar updates a project environment variable
func (s *service) UpdateProjectEnvVar(projectID int, envVarID int, req *EnvVarRequest, userID int) (*ProjectEnvVar, error) {
	// Verify project ownership
	if _, err := s.repo.GetProjectByID(projectID, userID); err != nil {
		return nil, err
	}

	envVar := &ProjectEnvVar{
		ID:        envVarID,
		ProjectID: projectID,
		Key:       req.Key,
		Value:     req.Value,
	}

	if err := s.repo.UpdateProjectEnvVar(envVar); err != nil {
		return nil, err
	}

	return envVar, nil
}

// DeleteProjectEnvVar deletes a project environment variable
func (s *service) DeleteProjectEnvVar(projectID int, envVarID int, userID int) error {
	// Verify project ownership
	if _, err := s.repo.GetProjectByID(projectID, userID); err != nil {
		return err
	}

	return s.repo.DeleteProjectEnvVar(envVarID, projectID)
}

// CreateContainer creates a new container with optional environment variables
func (s *service) CreateContainer(projectID int, req *CreateContainerRequest, userID int) (*ContainerWithEnvVars, error) {
	// Verify project ownership
	if _, err := s.repo.GetProjectByID(projectID, userID); err != nil {
		return nil, err
	}

	container := &Container{
		ProjectID:        projectID,
		Name:             req.Name,
		DockerRepository: req.DockerRepository,
		Image:            req.Image,
		Tag:              req.Tag,
		Port:             req.Port,
		TargetServer:     req.TargetServer,
		Status:           "created",
	}

	if container.Tag == "" {
		container.Tag = "latest"
	}

	if err := s.repo.CreateContainer(container); err != nil {
		return nil, err
	}

	// Add environment variables if provided
	envVars := []ContainerEnvVar{}
	for _, envVarReq := range req.EnvVars {
		envVar := &ContainerEnvVar{
			ContainerID: container.ID,
			Key:         envVarReq.Key,
			Value:       envVarReq.Value,
		}
		if err := s.repo.CreateContainerEnvVar(envVar); err != nil {
			log.Printf("Warning: failed to create env var %s: %v", envVarReq.Key, err)
			continue
		}
		envVars = append(envVars, *envVar)
	}

	return &ContainerWithEnvVars{
		Container: *container,
		EnvVars:   envVars,
	}, nil
}

// GetContainer retrieves a container by ID with ownership verification
func (s *service) GetContainer(id int, userID int) (*ContainerWithEnvVars, error) {
	container, err := s.repo.GetContainerByID(id)
	if err != nil {
		return nil, err
	}

	// Verify project ownership
	if _, err := s.repo.GetProjectByID(container.ProjectID, userID); err != nil {
		return nil, fmt.Errorf("unauthorized access to container")
	}

	envVars, err := s.repo.GetContainerEnvVars(id)
	if err != nil {
		return nil, err
	}

	return &ContainerWithEnvVars{
		Container: *container,
		EnvVars:   envVars,
	}, nil
}

// GetContainersByProject retrieves all containers for a project
func (s *service) GetContainersByProject(projectID int, userID int) ([]ContainerWithEnvVars, error) {
	// Verify project ownership
	if _, err := s.repo.GetProjectByID(projectID, userID); err != nil {
		return nil, err
	}

	containers, err := s.repo.GetContainersByProjectID(projectID)
	if err != nil {
		return nil, err
	}

	containersWithEnvVars := []ContainerWithEnvVars{}
	for _, container := range containers {
		envVars, err := s.repo.GetContainerEnvVars(container.ID)
		if err != nil {
			log.Printf("Warning: failed to get env vars for container %d: %v", container.ID, err)
			envVars = []ContainerEnvVar{}
		}
		containersWithEnvVars = append(containersWithEnvVars, ContainerWithEnvVars{
			Container: container,
			EnvVars:   envVars,
		})
	}

	return containersWithEnvVars, nil
}

// UpdateContainer updates a container
func (s *service) UpdateContainer(id int, req *UpdateContainerRequest, userID int) (*Container, error) {
	container, err := s.repo.GetContainerByID(id)
	if err != nil {
		return nil, err
	}

	// Verify project ownership
	if _, err := s.repo.GetProjectByID(container.ProjectID, userID); err != nil {
		return nil, fmt.Errorf("unauthorized access to container")
	}

	if req.Name != "" {
		container.Name = req.Name
	}
	if req.DockerRepository != "" {
		container.DockerRepository = req.DockerRepository
	}
	if req.Image != "" {
		container.Image = req.Image
	}
	if req.Tag != "" {
		container.Tag = req.Tag
	}
	if req.Port != 0 {
		container.Port = req.Port
	}
	if req.TargetServer != "" {
		container.TargetServer = req.TargetServer
	}

	if err := s.repo.UpdateContainer(container); err != nil {
		return nil, err
	}

	return container, nil
}

// DeleteContainer deletes a container
func (s *service) DeleteContainer(id int, userID int) error {
	container, err := s.repo.GetContainerByID(id)
	if err != nil {
		return err
	}

	// Verify project ownership
	if _, err := s.repo.GetProjectByID(container.ProjectID, userID); err != nil {
		return fmt.Errorf("unauthorized access to container")
	}

	return s.repo.DeleteContainer(id)
}

// AddContainerEnvVar adds an environment variable to a container
func (s *service) AddContainerEnvVar(containerID int, req *EnvVarRequest, userID int) (*ContainerEnvVar, error) {
	container, err := s.repo.GetContainerByID(containerID)
	if err != nil {
		return nil, err
	}

	// Verify project ownership
	if _, err := s.repo.GetProjectByID(container.ProjectID, userID); err != nil {
		return nil, fmt.Errorf("unauthorized access to container")
	}

	envVar := &ContainerEnvVar{
		ContainerID: containerID,
		Key:         req.Key,
		Value:       req.Value,
	}

	if err := s.repo.CreateContainerEnvVar(envVar); err != nil {
		return nil, err
	}

	return envVar, nil
}

// GetContainerEnvVars retrieves all environment variables for a container
func (s *service) GetContainerEnvVars(containerID int, userID int) ([]ContainerEnvVar, error) {
	container, err := s.repo.GetContainerByID(containerID)
	if err != nil {
		return nil, err
	}

	// Verify project ownership
	if _, err := s.repo.GetProjectByID(container.ProjectID, userID); err != nil {
		return nil, fmt.Errorf("unauthorized access to container")
	}

	return s.repo.GetContainerEnvVars(containerID)
}

// UpdateContainerEnvVar updates a container environment variable
func (s *service) UpdateContainerEnvVar(containerID int, envVarID int, req *EnvVarRequest, userID int) (*ContainerEnvVar, error) {
	container, err := s.repo.GetContainerByID(containerID)
	if err != nil {
		return nil, err
	}

	// Verify project ownership
	if _, err := s.repo.GetProjectByID(container.ProjectID, userID); err != nil {
		return nil, fmt.Errorf("unauthorized access to container")
	}

	envVar := &ContainerEnvVar{
		ID:          envVarID,
		ContainerID: containerID,
		Key:         req.Key,
		Value:       req.Value,
	}

	if err := s.repo.UpdateContainerEnvVar(envVar); err != nil {
		return nil, err
	}

	return envVar, nil
}

// DeleteContainerEnvVar deletes a container environment variable
func (s *service) DeleteContainerEnvVar(containerID int, envVarID int, userID int) error {
	container, err := s.repo.GetContainerByID(containerID)
	if err != nil {
		return err
	}

	// Verify project ownership
	if _, err := s.repo.GetProjectByID(container.ProjectID, userID); err != nil {
		return fmt.Errorf("unauthorized access to container")
	}

	return s.repo.DeleteContainerEnvVar(envVarID, containerID)
}

// DeployContainer deploys a container to the specified server using Docker
func (s *service) DeployContainer(containerID int, targetServer string, userID int) error {
	container, err := s.repo.GetContainerByID(containerID)
	if err != nil {
		return err
	}

	// Verify project ownership
	if _, err := s.repo.GetProjectByID(container.ProjectID, userID); err != nil {
		return fmt.Errorf("unauthorized access to container")
	}

	// Update target server if provided
	if targetServer != "" {
		container.TargetServer = targetServer
	}

	if container.TargetServer == "" {
		return fmt.Errorf("target server not specified")
	}

	// Update status to deploying
	container.Status = "deploying"
	container.DeploymentStatus = "pulling image"
	if err := s.repo.UpdateContainer(container); err != nil {
		return err
	}

	// Get all environment variables (project + container)
	projectEnvVars, err := s.repo.GetProjectEnvVars(container.ProjectID)
	if err != nil {
		log.Printf("Warning: failed to get project env vars: %v", err)
		projectEnvVars = []ProjectEnvVar{}
	}

	containerEnvVars, err := s.repo.GetContainerEnvVars(containerID)
	if err != nil {
		log.Printf("Warning: failed to get container env vars: %v", err)
		containerEnvVars = []ContainerEnvVar{}
	}

	// Deploy in background
	go func() {
		deployErr := s.deployContainerAsync(container, projectEnvVars, containerEnvVars)

		// Update final status
		if deployErr != nil {
			container.Status = "failed"
			container.DeploymentStatus = fmt.Sprintf("deployment failed: %v", deployErr)
			log.Printf("Deployment failed for container %d: %v", containerID, deployErr)
		} else {
			container.Status = "running"
			container.DeploymentStatus = "deployed successfully"
			log.Printf("Deployment successful for container %d", containerID)
		}

		if err := s.repo.UpdateContainer(container); err != nil {
			log.Printf("Failed to update container status: %v", err)
		}
	}()

	return nil
}

// deployContainerAsync performs the actual Docker deployment
func (s *service) deployContainerAsync(container *Container, projectEnvVars []ProjectEnvVar, containerEnvVars []ContainerEnvVar) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	// Build full image name
	fullImage := fmt.Sprintf("%s/%s:%s", container.DockerRepository, container.Image, container.Tag)

	// Pull the Docker image
	pullCmd := exec.CommandContext(ctx, "docker", "pull", fullImage)
	if output, err := pullCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to pull image: %w, output: %s", err, string(output))
	}

	// Update status
	container.DeploymentStatus = "starting container"
	if err := s.repo.UpdateContainer(container); err != nil {
		log.Printf("Warning: failed to update deployment status: %v", err)
	}

	// Build docker run command with environment variables
	args := []string{"run", "-d", "--name", container.Name}

	// Add project environment variables
	for _, envVar := range projectEnvVars {
		args = append(args, "-e", fmt.Sprintf("%s=%s", envVar.Key, envVar.Value))
	}

	// Add container-specific environment variables (these override project vars)
	for _, envVar := range containerEnvVars {
		args = append(args, "-e", fmt.Sprintf("%s=%s", envVar.Key, envVar.Value))
	}

	// Add port mapping if specified
	if container.Port != 0 {
		args = append(args, "-p", fmt.Sprintf("%d:%d", container.Port, container.Port))
	}

	// Add image name
	args = append(args, fullImage)

	// Run the container
	runCmd := exec.CommandContext(ctx, "docker", args...)
	if output, err := runCmd.CombinedOutput(); err != nil {
		// If container name already exists, try to stop and remove it first
		if strings.Contains(string(output), "already in use") {
			stopCmd := exec.CommandContext(ctx, "docker", "stop", container.Name)
			stopCmd.Run()
			rmCmd := exec.CommandContext(ctx, "docker", "rm", container.Name)
			rmCmd.Run()

			// Retry the run command
			runCmd = exec.CommandContext(ctx, "docker", args...)
			if output, err := runCmd.CombinedOutput(); err != nil {
				return fmt.Errorf("failed to start container: %w, output: %s", err, string(output))
			}
		} else {
			return fmt.Errorf("failed to start container: %w, output: %s", err, string(output))
		}
	}

	return nil
}
