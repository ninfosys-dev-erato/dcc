// OpenFGA Frontend Integration
// This module provides utilities for checking permissions on the frontend

export interface PermissionCheck {
  user: string;
  relation: string;
  object: string;
}

export interface FGAConfig {
  apiUrl: string;
  storeId: string;
}

export class FGAClient {
  private baseUrl: string;

  constructor(config: FGAConfig) {
    this.baseUrl = `${config.apiUrl}/stores/${config.storeId}`;
  }

  async check(user: string, relation: string, object: string): Promise<boolean> {
    try {
      const response = await fetch(`${this.baseUrl}/check`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          tuple_key: {
            user,
            relation,
            object,
          },
        }),
      });

      if (!response.ok) {
        console.error('FGA check failed:', response.statusText);
        return false;
      }

      const data = await response.json();
      return data.allowed || false;
    } catch (error) {
      console.error('FGA check error:', error);
      return false;
    }
  }

  async checkMultiple(checks: PermissionCheck[]): Promise<boolean[]> {
    const promises = checks.map(check =>
      this.check(check.user, check.relation, check.object)
    );
    
    try {
      return await Promise.all(promises);
    } catch (error) {
      console.error('FGA batch check error:', error);
      return checks.map(() => false);
    }
  }

  // Helper methods for common permission checks
  async canViewNotice(userId: string, noticeId: string): Promise<boolean> {
    return this.check(`user:${userId}`, 'can_view', `notice:${noticeId}`);
  }

  async canEditNotice(userId: string, noticeId: string): Promise<boolean> {
    return this.check(`user:${userId}`, 'can_edit', `notice:${noticeId}`);
  }

  async canDeleteNotice(userId: string, noticeId: string): Promise<boolean> {
    return this.check(`user:${userId}`, 'can_delete', `notice:${noticeId}`);
  }

  async canViewProject(userId: string, projectId: string): Promise<boolean> {
    return this.check(`user:${userId}`, 'can_view', `project:${projectId}`);
  }

  async canEditProject(userId: string, projectId: string): Promise<boolean> {
    return this.check(`user:${userId}`, 'can_edit', `project:${projectId}`);
  }

  async canManageProject(userId: string, projectId: string): Promise<boolean> {
    return this.check(`user:${userId}`, 'can_manage', `project:${projectId}`);
  }
}

// Default FGA client instance
let fgaClient: FGAClient | null = null;

export function initializeFGA(config: FGAConfig): FGAClient {
  fgaClient = new FGAClient(config);
  return fgaClient;
}

export function getFGAClient(): FGAClient {
  if (!fgaClient) {
    throw new Error('FGA client not initialized. Call initializeFGA first.');
  }
  return fgaClient;
}

// React hooks for permission checking
export function usePermissions() {
  const client = getFGAClient();
  
  return {
    checkPermission: (user: string, relation: string, object: string) => 
      client.check(user, relation, object),
    
    canViewNotice: (userId: string, noticeId: string) => 
      client.canViewNotice(userId, noticeId),
    
    canEditNotice: (userId: string, noticeId: string) => 
      client.canEditNotice(userId, noticeId),
    
    canDeleteNotice: (userId: string, noticeId: string) => 
      client.canDeleteNotice(userId, noticeId),
    
    canViewProject: (userId: string, projectId: string) => 
      client.canViewProject(userId, projectId),
    
    canEditProject: (userId: string, projectId: string) => 
      client.canEditProject(userId, projectId),
    
    canManageProject: (userId: string, projectId: string) => 
      client.canManageProject(userId, projectId),
  };
}