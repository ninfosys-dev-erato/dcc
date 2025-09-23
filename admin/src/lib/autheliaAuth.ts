export interface AutheliaUser {
  username: string;
  groups: string[];
  emails: string[];
  name: string;
}

export interface AutheliaLoginRequest {
  username: string;
  password: string;
  targetURL?: string;
  requestMethod?: string;
}

export interface AutheliaLoginResponse {
  status: string;
  data?: {
    redirect?: string;
  };
}

export interface AutheliaVerifyResponse {
  status: string;
  data?: AutheliaUser;
}

export interface ApiError {
  error: string;
  message: string;
  code?: string;
}

class AutheliaService {
  private baseURL = '/authelia/api';

  async login(username: string, password: string): Promise<AutheliaLoginResponse> {
    const loginData: AutheliaLoginRequest = {
      username,
      password,
      targetURL: window.location.origin + '/admin',
      requestMethod: 'GET'
    };

    const response = await fetch(`${this.baseURL}/firstfactor`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'Accept': 'application/json',
      },
      body: JSON.stringify(loginData),
      credentials: 'include',
    });

    if (!response.ok) {
      const errorText = await response.text();
      let errorMessage = 'Login failed';
      
      try {
        const error = JSON.parse(errorText);
        errorMessage = error.message || errorMessage;
      } catch {
        errorMessage = errorText || errorMessage;
      }
      
      throw new Error(errorMessage);
    }

    return response.json();
  }

  async logout(): Promise<void> {
    const response = await fetch(`${this.baseURL}/logout`, {
      method: 'POST',
      headers: {
        'Accept': 'application/json',
      },
      credentials: 'include',
    });

    if (!response.ok) {
      console.warn('Logout request failed, but continuing anyway');
    }
  }

  async verifySession(): Promise<AutheliaUser | null> {
    try {
      const response = await fetch(`${this.baseURL}/verify`, {
        method: 'GET',
        headers: {
          'Accept': 'application/json',
        },
        credentials: 'include',
      });

      console.log('Verify response status:', response.status);

      if (!response.ok) {
        if (response.status === 401 || response.status === 403) {
          console.log('Not authenticated - need to login');
          return null; // Not authenticated
        }
        const errorText = await response.text();
        console.error('Verify failed:', response.status, errorText);
        throw new Error(`Verify failed with status ${response.status}`);
      }

      const result = await response.json();
      console.log('Verify response data:', result);
      
      // Authelia verify endpoint returns user data directly, not in a "data" wrapper
      if (result && result.username) {
        return result as AutheliaUser;
      }
      
      return null;
    } catch (error) {
      console.warn('Session verification failed:', error);
      return null;
    }
  }

  async getUserInfo(): Promise<AutheliaUser | null> {
    try {
      const response = await fetch(`${this.baseURL}/user`, {
        method: 'GET',
        headers: {
          'Accept': 'application/json',
        },
        credentials: 'include',
      });

      console.log('User info response status:', response.status);

      if (!response.ok) {
        if (response.status === 401 || response.status === 403) {
          console.log('Not authenticated for user info');
          return null;
        }
        const errorText = await response.text();
        console.error('Get user info failed:', response.status, errorText);
        throw new Error(`Get user info failed with status ${response.status}`);
      }

      const result = await response.json();
      console.log('User info response data:', result);
      
      // Authelia /user endpoint returns user data directly
      if (result && result.username) {
        return result as AutheliaUser;
      }
      
      return null;
    } catch (error) {
      console.warn('Get user info failed:', error);
      return null;
    }
  }

  // Helper methods
  isAdmin(user: AutheliaUser): boolean {
    return user.groups.includes('admins');
  }

  hasGroup(user: AutheliaUser, group: string): boolean {
    return user.groups.includes(group);
  }

  hasAnyGroup(user: AutheliaUser, groups: string[]): boolean {
    return groups.some(group => user.groups.includes(group));
  }

  getDisplayName(user: AutheliaUser): string {
    return user.name || user.username;
  }

  getPrimaryEmail(user: AutheliaUser): string {
    return user.emails?.[0] || '';
  }
}

export const autheliaAuthService = new AutheliaService();