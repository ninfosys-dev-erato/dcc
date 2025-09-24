import { ReactNode } from 'react';
import { AUTH_METHOD } from '../config/auth';
import { useAuthContext } from '../context/AuthContext';
import { useAutheliaAuthContext } from '../context/AutheliaAuthContext';
import type { User as BackendUser } from '../lib/auth';
import type { AutheliaUser } from '../lib/autheliaAuth';

interface PermissionGateProps {
  children: ReactNode;
  fallback?: ReactNode;
  requireAdmin?: boolean;
  requireGroups?: string[];
  requireAnyGroup?: string[];
}

type CombinedUser = BackendUser | AutheliaUser

interface PermissionAuth {
  user: CombinedUser | null;
  isAdmin: boolean;
  hasGroup: (group: string) => boolean;
  hasAnyGroup: (groups: string[]) => boolean;
}

const usePermissionAuth: () => PermissionAuth =
  AUTH_METHOD === 'authelia-http'
    ? () => {
        const ctx = useAutheliaAuthContext();
        return {
          user: ctx.user as CombinedUser | null,
          isAdmin: ctx.isAdmin,
          hasGroup: ctx.hasGroup,
          hasAnyGroup: ctx.hasAnyGroup,
        };
      }
    : () => {
        const ctx = useAuthContext();
        return {
          user: ctx.user as CombinedUser | null,
          isAdmin: ctx.isAdmin,
          hasGroup: ctx.hasGroup,
          hasAnyGroup: ctx.hasAnyGroup,
        };
      };

export function PermissionGate({
  children,
  fallback = null,
  requireAdmin = false,
  requireGroups = [],
  requireAnyGroup = [],
}: PermissionGateProps) {
  const { user, isAdmin, hasGroup, hasAnyGroup } = usePermissionAuth();

  // No user = no permission
  if (!user) {
    return <>{fallback}</>;
  }

  // Check admin requirement
  if (requireAdmin && !isAdmin) {
    return <>{fallback}</>;
  }

  // Check specific groups requirement (user must have ALL groups)
  if (requireGroups.length > 0) {
    const hasAllGroups = requireGroups.every(group => hasGroup(group));
    if (!hasAllGroups) {
      return <>{fallback}</>;
    }
  }

  // Check any group requirement (user must have at least ONE group)
  if (requireAnyGroup.length > 0) {
    if (!hasAnyGroup(requireAnyGroup)) {
      return <>{fallback}</>;
    }
  }

  // All checks passed
  return <>{children}</>;
}

// Higher-order component version
export function withPermissions<P extends object>(
  Component: React.ComponentType<P>,
  permissions: Omit<PermissionGateProps, 'children' | 'fallback'>
) {
  return function PermissionWrappedComponent(props: P) {
    return (
      <PermissionGate {...permissions}>
        <Component {...props} />
      </PermissionGate>
    );
  };
}

// Hook for permission checking in components
export function usePermissions() {
  const { user, isAdmin, hasGroup, hasAnyGroup } = usePermissionAuth();

  return {
    user,
    isAdmin,
    hasGroup,
    hasAnyGroup,
    canAccess: (requirements: Omit<PermissionGateProps, 'children' | 'fallback'>) => {
      if (!user) return false;
      
      if (requirements.requireAdmin && !isAdmin) return false;
      
      if (requirements.requireGroups?.length) {
        const hasAllGroups = requirements.requireGroups.every(group => hasGroup(group));
        if (!hasAllGroups) return false;
      }
      
      if (requirements.requireAnyGroup?.length) {
        if (!hasAnyGroup(requirements.requireAnyGroup)) return false;
      }
      
      return true;
    },
  };
}
