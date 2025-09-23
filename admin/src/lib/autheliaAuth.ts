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

      if (!response.ok) {
        if (response.status === 401 || response.status === 403) {
          return null; // Not authenticated
        }
        throw new Error(`Verify failed with status ${response.status}`);
      }

      const result: AutheliaVerifyResponse = await response.json();
      return result.data || null;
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

      if (!response.ok) {
        if (response.status === 401 || response.status === 403) {
          return null;
        }
        throw new Error(`Get user info failed with status ${response.status}`);
      }

      const result: AutheliaUser = await response.json();
      return result;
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