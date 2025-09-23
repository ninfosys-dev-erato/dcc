# Admin Panel Authentication Guide

## Overview

The admin panel supports two authentication methods with Authelia:

1. **HTTP Auth** - Frontend calls Authelia API directly (currently configured)
2. **Proxy Auth** - Traefik middleware handles authentication

## Current Configuration: HTTP Auth

**Status**: ✅ **Active** - Admin panel calls `/authelia/api/*` directly

### How it works:
- Admin frontend calls Authelia's HTTP API endpoints
- Login form sends credentials to `/authelia/api/firstfactor`
- Session verification via `/authelia/api/verify` or `/authelia/api/user`
- Logout via `/authelia/api/logout`

### Endpoints:
- **Login**: `POST /authelia/api/firstfactor`
- **Verify**: `GET /authelia/api/verify`
- **User Info**: `GET /authelia/api/user`
- **Logout**: `POST /authelia/api/logout`

## Alternative: Proxy Auth

**Status**: 💤 **Available** - Switch by updating configuration

### How it works:
- Traefik intercepts requests to admin panel
- Redirects unauthenticated users to Authelia login page
- Sets authentication headers after successful login
- Admin panel reads user info from headers

### To enable Proxy Auth:

1. **Update docker-compose.yml** (lines 196-200):
   ```yaml
   # OPTION 1: Proxy Auth (uncomment these lines)
   traefik.http.routers.dcc-admin.rule: 'Host(`admin.dcc.local`)'
   traefik.http.routers.dcc-admin.middlewares: 'authelia@docker'
   
   # OPTION 2: HTTP Auth (comment out these lines)
   # traefik.http.routers.dcc-admin.rule: 'Host(`admin.dcc.local`)'
   # traefik.http.routers.dcc-admin.entrypoints: 'https'
   ```

2. **Update admin/src/config/auth.ts**:
   ```typescript
   export const AUTH_METHOD: AuthMethod = 'authelia-proxy';
   ```

3. **Rebuild admin container**:
   ```bash
   docker-compose build dcc-admin
   docker-compose restart dcc-admin traefik
   ```

## Authentication Backends

### YugabyteDB Storage ✅
- **Database**: `authelia` on YugabyteDB
- **User**: `authelia_user` / `authelia_password`
- **Tables**: Sessions, TOTP secrets, etc.

### User Management
- **Method**: File-based user database
- **Location**: `/config/users_database.yml`
- **Future**: Can be switched to database or LDAP

## API Endpoints

### Authelia API (via Traefik proxy)
```
https://admin.dcc.local/authelia/api/firstfactor  # Login
https://admin.dcc.local/authelia/api/verify       # Verify session
https://admin.dcc.local/authelia/api/user         # Get user info
https://admin.dcc.local/authelia/api/logout       # Logout
```

### Custom Auth API (legacy)
```
https://admin.dcc.local/auth/api/login     # Custom login
https://admin.dcc.local/auth/api/user      # Custom user info
https://admin.dcc.local/auth/api/logout    # Custom logout
```

## Configuration Files

- **Authelia**: `authelia/configuration.yml`
- **Admin Auth**: `admin/src/config/auth.ts`
- **Docker Routes**: `docker-compose.yml`
- **Database Init**: `scripts/init-databases.sql`

## Access Control Rules

Current Authelia rules (`authelia/configuration.yml`):

```yaml
access_control:
  default_policy: "deny"
  rules:
    # API endpoints require authentication  
    - domain: "api.dcc.local"
      policy: "one_factor"
    
    # Custom auth endpoints (bypass)
    - domain: "admin.dcc.local"
      resources: ["^/auth/api.*$"]
      policy: "bypass"
    
    # Authelia API endpoints (bypass for HTTP auth)
    - domain: "admin.dcc.local" 
      resources: ["^/authelia/api.*$"]
      policy: "bypass"
    
    # Admin panel (requires auth)
    - domain: "admin.dcc.local"
      policy: "one_factor"
```

## Testing

1. **Check Authelia**: `https://auth.dcc.local`
2. **Test Admin Panel**: `https://admin.dcc.local`
3. **Test API**: `https://api.dcc.local`

## Troubleshooting

### Common Issues:

1. **Login fails**: Check Authelia logs: `docker-compose logs authelia`
2. **Database connection**: Verify YugabyteDB is running: `docker-compose ps`
3. **Cookie issues**: Clear browser cookies for `.dcc.local`
4. **CORS errors**: Check browser network tab for failed requests

### Debug Commands:
```bash
# Check Authelia database
docker-compose exec yugabyte-tserver ysqlsh -h yb-tserver-n1 -p 5433 -U authelia_user -d authelia

# View Authelia logs  
docker-compose logs -f authelia

# Test API endpoints
curl -k https://admin.dcc.local/authelia/api/user
```