package kubernetes

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

type Service struct {
	repository *Repository
}

func NewService(repository *Repository) *Service {
	return &Service{
		repository: repository,
	}
}

func (s *Service) ExecuteKubectlCommand(req KubectlRequest) (*KubectlResponse, error) {
	// Security: validate command to prevent arbitrary command execution
	if !s.isValidKubectlCommand(req.Command) {
		return &KubectlResponse{
			Command:    req.Command,
			Error:      "Invalid or unsafe kubectl command",
			ExitCode:   1,
			ExecutedAt: time.Now().Format(time.RFC3339),
		}, fmt.Errorf("invalid command")
	}

	// Build kubectl command
	args := []string{req.Command}
	
	// Add namespace if specified
	if req.Namespace != "" {
		args = append(args, "-n", req.Namespace)
	}
	
	// Add additional arguments
	args = append(args, req.Args...)
	
	// Add flags
	for key, value := range req.Flags {
		if value == "" {
			args = append(args, "--"+key)
		} else {
			args = append(args, "--"+key+"="+value)
		}
	}

	// Execute kubectl command with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "kubectl", args...)
	output, err := cmd.CombinedOutput()

	response := &KubectlResponse{
		Command:    fmt.Sprintf("kubectl %s", strings.Join(args, " ")),
		Output:     string(output),
		ExecutedAt: time.Now().Format(time.RFC3339),
	}

	if err != nil {
		response.Error = err.Error()
		if exitError, ok := err.(*exec.ExitError); ok {
			response.ExitCode = exitError.ExitCode()
		} else {
			response.ExitCode = 1
		}
		return response, err
	}

	response.ExitCode = 0
	return response, nil
}

func (s *Service) GetClusterInfo() map[string]interface{} {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Get cluster info
	cmd := exec.CommandContext(ctx, "kubectl", "cluster-info")
	clusterOutput, clusterErr := cmd.CombinedOutput()

	// Get version info
	cmd = exec.CommandContext(ctx, "kubectl", "version", "--short")
	versionOutput, versionErr := cmd.CombinedOutput()

	response := map[string]interface{}{
		"cluster_info": map[string]interface{}{
			"output": string(clusterOutput),
			"error":  s.getErrorString(clusterErr),
		},
		"version": map[string]interface{}{
			"output": string(versionOutput),
			"error":  s.getErrorString(versionErr),
		},
		"timestamp": time.Now().Format(time.RFC3339),
	}

	return response
}

func (s *Service) GetNamespaces() (*KubectlResponse, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "kubectl", "get", "namespaces", "-o", "wide")
	output, err := cmd.CombinedOutput()

	response := &KubectlResponse{
		Command:    "kubectl get namespaces -o wide",
		Output:     string(output),
		ExecutedAt: time.Now().Format(time.RFC3339),
	}

	if err != nil {
		response.Error = err.Error()
		if exitError, ok := err.(*exec.ExitError); ok {
			response.ExitCode = exitError.ExitCode()
		} else {
			response.ExitCode = 1
		}
		return response, err
	}

	response.ExitCode = 0
	return response, nil
}

// isValidKubectlCommand validates that the command is safe to execute
func (s *Service) isValidKubectlCommand(command string) bool {
	allowedCommands := map[string]bool{
		"get":      true,
		"describe": true,
		"logs":     true,
		"explain":  true,
		"api-resources": true,
		"api-versions":  true,
		"cluster-info":  true,
		"version":       true,
		"config":        true,
	}
	
	// Only allow read-only commands for security
	parts := strings.Fields(strings.ToLower(command))
	if len(parts) == 0 {
		return false
	}
	
	return allowedCommands[parts[0]]
}

// getErrorString safely converts error to string
func (s *Service) getErrorString(err error) string {
	if err != nil {
		return err.Error()
	}
	return ""
}