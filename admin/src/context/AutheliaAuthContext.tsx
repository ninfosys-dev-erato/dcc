import React, { createContext, useContext } from 'react';
import { useAutheliaAuth, UseAutheliaAuthReturn } from '../hooks/useAutheliaAuth';

interface AutheliaAuthContextType extends UseAutheliaAuthReturn {}

const AutheliaAuthContext = createContext<AutheliaAuthContextType | null>(null);

export function AutheliaAuthProvider({ children }: { children: React.ReactNode }) {
  const auth = useAutheliaAuth();
  return (
    <AutheliaAuthContext.Provider value={auth}>
      {children}
    </AutheliaAuthContext.Provider>
  );
}

export function useAutheliaAuthContext(): AutheliaAuthContextType {
  const context = useContext(AutheliaAuthContext);
  if (!context) {
    throw new Error('useAutheliaAuthContext must be used within an AutheliaAuthProvider');
  }
  return context;
}