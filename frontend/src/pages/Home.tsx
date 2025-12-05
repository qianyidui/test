import { useEffect, useState } from 'react';
import { api } from '../lib/api';
import type { ApiError } from '../lib/api';

interface HealthResponse {
  status: string;
  message: string;
}

function Home() {
  const [health, setHealth] = useState<HealthResponse | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const fetchHealth = async () => {
      try {
        const data = await api.get<HealthResponse>('/health');
        setHealth(data);
        setError(null);
      } catch (err) {
        const apiError = err as ApiError;
        setError(apiError.message || 'Failed to fetch health status');
        setHealth(null);
      }
    };

    fetchHealth();
  }, []);

  return (
    <div>
      <h1>React + Go + MySQL Stack</h1>
      <div>
        <h2>API Health Status</h2>
        {error && <p style={{ color: 'red' }}>Error: {error}</p>}
        {health && (
          <div>
            <p>Status: {health.status}</p>
            <p>Message: {health.message}</p>
          </div>
        )}
        {!error && !health && <p>Loading...</p>}
      </div>
    </div>
  );
}

export default Home;
