import React, { useState, useEffect } from 'react';
import { Link, useParams } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';

const ProjectDetail = () => {
  const { id } = useParams();
  const { apiCall } = useAuth();
  const [project, setProject] = useState(null);
  const [loading, setLoading] = useState(true);
  const [showContainerModal, setShowContainerModal] = useState(false);
  const [newContainer, setNewContainer] = useState({
    name: '',
    docker_repository: 'docker.io',
    image: '',
    tag: 'latest',
    port: '',
    target_server: '',
    env_vars: [],
  });
  const [envVar, setEnvVar] = useState({ key: '', value: '' });

  useEffect(() => {
    fetchProject();
  }, [id]);

  const fetchProject = async () => {
    setLoading(true);
    try {
      const response = await apiCall(`http://localhost:9001/api/projects/${id}`);
      if (response.ok) {
        const data = await response.json();
        setProject(data);
      }
    } catch (error) {
      console.error('Error fetching project:', error);
    }
    setLoading(false);
  };

  const handleCreateContainer = async (e) => {
    e.preventDefault();
    try {
      const containerData = { ...newContainer };
      if (containerData.port) {
        containerData.port = parseInt(containerData.port);
      }
      const response = await apiCall(`http://localhost:9001/api/projects/${id}/containers`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(containerData),
      });
      if (response.ok) {
        setShowContainerModal(false);
        setNewContainer({
          name: '',
          docker_repository: 'docker.io',
          image: '',
          tag: 'latest',
          port: '',
          target_server: '',
          env_vars: [],
        });
        setEnvVar({ key: '', value: '' });
        fetchProject();
      }
    } catch (error) {
      console.error('Error creating container:', error);
    }
  };

  const handleDeployContainer = async (containerId) => {
    const targetServer = prompt('Enter target server (leave empty to use container default):');
    if (targetServer === null) return;

    try {
      const response = await apiCall(`http://localhost:9001/api/containers/${containerId}/deploy`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ target_server: targetServer || undefined }),
      });
      if (response.ok) {
        alert('Deployment started! Check back in a moment.');
        setTimeout(fetchProject, 2000);
      }
    } catch (error) {
      console.error('Error deploying container:', error);
    }
  };

  const handleDeleteContainer = async (containerId) => {
    if (!window.confirm('Are you sure you want to delete this container?')) return;
    try {
      const response = await apiCall(`http://localhost:9001/api/containers/${containerId}`, {
        method: 'DELETE',
      });
      if (response.ok || response.status === 204) {
        fetchProject();
      }
    } catch (error) {
      console.error('Error deleting container:', error);
    }
  };

  const addEnvVar = () => {
    if (envVar.key && envVar.value) {
      setNewContainer({
        ...newContainer,
        env_vars: [...newContainer.env_vars, { ...envVar }],
      });
      setEnvVar({ key: '', value: '' });
    }
  };

  const removeEnvVar = (index) => {
    setNewContainer({
      ...newContainer,
      env_vars: newContainer.env_vars.filter((_, i) => i !== index),
    });
  };

  const getStatusBadge = (status) => {
    const badges = {
      created: 'secondary',
      deploying: 'warning',
      running: 'success',
      failed: 'danger',
    };
    return badges[status] || 'secondary';
  };

  if (loading) {
    return (
      <div className="min-vh-100 bg-light d-flex align-items-center justify-content-center">
        <div className="spinner-border text-primary" role="status">
          <span className="visually-hidden">Loading...</span>
        </div>
      </div>
    );
  }

  if (!project) {
    return (
      <div className="min-vh-100 bg-light d-flex align-items-center justify-content-center">
        <div className="text-center">
          <h3>Project not found</h3>
          <Link to="/projects" className="btn btn-primary mt-3">
            Back to Projects
          </Link>
        </div>
      </div>
    );
  }

  return (
    <div className="min-vh-100 bg-light">
      <nav className="navbar navbar-expand-lg navbar-dark bg-primary">
        <div className="container-fluid">
          <Link className="navbar-brand" to="/console">
            <i className="bi bi-grid-fill me-2"></i>
            Console
          </Link>
          <div className="ms-auto">
            <Link to="/projects" className="btn btn-outline-light">
              <i className="bi bi-arrow-left me-1"></i>
              Back to Projects
            </Link>
          </div>
        </div>
      </nav>

      <main className="container-fluid px-4 py-4">
        <div className="mb-4">
          <h1 className="h2">
            <i className="bi bi-folder2-open me-2"></i>
            {project.name}
          </h1>
          <p className="text-muted">{project.description || 'No description'}</p>
        </div>

        {/* Project Environment Variables */}
        <div className="card shadow-sm mb-4">
          <div className="card-header bg-primary text-white">
            <h5 className="mb-0">
              <i className="bi bi-gear me-2"></i>
              Project Environment Variables
            </h5>
          </div>
          <div className="card-body">
            {project.env_vars && project.env_vars.length > 0 ? (
              <div className="table-responsive">
                <table className="table table-sm">
                  <thead>
                    <tr>
                      <th>Key</th>
                      <th>Value</th>
                    </tr>
                  </thead>
                  <tbody>
                    {project.env_vars.map((ev) => (
                      <tr key={ev.id}>
                        <td>
                          <code>{ev.key}</code>
                        </td>
                        <td>
                          <code>{ev.value}</code>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            ) : (
              <p className="text-muted mb-0">No environment variables configured</p>
            )}
          </div>
        </div>

        {/* Containers Section */}
        <div className="d-flex justify-content-between align-items-center mb-3">
          <h3>
            <i className="bi bi-box-seam me-2"></i>
            Containers
          </h3>
          <button
            className="btn btn-primary"
            onClick={() => setShowContainerModal(true)}
          >
            <i className="bi bi-plus-circle me-2"></i>
            Add Container
          </button>
        </div>

        {project.containers && project.containers.length > 0 ? (
          <div className="row g-4">
            {project.containers.map((container) => (
              <div key={container.id} className="col-md-6 col-lg-4">
                <div className="card shadow-sm h-100">
                  <div className="card-body">
                    <div className="d-flex justify-content-between align-items-start mb-2">
                      <h5 className="card-title mb-0">{container.name}</h5>
                      <span className={`badge bg-${getStatusBadge(container.status)}`}>
                        {container.status}
                      </span>
                    </div>
                    <p className="text-muted small mb-2">
                      <i className="bi bi-hdd-rack me-1"></i>
                      {container.docker_repository}/{container.image}:{container.tag}
                    </p>
                    {container.port && (
                      <p className="text-muted small mb-2">
                        <i className="bi bi-ethernet me-1"></i>
                        Port: {container.port}
                      </p>
                    )}
                    {container.target_server && (
                      <p className="text-muted small mb-2">
                        <i className="bi bi-server me-1"></i>
                        Server: {container.target_server}
                      </p>
                    )}
                    {container.deployment_status && (
                      <div className="alert alert-info small py-1 px-2 mb-2">
                        {container.deployment_status}
                      </div>
                    )}
                    {container.env_vars && container.env_vars.length > 0 && (
                      <p className="text-muted small mb-2">
                        <i className="bi bi-gear me-1"></i>
                        {container.env_vars.length} env var(s)
                      </p>
                    )}
                    <div className="d-flex gap-2 mt-3">
                      <button
                        className="btn btn-sm btn-success"
                        onClick={() => handleDeployContainer(container.id)}
                        disabled={container.status === 'deploying'}
                      >
                        <i className="bi bi-rocket me-1"></i>
                        Deploy
                      </button>
                      <button
                        className="btn btn-sm btn-danger"
                        onClick={() => handleDeleteContainer(container.id)}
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
        ) : (
          <div className="card shadow-sm">
            <div className="card-body text-center py-5">
              <i className="bi bi-box-seam display-1 text-muted mb-3"></i>
              <h5>No containers yet</h5>
              <p className="text-muted">Add your first container to this project</p>
              <button
                className="btn btn-primary"
                onClick={() => setShowContainerModal(true)}
              >
                <i className="bi bi-plus-circle me-2"></i>
                Add Container
              </button>
            </div>
          </div>
        )}

        {/* Create Container Modal */}
        {showContainerModal && (
          <div
            className="modal show d-block"
            style={{ backgroundColor: 'rgba(0,0,0,0.5)' }}
          >
            <div className="modal-dialog modal-lg">
              <div className="modal-content">
                <div className="modal-header">
                  <h5 className="modal-title">
                    <i className="bi bi-plus-circle me-2"></i>
                    Add New Container
                  </h5>
                  <button
                    type="button"
                    className="btn-close"
                    onClick={() => setShowContainerModal(false)}
                  ></button>
                </div>
                <form onSubmit={handleCreateContainer}>
                  <div className="modal-body">
                    <div className="mb-3">
                      <label className="form-label">Container Name *</label>
                      <input
                        type="text"
                        className="form-control"
                        value={newContainer.name}
                        onChange={(e) =>
                          setNewContainer({ ...newContainer, name: e.target.value })
                        }
                        required
                      />
                    </div>
                    <div className="row">
                      <div className="col-md-6 mb-3">
                        <label className="form-label">Docker Repository *</label>
                        <input
                          type="text"
                          className="form-control"
                          value={newContainer.docker_repository}
                          onChange={(e) =>
                            setNewContainer({
                              ...newContainer,
                              docker_repository: e.target.value,
                            })
                          }
                          placeholder="docker.io"
                          required
                        />
                      </div>
                      <div className="col-md-6 mb-3">
                        <label className="form-label">Image *</label>
                        <input
                          type="text"
                          className="form-control"
                          value={newContainer.image}
                          onChange={(e) =>
                            setNewContainer({ ...newContainer, image: e.target.value })
                          }
                          placeholder="nginx"
                          required
                        />
                      </div>
                    </div>
                    <div className="row">
                      <div className="col-md-6 mb-3">
                        <label className="form-label">Tag</label>
                        <input
                          type="text"
                          className="form-control"
                          value={newContainer.tag}
                          onChange={(e) =>
                            setNewContainer({ ...newContainer, tag: e.target.value })
                          }
                          placeholder="latest"
                        />
                      </div>
                      <div className="col-md-6 mb-3">
                        <label className="form-label">Port</label>
                        <input
                          type="number"
                          className="form-control"
                          value={newContainer.port}
                          onChange={(e) =>
                            setNewContainer({ ...newContainer, port: e.target.value })
                          }
                          placeholder="80"
                        />
                      </div>
                    </div>
                    <div className="mb-3">
                      <label className="form-label">Target Server</label>
                      <input
                        type="text"
                        className="form-control"
                        value={newContainer.target_server}
                        onChange={(e) =>
                          setNewContainer({
                            ...newContainer,
                            target_server: e.target.value,
                          })
                        }
                        placeholder="server-1"
                      />
                    </div>

                    <div className="mb-3">
                      <label className="form-label">
                        Container Environment Variables
                        <small className="text-muted ms-2">
                          (in addition to project variables)
                        </small>
                      </label>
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
                          onChange={(e) =>
                            setEnvVar({ ...envVar, value: e.target.value })
                          }
                        />
                        <button
                          type="button"
                          className="btn btn-outline-primary"
                          onClick={addEnvVar}
                        >
                          <i className="bi bi-plus"></i>
                        </button>
                      </div>
                      {newContainer.env_vars.length > 0 && (
                        <div className="border rounded p-2">
                          {newContainer.env_vars.map((ev, index) => (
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
                      onClick={() => setShowContainerModal(false)}
                    >
                      Cancel
                    </button>
                    <button type="submit" className="btn btn-primary">
                      Create Container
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

export default ProjectDetail;
