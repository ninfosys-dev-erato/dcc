import { useState, useCallback } from 'react';
import { autheliaAuthService, AutheliaUser } from '../lib/autheliaAuth';

export interface UseAutheliaAuthReturn {
  user: AutheliaUser | null;
  loading: boolean;
  error: string | null;
  login: (username: string, password: string) => Promise<void>;
  logout: () => Promise<void>;
  checkAuth: () => Promise<void>;
  isAdmin: boolean;
  hasGroup: (group: string) => boolean;
  hasAnyGroup: (groups: string[]) => boolean;
}

export function useAutheliaAuth(): UseAutheliaAuthReturn {
  const [user, setUser] = useState<AutheliaUser | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const clearError = () => setError(null);

  const login = useCallback(async (username: string, password: string) => {
    setLoading(true);
    clearError();

    try {
      console.log('Attempting login for user:', username);
      const response = await autheliaAuthService.login(username, password);
      console.log('Login response:', response);
      
      if (response.status === 'OK') {
        console.log('Login successful, getting user info...');
        
        // Get user info using verify session
        const userInfo = await autheliaAuthService.verifySession();
        
        if (userInfo) {
          console.log('User info retrieved:', userInfo);
          setUser(userInfo);
        } else {
          console.error('Failed to get user information after successful login');
          throw new Error('Failed to get user information after login');
        }
      } else {
        console.error('Login failed with status:', response.status);
        throw new Error(`Login failed: ${response.status}`);
      }
    } catch (err) {
      console.error('Login error:', err);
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
      await autheliaAuthService.logout();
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
      // Verify session to get current user
      const currentUser = await autheliaAuthService.verifySession();
      setUser(currentUser);
    } catch (err) {
      setUser(null);
      // Don't set error for auth check failures (user just isn't logged in)
    } finally {
      setLoading(false);
    }
  }, []);

  // Helper functions
  const isAdmin = user ? autheliaAuthService.isAdmin(user) : false;
  
  const hasGroup = useCallback((group: string) => {
    return user ? autheliaAuthService.hasGroup(user, group) : false;
  }, [user]);

  const hasAnyGroup = useCallback((groups: string[]) => {
    return user ? autheliaAuthService.hasAnyGroup(user, groups) : false;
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