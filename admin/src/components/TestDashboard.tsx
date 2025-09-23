import { Tile, Grid, Column } from '@carbon/react';
import { useAutheliaAuth } from '../hooks/useAutheliaAuth';
import { AUTH_METHOD } from '../config/auth';

export function TestDashboard() {
  const { user, isAdmin, loading, error } = useAutheliaAuth();

  if (loading) {
    return <div>Loading...</div>;
  }

  if (error) {
    return (
      <div className="p-4">
        <h2 className="text-xl font-bold text-red-600 mb-4">Authentication Error</h2>
        <p className="text-red-500">{error}</p>
      </div>
    );
  }

  if (!user) {
    return (
      <div className="p-4">
        <h2 className="text-xl font-bold text-yellow-600 mb-4">No User Data</h2>
        <p>User is not authenticated or user data is missing.</p>
      </div>
    );
  }

  return (
    <div className="p-4">
      <h1 className="text-3xl font-bold mb-6">DCC Admin Dashboard</h1>
      
      <Grid>
        <Column lg={8} md={4} sm={2}>
          <Tile className="mb-4">
            <h2 className="text-xl font-semibold mb-3">Authentication Status</h2>
            <div className="space-y-2">
              <p><strong>Auth Method:</strong> {AUTH_METHOD}</p>
              <p><strong>Status:</strong> <span className="text-green-600">✅ Authenticated</span></p>
              <p><strong>Username:</strong> {user.username}</p>
              <p><strong>Display Name:</strong> {user.name}</p>
              <p><strong>Admin:</strong> {isAdmin ? '✅ Yes' : '❌ No'}</p>
              <p><strong>Groups:</strong> {user.groups.join(', ')}</p>
              <p><strong>Emails:</strong> {user.emails.join(', ')}</p>
            </div>
          </Tile>
        </Column>
        
        <Column lg={8} md={4} sm={2}>
          <Tile className="mb-4">
            <h2 className="text-xl font-semibold mb-3">User Data (Raw)</h2>
            <pre className="bg-gray-100 p-3 rounded text-sm overflow-x-auto">
              {JSON.stringify(user, null, 2)}
            </pre>
          </Tile>
        </Column>
      </Grid>
      
      <Grid>
        <Column lg={16} md={8} sm={4}>
          <Tile>
            <h2 className="text-xl font-semibold mb-3">Next Steps</h2>
            <ul className="list-disc pl-5 space-y-1">
              <li>Authentication is working properly ✅</li>
              <li>User data is being retrieved from Authelia ✅</li>
              <li>Admin permissions are being checked ✅</li>
              <li>Ready to implement full dashboard features</li>
            </ul>
          </Tile>
        </Column>
      </Grid>
    </div>
  );
}