import { ReactNode, useEffect, useState } from 'react';
import { Loading } from '@carbon/react';
import { LoginForm } from './LoginForm';
import { useAuthContext } from '../context/AuthContext';

interface AuthGuardProps {
  children: ReactNode;
}

export function AuthGuard({ children }: AuthGuardProps) {
  const { user, login, loading, error, checkAuth } = useAuthContext();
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
      <LoginForm
        onLogin={login}
        loading={loading}
        error={error || undefined}
      />
    );
  }

  return <>{children}</>;
}
