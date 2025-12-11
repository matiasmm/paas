import React from 'react';
import { Link } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';

const Landing = () => {
  const { isAuthenticated, logout, user } = useAuth();

  return (
    <div className="landing">
      <nav className="navbar">
        <h1>Welcome to Our Platform</h1>
        <div className="nav-links">
          {isAuthenticated ? (
            <>
              <span>Hello, {user?.username}!</span>
              <Link to="/console" className="btn btn-primary">Console</Link>
              <button onClick={logout} className="btn btn-secondary">Logout</button>
            </>
          ) : (
            <Link to="/login" className="btn btn-primary">Login</Link>
          )}
        </div>
      </nav>

      <main className="main-content">
        <h2>Welcome to Our Platform</h2>
        <p>This is the landing page. Access the console to manage your account.</p>
        
        {!isAuthenticated && (
          <div className="cta">
            <h3>Get Started</h3>
            <p>Login to access your console and manage your account.</p>
            <Link to="/login" className="btn btn-primary">Login Now</Link>
          </div>
        )}
      </main>
    </div>
  );
};

export default Landing;