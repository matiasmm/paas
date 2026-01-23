package projects

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// CreateProject godoc
// @Summary Create a new project
// @Description Create a new project with optional environment variables
// @Tags projects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateProjectRequest true "Project details"
// @Success 201 {object} ProjectWithEnvVars
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /projects [post]
func (h *Handler) CreateProject(c *gin.Context) {
	var req CreateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")
	project, err := h.service.CreateProject(&req, userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create project", "details": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, project)
}

// GetProjects godoc
// @Summary Get all projects
// @Description Get all projects for the authenticated user
// @Tags projects
// @Produce json
// @Security BearerAuth
// @Success 200 {array} Project
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /projects [get]
func (h *Handler) GetProjects(c *gin.Context) {
	userID, _ := c.Get("user_id")
	projects, err := h.service.GetProjects(userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get projects", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, projects)
}

// GetProject godoc
// @Summary Get a project by ID
// @Description Get a project by ID with full details including containers and environment variables
// @Tags projects
// @Produce json
// @Security BearerAuth
// @Param id path int true "Project ID"
// @Success 200 {object} ProjectDetail
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /projects/{id} [get]
func (h *Handler) GetProject(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	userID, _ := c.Get("user_id")
	project, err := h.service.GetProjectDetail(id, userID.(int))
	if err != nil {
		if err.Error() == "project not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Project not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get project", "details": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, project)
}

// UpdateProject godoc
// @Summary Update a project
// @Description Update a project's details
// @Tags projects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Project ID"
// @Param request body UpdateProjectRequest true "Project details"
// @Success 200 {object} Project
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /projects/{id} [put]
func (h *Handler) UpdateProject(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	var req UpdateProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")
	project, err := h.service.UpdateProject(id, &req, userID.(int))
	if err != nil {
		if err.Error() == "project not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Project not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update project", "details": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, project)
}

// DeleteProject godoc
// @Summary Delete a project
// @Description Delete a project and all its containers
// @Tags projects
// @Security BearerAuth
// @Param id path int true "Project ID"
// @Success 204
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /projects/{id} [delete]
func (h *Handler) DeleteProject(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	userID, _ := c.Get("user_id")
	if err := h.service.DeleteProject(id, userID.(int)); err != nil {
		if err.Error() == "project not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Project not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete project", "details": err.Error()})
		}
		return
	}

	c.Status(http.StatusNoContent)
}

// AddProjectEnvVar godoc
// @Summary Add environment variable to project
// @Description Add a new environment variable to a project
// @Tags projects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Project ID"
// @Param request body EnvVarRequest true "Environment variable"
// @Success 201 {object} ProjectEnvVar
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /projects/{id}/env-vars [post]
func (h *Handler) AddProjectEnvVar(c *gin.Context) {
	projectID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	var req EnvVarRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")
	envVar, err := h.service.AddProjectEnvVar(projectID, &req, userID.(int))
	if err != nil {
		if err.Error() == "project not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Project not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add env var", "details": err.Error()})
		}
		return
	}

	c.JSON(http.StatusCreated, envVar)
}

// GetProjectEnvVars godoc
// @Summary Get project environment variables
// @Description Get all environment variables for a project
// @Tags projects
// @Produce json
// @Security BearerAuth
// @Param id path int true "Project ID"
// @Success 200 {array} ProjectEnvVar
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /projects/{id}/env-vars [get]
func (h *Handler) GetProjectEnvVars(c *gin.Context) {
	projectID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	userID, _ := c.Get("user_id")
	envVars, err := h.service.GetProjectEnvVars(projectID, userID.(int))
	if err != nil {
		if err.Error() == "project not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Project not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get env vars", "details": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, envVars)
}

