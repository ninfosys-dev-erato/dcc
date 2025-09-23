// Authentication Configuration
// Switch between different auth methods here

export type AuthMethod = 'custom' | 'authelia-http' | 'authelia-proxy';

// Change this to switch auth methods:
// - 'custom': Use your custom backend auth (/auth/api)
// - 'authelia-http': Use Authelia HTTP API directly (/authelia/api)  
// - 'authelia-proxy': Use Authelia proxy auth (requires Traefik middleware)
export const AUTH_METHOD: AuthMethod = 'authelia-http';

export const authConfig = {
  method: AUTH_METHOD,
  
  // Custom backend auth endpoints
  customAuth: {
    baseURL: '/auth/api',
  },
  
  // Authelia HTTP API endpoints
  autheliaHttp: {
    baseURL: '/authelia/api',
  },
  
  // Authelia proxy auth (no config needed, handled by Traefik)
  autheliaProxy: {
    // When using proxy auth, authentication is handled by Traefik middleware
    // The app just needs to check for user headers or redirect to login
  },
} as const;