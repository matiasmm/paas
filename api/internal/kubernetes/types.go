package kubernetes

// KubectlRequest represents a kubectl command request
type KubectlRequest struct {
	Command   string            `json:"command" binding:"required" example:"get pods"`
	Namespace string            `json:"namespace,omitempty" example:"default"`
	Args      []string          `json:"args,omitempty"`
	Flags     map[string]string `json:"flags,omitempty"`
}

// KubectlResponse represents the response from a kubectl command
type KubectlResponse struct {
	Command    string `json:"command"`
	Output     string `json:"output"`
	Error      string `json:"error,omitempty"`
	ExitCode   int    `json:"exit_code"`
	ExecutedAt string `json:"executed_at"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error"`
}