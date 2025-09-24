import { ReactNode, useEffect, useState } from 'react';
import { Loading } from '@carbon/react';
import { AutheliaLoginForm } from './AutheliaLoginForm';
import { useAutheliaAuthContext } from '../context/AutheliaAuthContext';

interface AutheliaAuthGuardProps {
  children: ReactNode;
}

export function AutheliaAuthGuard({ children }: AutheliaAuthGuardProps) {
  const { user, login, loading, error, checkAuth } = useAutheliaAuthContext();
  const [initializing, setInitializing] = useState(true);

  useEffect(() => {
    const initAuth = async () => {
      try {
        await checkAuth();
      } catch (error) {
        console.error('Auth check failed:', error);
      } finally {
        setInitializing(false);
      }
    };

    initAuth();
  }, [checkAuth]);

  if (initializing) {
    return (
      <div className="min-h-screen flex items-center justify-center">
        <Loading description="Loading..." />
      </div>
    );
  }

  if (!user) {
    return (
      <AutheliaLoginForm
        onLogin={login}
        loading={loading}
        error={error || undefined}
      />
    );
  }

  return <>{children}</>;
}
