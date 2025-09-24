# LLDAP Integration with Authelia

This setup integrates LLDAP (Light LDAP) as the authentication backend for Authelia, replacing the file-based authentication system.

## Architecture

```
┌─────────────┐    ┌─────────────┐    ┌─────────────┐
│   Traefik   │───▶│   Authelia  │───▶│    LLDAP    │
│   Proxy     │    │    Auth     │    │   Server    │
└─────────────┘    └─────────────┘    └─────────────┘
```

## Configuration

### Environment Variables

The following environment variables need to be set (see `.env.example`):

```bash
# LLDAP Configuration
LLDAP_JWT_SECRET=changeme_jwt_secret_for_production_min_32_chars
LLDAP_KEY_SEED=changeme_key_seed_for_production_min_32_chars
LLDAP_ADMIN_PASSWORD=changeme_admin_password
LLDAP_BASE_DN=dc=dcc,dc=local

# Authelia Configuration
AUTHELIA_JWT_SECRET=a_very_important_secret_change_me_in_production
AUTHELIA_SESSION_SECRET=insecure_session_secret_change_me_in_production
AUTHELIA_STORAGE_ENCRYPTION_KEY=you_must_generate_a_random_string_of_more_than_twenty_chars_and_configure_this
```

### LLDAP Configuration

LLDAP is configured with:
- Base DN: `dc=dcc,dc=local`
- Users are stored in: `ou=people,dc=dcc,dc=local`
- Groups are stored in: `ou=groups,dc=dcc,dc=local`
- Admin user: `uid=admin,ou=people,dc=dcc,dc=local`

### Authelia Configuration

Authelia is configured to:
- Connect to LLDAP on port 3890 (internal docker network)
- Use the `lldap` implementation for optimal compatibility
- Filter users with: `(&({username_attribute}={input})(objectClass=person))`
- Filter groups with: `(member={dn})`

## Services

### LLDAP Service

- **Web UI**: https://ldap.dcc.local (port 17170)
- **LDAP Port**: 3890 (internal)
- **Default Admin**: admin / changeme_admin_password

### Bootstrap Service

The bootstrap service (`lldap-bootstrap`) automatically creates:
- `admins` group
- `testuser` user with email `test@dcc.local`
- Adds `testuser` to `admins` group

## Usage

### Starting Services

```bash
# Start LLDAP
docker-compose up lldap -d

# Run bootstrap (creates test users/groups)
docker-compose up lldap-bootstrap

# Start Authelia
docker-compose up authelia -d
```

### Accessing LLDAP Admin

1. Go to https://ldap.dcc.local
2. Login with:
   - Username: `admin`
   - Password: `changeme_admin_password` (or value from `LLDAP_ADMIN_PASSWORD`)

### Testing Authentication

1. Go to https://admin.dcc.local
2. You should be redirected to Authelia for authentication
3. Login with:
   - Username: `testuser`
   - Password: Set a password via LLDAP web interface first

## User Management

### Adding Users via Web Interface

1. Access LLDAP web interface at https://ldap.dcc.local
2. Login as admin
3. Navigate to "Users" section
4. Click "Create User"
5. Fill in user details and set password

### Adding Users via API/Script

The bootstrap script demonstrates how to create users programmatically using LLDAP's GraphQL API.

### Group Management

Groups can be managed through:
1. LLDAP web interface
2. GraphQL API calls (see bootstrap script)

## Security Considerations

### Production Setup

1. **Change Default Passwords**: Update all default passwords in environment variables
2. **Use Strong Secrets**: Generate cryptographically secure secrets for JWT and session keys
3. **Enable TLS**: Configure LDAPS for encrypted communication
4. **Network Security**: Restrict LDAP port access to internal network only
5. **Regular Backups**: Backup LLDAP data volume regularly

### Environment Variables for Production

```bash
# Generate secure random strings
LLDAP_JWT_SECRET=$(openssl rand -base64 32)
LLDAP_KEY_SEED=$(openssl rand -base64 32)
LLDAP_ADMIN_PASSWORD=$(openssl rand -base64 24)
AUTHELIA_JWT_SECRET=$(openssl rand -base64 32)
AUTHELIA_SESSION_SECRET=$(openssl rand -base64 32)
AUTHELIA_STORAGE_ENCRYPTION_KEY=$(openssl rand -base64 32)
```

## Troubleshooting

### Common Issues

1. **LDAP Connection Failed**
   - Check LLDAP service is running: `docker logs lldap`
   - Verify network connectivity between containers
   - Check LDAP configuration in Authelia

2. **Authentication Failed**
   - Verify user exists in LLDAP
   - Check user password is set
   - Verify user is in correct groups
   - Check Authelia logs: `docker logs authelia`

3. **Permission Denied**
   - Verify user is in required groups (e.g., `admins`)
   - Check access control rules in Authelia configuration

### Debug Commands

```bash
# Check LLDAP health
curl -f http://localhost:17170/health

# Check container logs
docker logs lldap
docker logs authelia

# Test LDAP connectivity
docker exec -it lldap ldapsearch -x -H ldap://localhost:3890 -D "uid=admin,ou=people,dc=dcc,dc=local" -W -b "dc=dcc,dc=local"
```

## Migration from File-based Auth

If migrating from file-based authentication:

1. Export existing users from `users_database.yml`
2. Create corresponding users in LLDAP
3. Update Authelia configuration to use LDAP backend
4. Test authentication thoroughly
5. Remove old `users_database.yml` file

## Advanced Configuration

### Custom Attributes

LLDAP supports custom user and group attributes. These can be configured through:
- Web interface under "Schema" section
- GraphQL API mutations

### Group Memberships

Users can be members of multiple groups. Group membership is used for:
- Access control decisions
- Role-based permissions
- Application-specific authorization

### Password Policies

Configure password policies in LLDAP to enforce:
- Minimum password length
- Password complexity requirements
- Password expiration
- Account lockout policies