import React, { useState, useEffect } from 'react';
import { getFGAClient } from '../lib/fga';

interface PermissionGateProps {
  children: React.ReactNode;
  fallback?: React.ReactNode;
  userId: string;
  relation: string;
  object: string;
  loading?: React.ReactNode;
}

/**
 * PermissionGate component that conditionally renders children based on FGA permissions
 */
export function PermissionGate({
  children,
  fallback = null,
  userId,
  relation,
  object,
  loading = <div>Loading...</div>
}: PermissionGateProps) {
  const [hasPermission, setHasPermission] = useState<boolean | null>(null);

  useEffect(() => {
    let isMounted = true;

    async function checkPermission() {
      try {
        const fgaClient = getFGAClient();
        const allowed = await fgaClient.check(`user:${userId}`, relation, `${object}`);
        
        if (isMounted) {
          setHasPermission(allowed);
        }
      } catch (error) {
        console.error('Permission check failed:', error);
        if (isMounted) {
          setHasPermission(false);
        }
      }
    }

    checkPermission();

    return () => {
      isMounted = false;
    };
  }, [userId, relation, object]);

  if (hasPermission === null) {
    return <>{loading}</>;
  }

  return hasPermission ? <>{children}</> : <>{fallback}</>;
}

interface ConditionalPermissionProps {
  children: (hasPermission: boolean) => React.ReactNode;
  userId: string;
  relation: string;
  object: string;
}

/**
 * ConditionalPermission component that provides permission state to children via render prop
 */
export function ConditionalPermission({
  children,
  userId,
  relation,
  object
}: ConditionalPermissionProps) {
  const [hasPermission, setHasPermission] = useState<boolean>(false);

  useEffect(() => {
    let isMounted = true;

    async function checkPermission() {
      try {
        const fgaClient = getFGAClient();
        const allowed = await fgaClient.check(`user:${userId}`, relation, `${object}`);
        
        if (isMounted) {
          setHasPermission(allowed);
        }
      } catch (error) {
        console.error('Permission check failed:', error);
        if (isMounted) {
          setHasPermission(false);
        }
      }
    }

    checkPermission();

    return () => {
      isMounted = false;
    };
  }, [userId, relation, object]);

  return <>{children(hasPermission)}</>;
}

// Specific permission gates for common use cases

interface NoticePermissionGateProps {
  children: React.ReactNode;
  fallback?: React.ReactNode;
  userId: string;
  noticeId: string;
  action: 'view' | 'edit' | 'delete';
}

export function NoticePermissionGate({
  children,
  fallback,
  userId,
  noticeId,
  action
}: NoticePermissionGateProps) {
  const relation = `can_${action}`;
  const object = `notice:${noticeId}`;

  return (
    <PermissionGate
      userId={userId}
      relation={relation}
      object={object}
      fallback={fallback}
    >
      {children}
    </PermissionGate>
  );
}

interface ProjectPermissionGateProps {
  children: React.ReactNode;
  fallback?: React.ReactNode;
  userId: string;
  projectId: string;
  action: 'view' | 'edit' | 'manage';
}

export function ProjectPermissionGate({
  children,
  fallback,
  userId,
  projectId,
  action
}: ProjectPermissionGateProps) {
  const relation = `can_${action}`;
  const object = `project:${projectId}`;

  return (
    <PermissionGate
      userId={userId}
      relation={relation}
      object={object}
      fallback={fallback}
    >
      {children}
    </PermissionGate>
  );
}