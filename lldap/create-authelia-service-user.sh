#!/bin/sh

set -e

LLDAP_URL="${LLDAP_URL:-http://lldap:17170}"
LLDAP_ADMIN_USERNAME="${LLDAP_ADMIN_USERNAME:-admin}"
LLDAP_ADMIN_PASSWORD="${LLDAP_ADMIN_PASSWORD:-changeme_admin_password}"

echo "Creating Authelia service user..."

# Authenticate and get token
TOKEN=$(curl -s -X POST "$LLDAP_URL/auth/simple/login" \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"$LLDAP_ADMIN_USERNAME\",\"password\":\"$LLDAP_ADMIN_PASSWORD\"}" | \
  jq -r .token)

if [ "$TOKEN" = "null" ] || [ -z "$TOKEN" ]; then
  echo "Failed to authenticate with LLDAP"
  exit 1
fi

# Create authelia service user
curl -s -X POST "$LLDAP_URL/api/graphql" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "query": "mutation CreateUser($user: CreateUserInput!) {createUser(user: $user) {id}}",
    "operationName": "CreateUser",
    "variables": {
      "user": {
        "id": "authelia",
        "email": "authelia@dcc.local",
        "displayName": "Authelia Service User",
        "firstName": "Authelia",
        "lastName": "Service"
      }
    }
  }' > /dev/null

echo "Created authelia service user"

# Set password for authelia user (we'll use LLDAP_ADMIN_PASSWORD for simplicity)
# In production, use a different dedicated password

echo "Authelia service user created successfully!"
echo "Username: authelia"
echo "You need to set a password for this user via LLDAP web interface"