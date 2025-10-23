import { useState, useEffect } from 'react';
import { api } from '../services/api';
import type { StatusResponse } from '../types/api';
import '../components/Table.css';

export default function Dashboard() {
  const [status, setStatus] = useState<StatusResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const fetchStatus = async () => {
    try {
      setLoading(true);
      setError(null);
      const data = await api.getStatus();
      setStatus(data);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to fetch status');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchStatus();
  }, []);

  if (loading) {
    return <div className="loading">Loading system status...</div>;
  }

  if (error) {
    return (
      <div>
        <div className="error">Error: {error}</div>
        <button onClick={fetchStatus} className="primary">
          Retry
        </button>
      </div>
    );
  }

  return (
    <div>
      <div className="page-header">
        <h1>Dashboard</h1>
        <button onClick={fetchStatus} className="secondary">
          Refresh
        </button>
      </div>

      <div className="section">
        <h2>Pong Services</h2>
        <table>
          <thead>
            <tr>
              <th>Name</th>
              <th>Route</th>
              <th>URL</th>
            </tr>
          </thead>
          <tbody>
            {status?.pong_services.map((service) => (
              <tr key={service.name}>
                <td>{service.name}</td>
                <td>{service.route}</td>
                <td>{service.url}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <div className="section">
        <h2>Ping Clients</h2>
        <table>
          <thead>
            <tr>
              <th>Client ID</th>
              <th>Callback URL</th>
            </tr>
          </thead>
          <tbody>
            {status?.ping_clients.map((client) => (
              <tr key={client.client_id}>
                <td>{client.client_id}</td>
                <td>{client.callback_url}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
