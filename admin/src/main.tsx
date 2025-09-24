import React from 'react'
import ReactDOM from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { RouterProvider, createRouter } from '@tanstack/react-router'
// Auth imports - switch based on configuration
import { AUTH_METHOD } from './config/auth'

// Custom auth
import { AuthProvider } from './context/AuthContext'
import { AuthGuard } from './components/AuthGuard'

// Authelia HTTP auth
import { AutheliaAuthProvider } from './context/AutheliaAuthContext'
import { AutheliaAuthGuard } from './components/AutheliaAuthGuard'
import './index.css'

// Import the generated route tree
import { routeTree } from './routeTree.gen'

const isStatusError = (error: unknown): error is { status: number } =>
  typeof error === 'object' && error !== null && 'status' in error &&
  typeof (error as { status: unknown }).status === 'number'

// Create a new query client instance
const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: (failureCount, error) => {
        // Don't retry on auth errors
        if (isStatusError(error) && error.status === 401) {
          return false;
        }
        return failureCount < 3;
      },
    },
  },
})

// Create a new router instance
const router = createRouter({ routeTree })

// Register the router instance for type safety
declare module '@tanstack/react-router' {
  interface Register {
    router: typeof router
  }
}

// Choose auth components based on configuration
const AuthProviderComponent = AUTH_METHOD === 'authelia-http' ? AutheliaAuthProvider : AuthProvider;
const AuthGuardComponent = AUTH_METHOD === 'authelia-http' ? AutheliaAuthGuard : AuthGuard;

ReactDOM.createRoot(document.getElementById('root')!).render(
  <React.StrictMode>
    <QueryClientProvider client={queryClient}>
      <AuthProviderComponent>
        <AuthGuardComponent>
          <RouterProvider router={router} />
        </AuthGuardComponent>
      </AuthProviderComponent>
    </QueryClientProvider>
  </React.StrictMode>,
)
