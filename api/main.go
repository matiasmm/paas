package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	_ "github.com/mattn/go-sqlite3"
	ginSwagger "github.com/swaggo/gin-swagger"
	swaggerFiles "github.com/swaggo/files"
	"golang.org/x/crypto/bcrypt"

	_ "api/docs"
	"api/internal/kubernetes"
	"api/internal/projects"
)

// @title PaaS Platform API
// @version 1.0
// @description A Platform-as-a-Service REST API with JWT authentication, project management, and Docker container deployment
// @host localhost:9001
// @BasePath /api
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Password string `json:"-"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required" example:"admin"`
	Password string `json:"password" binding:"required" example:"admin123"`
}

type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

var db *sql.DB
var jwtSecret = []byte("your-secret-key")

func main() {
	var err error
	db, err = sql.Open("sqlite3", "./auth.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	initDatabase()

	// Initialize projects database schema
	if err := projects.InitDatabase(db); err != nil {
		log.Fatal("Failed to initialize projects database:", err)
	}

	// Initialize Kubernetes components
	kubernetesRepo := kubernetes.NewRepository()
	kubernetesService := kubernetes.NewService(kubernetesRepo)
	kubernetesHandler := kubernetes.NewHandler(kubernetesService)

	// Initialize Projects components
	projectsRepo := projects.NewRepository(db)
	projectsService := projects.NewService(projectsRepo)
	projectsHandler := projects.NewHandler(projectsService)

	r := gin.Default()

	r.Use(corsMiddleware())

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("/api")
	{
		api.POST("/login", loginHandler)

		protected := api.Group("/")
		protected.Use(authMiddleware())
		{
			protected.GET("/profile", profileHandler)
			protected.GET("/protected", protectedHandler)

			// Kubernetes endpoints
			protected.POST("/kubectl", kubernetesHandler.KubectlHandler)
			protected.GET("/cluster-info", kubernetesHandler.ClusterInfoHandler)
			protected.GET("/namespaces", kubernetesHandler.NamespacesHandler)

			// Projects endpoints
			protected.POST("/projects", projectsHandler.CreateProject)
			protected.GET("/projects", projectsHandler.GetProjects)
			protected.GET("/projects/:id", projectsHandler.GetProject)
			protected.PUT("/projects/:id", projectsHandler.UpdateProject)
			protected.DELETE("/projects/:id", projectsHandler.DeleteProject)

			// Project environment variables endpoints
			protected.POST("/projects/:id/env-vars", projectsHandler.AddProjectEnvVar)
			protected.GET("/projects/:id/env-vars", projectsHandler.GetProjectEnvVars)
			protected.PUT("/projects/:id/env-vars/:envId", projectsHandler.UpdateProjectEnvVar)
			protected.DELETE("/projects/:id/env-vars/:envId", projectsHandler.DeleteProjectEnvVar)

			// Container endpoints
			protected.POST("/projects/:id/containers", projectsHandler.CreateContainer)
			protected.GET("/projects/:id/containers", projectsHandler.GetContainers)
			protected.GET("/containers/:containerId", projectsHandler.GetContainer)
			protected.PUT("/containers/:containerId", projectsHandler.UpdateContainer)
			protected.DELETE("/containers/:containerId", projectsHandler.DeleteContainer)
			protected.POST("/containers/:containerId/deploy", projectsHandler.DeployContainer)

			// Container environment variables endpoints
			protected.POST("/containers/:containerId/env-vars", projectsHandler.AddContainerEnvVar)
			protected.GET("/containers/:containerId/env-vars", projectsHandler.GetContainerEnvVars)
			protected.PUT("/containers/:containerId/env-vars/:envId", projectsHandler.UpdateContainerEnvVar)
			protected.DELETE("/containers/:containerId/env-vars/:envId", projectsHandler.DeleteContainerEnvVar)
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "9001"
	}

	fmt.Printf("Server running on port %s\n", port)
	fmt.Printf("Swagger UI available at: http://localhost:%s/swagger/index.html\n", port)
	r.Run(":" + port)
}

func corsMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "http://localhost:9000")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})
}

func initDatabase() {
	createUsersTable := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	_, err := db.Exec(createUsersTable)
	if err != nil {
		log.Fatal(err)
	}

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	db.Exec("INSERT OR IGNORE INTO users (username, password) VALUES (?, ?)", "admin", string(hashedPassword))
}

// @Summary Login
// @Description Authenticate user and return JWT token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Login credentials"
// @Success 200 {object} LoginResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Router /login [post]
func loginHandler(c *gin.Context) {
	var loginReq LoginRequest
	if err := c.ShouldBindJSON(&loginReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	var user User
	var hashedPassword string
	err := db.QueryRow("SELECT id, username, password FROM users WHERE username = ?", loginReq.Username).
		Scan(&user.ID, &user.Username, &hashedPassword)
	
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(loginReq.Password))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":  user.ID,
		"username": user.Username,
		"exp":      time.Now().Add(time.Hour * 24).Unix(),
	})

	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error generating token"})
		return
	}

	response := LoginResponse{
		Token: tokenString,
		User:  user,
	}

	c.JSON(http.StatusOK, response)
}

func authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}

		bearerToken := strings.Split(authHeader, " ")
		if len(bearerToken) != 2 {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization header"})
			c.Abort()
			return
		}

		token, err := jwt.Parse(bearerToken[1], func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return jwtSecret, nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token claims"})
			c.Abort()
			return
		}

		c.Set("user_id", int(claims["user_id"].(float64)))
		c.Set("username", claims["username"].(string))

		c.Next()
	}
}

// @Summary Get Profile
// @Description Get current user profile information
// @Tags user
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} ErrorResponse
// @Router /profile [get]
func profileHandler(c *gin.Context) {
	userID, _ := c.Get("user_id")
	username, _ := c.Get("username")

	response := gin.H{
		"user_id":  userID,
		"username": username,
		"message":  "Profile data",
	}

	c.JSON(http.StatusOK, response)
}

// @Summary Get Protected Data
// @Description Get protected data (requires authentication)
// @Tags data
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} ErrorResponse
// @Router /protected [get]
func protectedHandler(c *gin.Context) {
	response := gin.H{
		"message": "This is a protected endpoint",
		"data":    "Secret data only for authenticated users",
	}

	c.JSON(http.StatusOK, response)
}