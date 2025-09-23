import React, { useEffect, useState } from 'react';
import { Loading } from '@carbon/react';
import { LoginForm } from './LoginForm';
import { useAuth } from '../hooks/useAuth';

interface AuthGuardProps {
  children: React.ReactNode;
}

export function AuthGuard({ children }: AuthGuardProps) {
  const { user, login, loading, error, checkAuth } = useAuth();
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

  if (initializing || loading) {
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

  return (
    <div className="min-h-screen bg-gray-50">
      {children}
    </div>
  );
}