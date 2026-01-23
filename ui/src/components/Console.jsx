import React, { useState, useEffect } from 'react';
import { Link } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';

const Console = () => {
  const { logout, user, apiCall } = useAuth();
  const [profileData, setProfileData] = useState(null);
  const [protectedData, setProtectedData] = useState(null);
  const [loading, setLoading] = useState(false);
  const [loadingProtected, setLoadingProtected] = useState(false);

  useEffect(() => {
    fetchProfileData();
  }, []);

  const fetchProfileData = async () => {
    setLoading(true);
    try {
      const response = await apiCall('http://localhost:9001/api/profile');
      if (response.ok) {
        const data = await response.json();
        setProfileData(data);
      }
    } catch (error) {
      console.error('Error fetching profile:', error);
    }
    setLoading(false);
  };

  const fetchProtectedData = async () => {
    setLoadingProtected(true);
    try {
      const response = await apiCall('http://localhost:9001/api/protected');
      if (response.ok) {
        const data = await response.json();
        setProtectedData(data);
      }
    } catch (error) {
      console.error('Error fetching protected data:', error);
    }
    setLoadingProtected(false);
  };

  return (
    <div className="console min-vh-100 bg-light">
      <nav className="navbar navbar-expand-lg navbar-dark bg-primary">
        <div className="container-fluid">
          <Link className="navbar-brand" to="/console">
            <i className="bi bi-grid-fill me-2"></i>
            Console
          </Link>
          <button className="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#consoleNav">
            <span className="navbar-toggler-icon"></span>
          </button>
          <div className="collapse navbar-collapse" id="consoleNav">
            <ul className="navbar-nav ms-auto">
              <li className="nav-item">
                <span className="navbar-text text-white me-3">
                  <i className="bi bi-person-circle me-1"></i>
                  Welcome, {user?.username}!
                </span>
              </li>
              <li className="nav-item">
                <Link to="/" className="btn btn-outline-light me-2">
                  <i className="bi bi-house-door me-1"></i>
                  Home
                </Link>
              </li>
              <li className="nav-item">
                <button onClick={logout} className="btn btn-danger">
                  <i className="bi bi-box-arrow-right me-1"></i>
                  Logout
                </button>
              </li>
            </ul>
          </div>
        </div>
      </nav>

      <main className="container-fluid py-4">
        <div className="row">
          <div className="col-12">
            <div className="d-flex justify-content-between align-items-center mb-4">
              <h1 className="h2">
                <i className="bi bi-speedometer2 me-2"></i>
                Dashboard
              </h1>
              <span className="badge bg-success">Active</span>
            </div>
            <p className="text-muted mb-4">Welcome to your protected console area.</p>
          </div>
        </div>

        <div className="row g-4">
          <div className="col-lg-6">
            <div className="card shadow-sm h-100">
              <div className="card-header bg-primary text-white">
                <h5 className="mb-0">
                  <i className="bi bi-person-badge me-2"></i>
                  Profile Information
                </h5>
              </div>
              <div className="card-body">
                {loading ? (
                  <div className="text-center py-5">
                    <div className="spinner-border text-primary" role="status">
                      <span className="visually-hidden">Loading...</span>
                    </div>
                    <p className="mt-2 text-muted">Loading profile...</p>
                  </div>
                ) : profileData ? (
                  <div className="profile-data">
                    <div className="mb-3">
                      <label className="form-label fw-bold text-muted small">USER ID</label>
                      <div className="border rounded p-2 bg-light">
                        <i className="bi bi-hash text-primary me-2"></i>
                        {profileData.user_id}
                      </div>
                    </div>
                    <div className="mb-3">
                      <label className="form-label fw-bold text-muted small">USERNAME</label>
                      <div className="border rounded p-2 bg-light">
                        <i className="bi bi-person text-success me-2"></i>
                        {profileData.username}
                      </div>
                    </div>
                    <div className="mb-0">
                      <label className="form-label fw-bold text-muted small">MESSAGE</label>
                      <div className="alert alert-info mb-0">
                        <i className="bi bi-info-circle me-2"></i>
                        {profileData.message}
                      </div>
                    </div>
                  </div>
                ) : (
                  <div className="alert alert-warning" role="alert">
                    <i className="bi bi-exclamation-triangle me-2"></i>
                    No profile data available
                  </div>
                )}
              </div>
            </div>
          </div>

          <div className="col-lg-6">
            <div className="card shadow-sm h-100">
              <div className="card-header bg-success text-white">
                <h5 className="mb-0">
                  <i className="bi bi-shield-lock me-2"></i>
                  Protected Data
                </h5>
              </div>
              <div className="card-body">
                <p className="text-muted mb-3">Fetch secure data from the protected API endpoint.</p>
                <button
                  onClick={fetchProtectedData}
                  className="btn btn-success w-100 mb-3"
                  disabled={loadingProtected}
                >
                  {loadingProtected ? (
                    <>
                      <span className="spinner-border spinner-border-sm me-2" role="status" aria-hidden="true"></span>
                      Loading...
                    </>
                  ) : (
                    <>
                      <i className="bi bi-download me-2"></i>
                      Fetch Protected Data
                    </>
                  )}
                </button>

                {protectedData && (
                  <div className="protected-data">
                    <div className="mb-3">
                      <label className="form-label fw-bold text-muted small">MESSAGE</label>
                      <div className="alert alert-success mb-0">
                        <i className="bi bi-check-circle me-2"></i>
                        {protectedData.message}
                      </div>
                    </div>
                    <div className="mb-0">
                      <label className="form-label fw-bold text-muted small">DATA</label>
                      <div className="border rounded p-3 bg-light">
                        <pre className="mb-0 text-dark">{protectedData.data}</pre>
                      </div>
                    </div>
                  </div>
                )}
              </div>
            </div>
          </div>
        </div>

        <div className="row mt-4">
          <div className="col-md-4 mb-3">
            <Link to="/projects" className="text-decoration-none">
              <div className="card shadow-sm text-center h-100 hover-shadow">
                <div className="card-body">
                  <i className="bi bi-folder2-open display-4 text-primary mb-3"></i>
                  <h5 className="card-title">Projects</h5>
                  <p className="card-text text-muted">Manage your projects and containers</p>
                  <span className="btn btn-outline-primary">View Projects</span>
                </div>
              </div>
            </Link>
          </div>
          <div className="col-md-4 mb-3">
            <div className="card shadow-sm text-center h-100">
              <div className="card-body">
                <i className="bi bi-gear-fill display-4 text-success mb-3"></i>
                <h5 className="card-title">Settings</h5>
                <p className="card-text text-muted">Configure your account settings</p>
                <button className="btn btn-outline-success">Configure</button>
              </div>
            </div>
          </div>
          <div className="col-md-4 mb-3">
            <div className="card shadow-sm text-center h-100">
              <div className="card-body">
                <i className="bi bi-life-preserver display-4 text-info mb-3"></i>
                <h5 className="card-title">Support</h5>
                <p className="card-text text-muted">Get help and documentation</p>
                <button className="btn btn-outline-info">Get Help</button>
              </div>
            </div>
          </div>
        </div>
      </main>
    </div>
  );
};

export default Console;