// UpdateProjectEnvVar godoc
// @Summary Update project environment variable
// @Description Update an environment variable for a project
// @Tags projects
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Project ID"
// @Param envId path int true "Env Var ID"
// @Param request body EnvVarRequest true "Environment variable"
// @Success 200 {object} ProjectEnvVar
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /projects/{id}/env-vars/{envId} [put]
func (h *Handler) UpdateProjectEnvVar(c *gin.Context) {
	projectID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	envVarID, err := strconv.Atoi(c.Param("envId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid env var ID"})
		return
	}

	var req EnvVarRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")
	envVar, err := h.service.UpdateProjectEnvVar(projectID, envVarID, &req, userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update env var", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, envVar)
}

// DeleteProjectEnvVar godoc
// @Summary Delete project environment variable
// @Description Delete an environment variable from a project
// @Tags projects
// @Security BearerAuth
// @Param id path int true "Project ID"
// @Param envId path int true "Env Var ID"
// @Success 204
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /projects/{id}/env-vars/{envId} [delete]
func (h *Handler) DeleteProjectEnvVar(c *gin.Context) {
	projectID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	envVarID, err := strconv.Atoi(c.Param("envId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid env var ID"})
		return
	}

	userID, _ := c.Get("user_id")
	if err := h.service.DeleteProjectEnvVar(projectID, envVarID, userID.(int)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete env var", "details": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

// CreateContainer godoc
// @Summary Create a new container
// @Description Create a new container in a project with optional environment variables
// @Tags containers
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Project ID"
// @Param request body CreateContainerRequest true "Container details"
// @Success 201 {object} ContainerWithEnvVars
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /projects/{id}/containers [post]
func (h *Handler) CreateContainer(c *gin.Context) {
	projectID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	var req CreateContainerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")
	container, err := h.service.CreateContainer(projectID, &req, userID.(int))
	if err != nil {
		if err.Error() == "project not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Project not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create container", "details": err.Error()})
		}
		return
	}

	c.JSON(http.StatusCreated, container)
}

// GetContainers godoc
// @Summary Get containers for a project
// @Description Get all containers for a specific project
// @Tags containers
// @Produce json
// @Security BearerAuth
// @Param id path int true "Project ID"
// @Success 200 {array} ContainerWithEnvVars
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /projects/{id}/containers [get]
func (h *Handler) GetContainers(c *gin.Context) {
	projectID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid project ID"})
		return
	}

	userID, _ := c.Get("user_id")
	containers, err := h.service.GetContainersByProject(projectID, userID.(int))
	if err != nil {
		if err.Error() == "project not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Project not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get containers", "details": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, containers)
}

// GetContainer godoc
// @Summary Get a container by ID
// @Description Get a container by ID with environment variables
// @Tags containers
// @Produce json
// @Security BearerAuth
// @Param containerId path int true "Container ID"
// @Success 200 {object} ContainerWithEnvVars
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /containers/{containerId} [get]
func (h *Handler) GetContainer(c *gin.Context) {
	containerID, err := strconv.Atoi(c.Param("containerId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid container ID"})
		return
	}

	userID, _ := c.Get("user_id")
	container, err := h.service.GetContainer(containerID, userID.(int))
	if err != nil {
		if err.Error() == "container not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Container not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get container", "details": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, container)
}

// UpdateContainer godoc
// @Summary Update a container
// @Description Update a container's details
// @Tags containers
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param containerId path int true "Container ID"
// @Param request body UpdateContainerRequest true "Container details"
// @Success 200 {object} Container
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /containers/{containerId} [put]
func (h *Handler) UpdateContainer(c *gin.Context) {
	containerID, err := strconv.Atoi(c.Param("containerId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid container ID"})
		return
	}

	var req UpdateContainerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")
	container, err := h.service.UpdateContainer(containerID, &req, userID.(int))
	if err != nil {
		if err.Error() == "container not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Container not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update container", "details": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, container)
}

// DeleteContainer godoc
// @Summary Delete a container
// @Description Delete a container
// @Tags containers
// @Security BearerAuth
// @Param containerId path int true "Container ID"
// @Success 204
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /containers/{containerId} [delete]
func (h *Handler) DeleteContainer(c *gin.Context) {
	containerID, err := strconv.Atoi(c.Param("containerId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid container ID"})
		return
	}

	userID, _ := c.Get("user_id")
	if err := h.service.DeleteContainer(containerID, userID.(int)); err != nil {
		if err.Error() == "container not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Container not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete container", "details": err.Error()})
		}
		return
	}

	c.Status(http.StatusNoContent)
}

