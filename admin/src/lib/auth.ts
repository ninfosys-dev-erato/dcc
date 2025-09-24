export interface User {
  id: string;
  username: string;
  email: string;
  name: string;
  groups: string[];
  is_admin: boolean;
  login_at: string;
}

export interface LoginCredentials {
  username: string;
  password: string;
  rememberMe?: boolean;
}

export interface AuthResponse {
  user: User;
  session_token: string;
}

export interface ApiError {
  error: string;
  message: string;
  code?: string;
}

class AuthService {
  private baseURL = '/auth/api';

  async login(credentials: LoginCredentials): Promise<AuthResponse> {
    const response = await fetch(`${this.baseURL}/login`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        username: credentials.username,
        password: credentials.password,
        rememberMe: credentials.rememberMe ?? false,
      }),
      credentials: 'include', // Include cookies for session management
    });

    if (!response.ok) {
      const error: ApiError = await response.json();
      throw new Error(error.message || 'Login failed');
    }

    return response.json();
  }

  async logout(): Promise<void> {
    const response = await fetch(`${this.baseURL}/logout`, {
      method: 'POST',
      credentials: 'include',
    });

    if (!response.ok) {
      const error: ApiError = await response.json();
      throw new Error(error.message || 'Logout failed');
    }
  }

  async getCurrentUser(): Promise<User> {
    const response = await fetch(`${this.baseURL}/user`, {
      method: 'GET',
      credentials: 'include',
    });

    if (!response.ok) {
      if (response.status === 401) {
        throw new Error('Session expired');
      }
      const error: ApiError = await response.json();
      throw new Error(error.message || 'Failed to get user info');
    }

    return response.json();
  }

  async validateSession(): Promise<User | null> {
    try {
      return await this.getCurrentUser();
    } catch (error) {
      return null;
    }
  }

  // Check if user has admin privileges
  isAdmin(user: User): boolean {
    return user.is_admin;
  }

  // Check if user is in specific group
  hasGroup(user: User, group: string): boolean {
    return user.groups.includes(group);
  }

  // Check if user has any of the specified groups
  hasAnyGroup(user: User, groups: string[]): boolean {
    return groups.some(group => user.groups.includes(group));
  }

  // Get user's display name
  getDisplayName(user: User): string {
    return user.name || user.username;
  }
}

export const authService = new AuthService();
