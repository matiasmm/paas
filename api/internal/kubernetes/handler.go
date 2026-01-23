package kubernetes

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// @Summary Execute kubectl command
// @Description Execute a kubectl command and return the output
// @Tags kubernetes
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body KubectlRequest true "Kubectl command request"
// @Success 200 {object} KubectlResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /kubectl [post]
func (h *Handler) KubectlHandler(c *gin.Context) {
	var req KubectlRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	response, err := h.service.ExecuteKubectlCommand(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response)
		return
	}

	c.JSON(http.StatusOK, response)
}

// @Summary Get Kubernetes cluster info
// @Description Get basic information about the Kubernetes cluster
// @Tags kubernetes
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /cluster-info [get]
func (h *Handler) ClusterInfoHandler(c *gin.Context) {
	response := h.service.GetClusterInfo()
	c.JSON(http.StatusOK, response)
}

// @Summary List namespaces
// @Description Get all namespaces in the cluster
// @Tags kubernetes
// @Produce json
// @Security BearerAuth
// @Success 200 {object} KubectlResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /namespaces [get]
func (h *Handler) NamespacesHandler(c *gin.Context) {
	response, err := h.service.GetNamespaces()
	if err != nil {
		c.JSON(http.StatusInternalServerError, response)
		return
	}

	c.JSON(http.StatusOK, response)
}