// DeployContainer godoc
// @Summary Deploy a container
// @Description Deploy a container to a target server using Docker
// @Tags containers
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param containerId path int true "Container ID"
// @Param request body DeployContainerRequest true "Deployment details"
// @Success 202 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /containers/{containerId}/deploy [post]
func (h *Handler) DeployContainer(c *gin.Context) {
	containerID, err := strconv.Atoi(c.Param("containerId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid container ID"})
		return
	}

	var req DeployContainerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")
	if err := h.service.DeployContainer(containerID, req.TargetServer, userID.(int)); err != nil {
		if err.Error() == "container not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Container not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to deploy container", "details": err.Error()})
		}
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"message": "Container deployment started",
		"container_id": containerID,
	})
}

// AddContainerEnvVar godoc
// @Summary Add environment variable to container
// @Description Add a new environment variable to a container
// @Tags containers
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param containerId path int true "Container ID"
// @Param request body EnvVarRequest true "Environment variable"
// @Success 201 {object} ContainerEnvVar
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /containers/{containerId}/env-vars [post]
func (h *Handler) AddContainerEnvVar(c *gin.Context) {
	containerID, err := strconv.Atoi(c.Param("containerId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid container ID"})
		return
	}

	var req EnvVarRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")
	envVar, err := h.service.AddContainerEnvVar(containerID, &req, userID.(int))
	if err != nil {
		if err.Error() == "container not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Container not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add env var", "details": err.Error()})
		}
		return
	}

	c.JSON(http.StatusCreated, envVar)
}

// GetContainerEnvVars godoc
// @Summary Get container environment variables
// @Description Get all environment variables for a container
// @Tags containers
// @Produce json
// @Security BearerAuth
// @Param containerId path int true "Container ID"
// @Success 200 {array} ContainerEnvVar
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /containers/{containerId}/env-vars [get]
func (h *Handler) GetContainerEnvVars(c *gin.Context) {
	containerID, err := strconv.Atoi(c.Param("containerId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid container ID"})
		return
	}

	userID, _ := c.Get("user_id")
	envVars, err := h.service.GetContainerEnvVars(containerID, userID.(int))
	if err != nil {
		if err.Error() == "container not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Container not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get env vars", "details": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, envVars)
}

// UpdateContainerEnvVar godoc
// @Summary Update container environment variable
// @Description Update an environment variable for a container
// @Tags containers
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param containerId path int true "Container ID"
// @Param envId path int true "Env Var ID"
// @Param request body EnvVarRequest true "Environment variable"
// @Success 200 {object} ContainerEnvVar
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /containers/{containerId}/env-vars/{envId} [put]
func (h *Handler) UpdateContainerEnvVar(c *gin.Context) {
	containerID, err := strconv.Atoi(c.Param("containerId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid container ID"})
		return
	}

	envVarID, err := strconv.Atoi(c.Param("envId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid env var ID"})
		return
	}

	var req EnvVarRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")
	envVar, err := h.service.UpdateContainerEnvVar(containerID, envVarID, &req, userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update env var", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, envVar)
}

// DeleteContainerEnvVar godoc
// @Summary Delete container environment variable
// @Description Delete an environment variable from a container
// @Tags containers
// @Security BearerAuth
// @Param containerId path int true "Container ID"
// @Param envId path int true "Env Var ID"
// @Success 204
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /containers/{containerId}/env-vars/{envId} [delete]
func (h *Handler) DeleteContainerEnvVar(c *gin.Context) {
	containerID, err := strconv.Atoi(c.Param("containerId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid container ID"})
		return
	}

	envVarID, err := strconv.Atoi(c.Param("envId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid env var ID"})
		return
	}

	userID, _ := c.Get("user_id")
	if err := h.service.DeleteContainerEnvVar(containerID, envVarID, userID.(int)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete env var", "details": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}
