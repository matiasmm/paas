import React from 'react';
import { Link } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';

const Landing = () => {
  const { isAuthenticated, logout, user } = useAuth();

  return (
    <div className="landing">
      <nav className="navbar navbar-expand-lg navbar-dark bg-dark">
        <div className="container-fluid">
          <Link className="navbar-brand" to="/">
            <i className="bi bi-box-seam me-2"></i>
            Our Platform
          </Link>
          <button className="navbar-toggler" type="button" data-bs-toggle="collapse" data-bs-target="#navbarNav">
            <span className="navbar-toggler-icon"></span>
          </button>
          <div className="collapse navbar-collapse" id="navbarNav">
            <ul className="navbar-nav ms-auto">
              {isAuthenticated ? (
                <>
                  <li className="nav-item">
                    <span className="navbar-text me-3">Hello, {user?.username}!</span>
                  </li>
                  <li className="nav-item">
                    <Link to="/console" className="btn btn-primary me-2">
                      <i className="bi bi-grid-fill me-1"></i>
                      Console
                    </Link>
                  </li>
                  <li className="nav-item">
                    <button onClick={logout} className="btn btn-outline-light">
                      <i className="bi bi-box-arrow-right me-1"></i>
                      Logout
                    </button>
                  </li>
                </>
              ) : (
                <li className="nav-item">
                  <Link to="/login" className="btn btn-primary">
                    <i className="bi bi-box-arrow-in-right me-1"></i>
                    Login
                  </Link>
                </li>
              )}
            </ul>
          </div>
        </div>
      </nav>

      <main className="container-fluid px-4 mt-5">
        <div className="row justify-content-center">
          <div className="col-lg-8 text-center">
            <h1 className="display-4 mb-4">Welcome to Our Platform</h1>
            <p className="lead text-muted mb-5">Access the console to manage your account and resources.</p>
          </div>
        </div>

        {!isAuthenticated && (
          <div className="row justify-content-center">
            <div className="col-lg-6">
              <div className="card shadow-sm">
                <div className="card-body text-center p-5">
                  <i className="bi bi-rocket-takeoff display-1 text-primary mb-3"></i>
                  <h3 className="card-title mb-3">Get Started</h3>
                  <p className="card-text mb-4">Login to access your console and manage your account.</p>
                  <Link to="/login" className="btn btn-primary btn-lg">
                    <i className="bi bi-box-arrow-in-right me-2"></i>
                    Login Now
                  </Link>
                </div>
              </div>
            </div>
          </div>
        )}

        {isAuthenticated && (
          <div className="row g-4">
            <div className="col-md-4">
              <div className="card h-100 shadow-sm">
                <div className="card-body text-center">
                  <i className="bi bi-speedometer2 display-4 text-primary mb-3"></i>
                  <h5 className="card-title">Dashboard</h5>
                  <p className="card-text">View your metrics and analytics in real-time.</p>
                </div>
              </div>
            </div>
            <div className="col-md-4">
              <div className="card h-100 shadow-sm">
                <div className="card-body text-center">
                  <i className="bi bi-gear-fill display-4 text-success mb-3"></i>
                  <h5 className="card-title">Settings</h5>
                  <p className="card-text">Configure your account preferences and settings.</p>
                </div>
              </div>
            </div>
            <div className="col-md-4">
              <div className="card h-100 shadow-sm">
                <div className="card-body text-center">
                  <i className="bi bi-file-earmark-text display-4 text-info mb-3"></i>
                  <h5 className="card-title">Documentation</h5>
                  <p className="card-text">Learn more about platform features and capabilities.</p>
                </div>
              </div>
            </div>
          </div>
        )}
      </main>
    </div>
  );
};

export default Landing;