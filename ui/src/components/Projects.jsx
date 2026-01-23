import React, { useState, useEffect } from 'react';
import { Link } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';

const Projects = () => {
  const { apiCall } = useAuth();
  const [projects, setProjects] = useState([]);
  const [loading, setLoading] = useState(true);
  const [showCreateModal, setShowCreateModal] = useState(false);
  const [newProject, setNewProject] = useState({ name: '', description: '', env_vars: [] });
  const [envVar, setEnvVar] = useState({ key: '', value: '' });

  useEffect(() => {
    fetchProjects();
  }, []);

  const fetchProjects = async () => {
    setLoading(true);
    try {
      const response = await apiCall('http://localhost:9001/api/projects');
      if (response.ok) {
        const data = await response.json();
        setProjects(data || []);
      }
    } catch (error) {
      console.error('Error fetching projects:', error);
    }
    setLoading(false);
  };

  const handleCreateProject = async (e) => {
    e.preventDefault();
    try {
      const response = await apiCall('http://localhost:9001/api/projects', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(newProject),
      });
      if (response.ok) {
        setShowCreateModal(false);
        setNewProject({ name: '', description: '', env_vars: [] });
        setEnvVar({ key: '', value: '' });
        fetchProjects();
      }
    } catch (error) {
      console.error('Error creating project:', error);
    }
  };

  const handleDeleteProject = async (id) => {
    if (!window.confirm('Are you sure you want to delete this project?')) return;
    try {
      const response = await apiCall(`http://localhost:9001/api/projects/${id}`, {
        method: 'DELETE',
      });
      if (response.ok || response.status === 204) {
        fetchProjects();
      }
    } catch (error) {
      console.error('Error deleting project:', error);
    }
  };

  const addEnvVar = () => {
    if (envVar.key && envVar.value) {
      setNewProject({
        ...newProject,
        env_vars: [...newProject.env_vars, { ...envVar }],
      });
      setEnvVar({ key: '', value: '' });
    }
  };

  const removeEnvVar = (index) => {
    setNewProject({
      ...newProject,
      env_vars: newProject.env_vars.filter((_, i) => i !== index),
    });
  };

  return (
    <div className="min-vh-100 bg-light">
      <nav className="navbar navbar-expand-lg navbar-dark bg-primary">
        <div className="container-fluid">
          <Link className="navbar-brand" to="/console">
            <i className="bi bi-grid-fill me-2"></i>
            Console
          </Link>
          <div className="ms-auto">
            <Link to="/console" className="btn btn-outline-light">
              <i className="bi bi-arrow-left me-1"></i>
              Back
            </Link>
          </div>
        </div>
      </nav>

      <main className="container-fluid px-4 py-4">
        <div className="d-flex justify-content-between align-items-center mb-4">
          <h1 className="h2">
            <i className="bi bi-folder2-open me-2"></i>
            Projects
          </h1>
          <button
            className="btn btn-primary"
            onClick={() => setShowCreateModal(true)}
          >
            <i className="bi bi-plus-circle me-2"></i>
            Create Project
          </button>
        </div>

        {loading ? (
          <div className="text-center py-5">
            <div className="spinner-border text-primary" role="status">
              <span className="visually-hidden">Loading...</span>
            </div>
          </div>
        ) : projects.length === 0 ? (
          <div className="card shadow-sm">
            <div className="card-body text-center py-5">
              <i className="bi bi-folder2 display-1 text-muted mb-3"></i>
              <h5>No projects yet</h5>
              <p className="text-muted">Create your first project to get started</p>
              <button
                className="btn btn-primary"
                onClick={() => setShowCreateModal(true)}
              >
                <i className="bi bi-plus-circle me-2"></i>
                Create Project
              </button>
            </div>
          </div>
        ) : (
          <div className="row g-4">
            {projects.map((project) => (
              <div key={project.id} className="col-md-6 col-lg-4">
                <div className="card shadow-sm h-100">
                  <div className="card-body">
                    <h5 className="card-title">
                      <i className="bi bi-folder2 text-primary me-2"></i>
                      {project.name}
                    </h5>
                    <p className="card-text text-muted">{project.description || 'No description'}</p>
                    <div className="text-muted small mb-3">
                      <i className="bi bi-calendar me-1"></i>
                      Created {new Date(project.created_at).toLocaleDateString()}
                    </div>
                    <div className="d-flex gap-2">
                      <Link
                        to={`/projects/${project.id}`}
                        className="btn btn-sm btn-primary"
                      >
                        <i className="bi bi-eye me-1"></i>
                        View
                      </Link>
                      <button
                        className="btn btn-sm btn-danger"
                        onClick={() => handleDeleteProject(project.id)}
                      >
                        <i className="bi bi-trash me-1"></i>
                        Delete
                      </button>
                    </div>
                  </div>
                </div>
              </div>
            ))}
          </div>
        )}

        {/* Create Project Modal */}
        {showCreateModal && (
          <div
            className="modal show d-block"
            style={{ backgroundColor: 'rgba(0,0,0,0.5)' }}
          >
            <div className="modal-dialog modal-lg">
              <div className="modal-content">
                <div className="modal-header">
                  <h5 className="modal-title">
                    <i className="bi bi-plus-circle me-2"></i>
                    Create New Project
                  </h5>
                  <button
                    type="button"
                    className="btn-close"
                    onClick={() => setShowCreateModal(false)}
                  ></button>
                </div>
                <form onSubmit={handleCreateProject}>
                  <div className="modal-body">
                    <div className="mb-3">
                      <label className="form-label">Project Name *</label>
                      <input
                        type="text"
                        className="form-control"
                        value={newProject.name}
                        onChange={(e) =>
                          setNewProject({ ...newProject, name: e.target.value })
                        }
                        required
                      />
                    </div>
                    <div className="mb-3">
                      <label className="form-label">Description</label>
                      <textarea
                        className="form-control"
                        rows="3"
                        value={newProject.description}
                        onChange={(e) =>
                          setNewProject({ ...newProject, description: e.target.value })
                        }
                      />
                    </div>

                    <div className="mb-3">
                      <label className="form-label">Environment Variables</label>
                      <div className="input-group mb-2">
                        <input
                          type="text"
                          className="form-control"
                          placeholder="Key"
                          value={envVar.key}
                          onChange={(e) => setEnvVar({ ...envVar, key: e.target.value })}
                        />
                        <input
                          type="text"
                          className="form-control"
                          placeholder="Value"
                          value={envVar.value}
                          onChange={(e) => setEnvVar({ ...envVar, value: e.target.value })}
                        />
                        <button
                          type="button"
                          className="btn btn-outline-primary"
                          onClick={addEnvVar}
                        >
                          <i className="bi bi-plus"></i>
                        </button>
                      </div>
                      {newProject.env_vars.length > 0 && (
                        <div className="border rounded p-2">
                          {newProject.env_vars.map((ev, index) => (
                            <div
                              key={index}
                              className="d-flex justify-content-between align-items-center mb-1 p-2 bg-light rounded"
                            >
                              <span>
                                <strong>{ev.key}:</strong> {ev.value}
                              </span>
                              <button
                                type="button"
                                className="btn btn-sm btn-danger"
                                onClick={() => removeEnvVar(index)}
                              >
                                <i className="bi bi-x"></i>
                              </button>
                            </div>
                          ))}
                        </div>
                      )}
                    </div>
                  </div>
                  <div className="modal-footer">
                    <button
                      type="button"
                      className="btn btn-secondary"
                      onClick={() => setShowCreateModal(false)}
                    >
                      Cancel
                    </button>
                    <button type="submit" className="btn btn-primary">
                      Create Project
                    </button>
                  </div>
                </form>
              </div>
            </div>
          </div>
        )}
      </main>
    </div>
  );
};

export default Projects;
