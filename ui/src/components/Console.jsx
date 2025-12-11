import React, { useState, useEffect } from 'react';
import { Link } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';

const Console = () => {
  const { logout, user, apiCall } = useAuth();
  const [profileData, setProfileData] = useState(null);
  const [protectedData, setProtectedData] = useState(null);
  const [loading, setLoading] = useState(false);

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
    try {
      const response = await apiCall('http://localhost:9001/api/protected');
      if (response.ok) {
        const data = await response.json();
        setProtectedData(data);
      }
    } catch (error) {
      console.error('Error fetching protected data:', error);
    }
  };

  return (
    <div className="console">
      <nav className="console-nav">
        <h1>Console</h1>
        <div className="nav-links">
          <Link to="/" className="btn btn-secondary">Home</Link>
          <span>Welcome, {user?.username}!</span>
          <button onClick={logout} className="btn btn-danger">Logout</button>
        </div>
      </nav>

      <main className="console-content">
        <div className="dashboard">
          <h2>Dashboard</h2>
          <p>This is your protected console area.</p>

          <div className="data-section">
            <h3>Profile Information</h3>
            {loading ? (
              <p>Loading...</p>
            ) : profileData ? (
              <div className="profile-data">
                <p><strong>User ID:</strong> {profileData.user_id}</p>
                <p><strong>Username:</strong> {profileData.username}</p>
                <p><strong>Message:</strong> {profileData.message}</p>
              </div>
            ) : (
              <p>No profile data available</p>
            )}
          </div>

          <div className="data-section">
            <h3>Protected Data</h3>
            <button onClick={fetchProtectedData} className="btn btn-primary">
              Fetch Protected Data
            </button>
            {protectedData && (
              <div className="protected-data">
                <p><strong>Message:</strong> {protectedData.message}</p>
                <p><strong>Data:</strong> {protectedData.data}</p>
              </div>
            )}
          </div>
        </div>
      </main>
    </div>
  );
};

export default Console;