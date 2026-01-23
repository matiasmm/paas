package projects

import (
	"database/sql"
	"log"
)

// InitDatabase creates the necessary tables for projects and containers
func InitDatabase(db *sql.DB) error {
	// Create projects table
	createProjectsTable := `
	CREATE TABLE IF NOT EXISTS projects (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		description TEXT,
		user_id INTEGER NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);`

	if _, err := db.Exec(createProjectsTable); err != nil {
		log.Printf("Error creating projects table: %v", err)
		return err
	}

	// Create project_env_vars table
	createProjectEnvVarsTable := `
	CREATE TABLE IF NOT EXISTS project_env_vars (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		project_id INTEGER NOT NULL,
		key TEXT NOT NULL,
		value TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE,
		UNIQUE(project_id, key)
	);`

	if _, err := db.Exec(createProjectEnvVarsTable); err != nil {
		log.Printf("Error creating project_env_vars table: %v", err)
		return err
	}

	// Create containers table
	createContainersTable := `
	CREATE TABLE IF NOT EXISTS containers (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		project_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		docker_repository TEXT NOT NULL,
		image TEXT NOT NULL,
		tag TEXT DEFAULT 'latest',
		port INTEGER,
		target_server TEXT,
		status TEXT DEFAULT 'created',
		deployment_status TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
	);`

	if _, err := db.Exec(createContainersTable); err != nil {
		log.Printf("Error creating containers table: %v", err)
		return err
	}

	// Create container_env_vars table
	createContainerEnvVarsTable := `
	CREATE TABLE IF NOT EXISTS container_env_vars (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		container_id INTEGER NOT NULL,
		key TEXT NOT NULL,
		value TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (container_id) REFERENCES containers(id) ON DELETE CASCADE,
		UNIQUE(container_id, key)
	);`

	if _, err := db.Exec(createContainerEnvVarsTable); err != nil {
		log.Printf("Error creating container_env_vars table: %v", err)
		return err
	}

	// Create indexes for better query performance
	indexes := []string{
		"CREATE INDEX IF NOT EXISTS idx_projects_user_id ON projects(user_id);",
		"CREATE INDEX IF NOT EXISTS idx_project_env_vars_project_id ON project_env_vars(project_id);",
		"CREATE INDEX IF NOT EXISTS idx_containers_project_id ON containers(project_id);",
		"CREATE INDEX IF NOT EXISTS idx_container_env_vars_container_id ON container_env_vars(container_id);",
	}

	for _, index := range indexes {
		if _, err := db.Exec(index); err != nil {
			log.Printf("Error creating index: %v", err)
			return err
		}
	}

	log.Println("Projects and containers database schema initialized successfully")
	return nil
}
