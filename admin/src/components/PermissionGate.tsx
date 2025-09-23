import React from 'react';
import { useAuth } from '../hooks/useAuth';

interface PermissionGateProps {
  children: React.ReactNode;
  fallback?: React.ReactNode;
  requireAdmin?: boolean;
  requireGroups?: string[];
  requireAnyGroup?: string[];
}

export function PermissionGate({
  children,
  fallback = null,
  requireAdmin = false,
  requireGroups = [],
  requireAnyGroup = [],
}: PermissionGateProps) {
  const { user, isAdmin, hasGroup, hasAnyGroup } = useAuth();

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
  const { user, isAdmin, hasGroup, hasAnyGroup } = useAuth();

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