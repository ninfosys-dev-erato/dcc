import { useState, useCallback } from 'react';
import { authService, User, LoginCredentials } from '../lib/auth';

export interface UseAuthReturn {
  user: User | null;
  loading: boolean;
  error: string | null;
  login: (username: string, password: string, remember?: boolean) => Promise<void>;
  logout: () => Promise<void>;
  checkAuth: () => Promise<void>;
  isAdmin: boolean;
  hasGroup: (group: string) => boolean;
  hasAnyGroup: (groups: string[]) => boolean;
}

export function useAuth(): UseAuthReturn {
  const [user, setUser] = useState<User | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const clearError = () => setError(null);

  const login = useCallback(async (username: string, password: string, remember = false) => {
    setLoading(true);
    clearError();

    try {
      const credentials: LoginCredentials = { username, password, rememberMe: remember };
      const authResponse = await authService.login(credentials);
      setUser(authResponse.user);
    } catch (err) {
      const errorMessage = err instanceof Error ? err.message : 'Login failed';
      setError(errorMessage);
      throw err;
    } finally {
      setLoading(false);
    }
  }, []);

  const logout = useCallback(async () => {
    setLoading(true);
    clearError();

    try {
      await authService.logout();
      setUser(null);
    } catch (err) {
      const errorMessage = err instanceof Error ? err.message : 'Logout failed';
      setError(errorMessage);
      // Still clear user even if logout API fails
      setUser(null);
      throw err;
    } finally {
      setLoading(false);
    }
  }, []);

  const checkAuth = useCallback(async () => {
    setLoading(true);
    clearError();

    try {
      const currentUser = await authService.validateSession();
      setUser(currentUser);
    } catch (err) {
      setUser(null);
      // Don't set error for auth check failures (user just isn't logged in)
    } finally {
      setLoading(false);
    }
  }, []);

  // Helper functions
  const isAdmin = user ? authService.isAdmin(user) : false;
  
  const hasGroup = useCallback((group: string) => {
    return user ? authService.hasGroup(user, group) : false;
  }, [user]);

  const hasAnyGroup = useCallback((groups: string[]) => {
    return user ? authService.hasAnyGroup(user, groups) : false;
  }, [user]);

  return {
    user,
    loading,
    error,
    login,
    logout,
    checkAuth,
    isAdmin,
    hasGroup,
    hasAnyGroup,
  };
}
