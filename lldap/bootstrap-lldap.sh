#!/bin/sh

set -e
set -o pipefail

LLDAP_URL="${LLDAP_URL:-http://lldap:17170}"
LLDAP_ADMIN_USERNAME="${LLDAP_ADMIN_USERNAME:-admin}"
LLDAP_ADMIN_PASSWORD="${LLDAP_ADMIN_PASSWORD:-changeme_admin_password}"

# Wait for LLDAP to be ready
until curl -s "$LLDAP_URL/health" > /dev/null; do
  echo "Waiting for LLDAP to start..."
  sleep 5
done

echo "LLDAP is ready. Starting bootstrap..."

# Authenticate and get token
TOKEN=$(curl -s -X POST "$LLDAP_URL/auth/simple/login" \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"$LLDAP_ADMIN_USERNAME\",\"password\":\"$LLDAP_ADMIN_PASSWORD\"}" | \
  jq -r .token)

# Create admins group
curl -s -X POST "$LLDAP_URL/api/graphql" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"query":"mutation CreateGroup($name: String!) {createGroup(name: $name) {id displayName}}","operationName":"CreateGroup","variables":{"name":"admins"}}' > /dev/null

echo "Created admins group"

# Create a test user
curl -s -X POST "$LLDAP_URL/api/graphql" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"query":"mutation CreateUser($user: CreateUserInput!) {createUser(user: $user) {id}}","operationName":"CreateUser","variables":{"user":{"id":"testuser","email":"test@dcc.local","displayName":"Test User","firstName":"Test","lastName":"User"}}}' > /dev/null

echo "Created test user"

# Get the admins group ID
ADMINS_GROUP_ID=$(curl -s -X POST "$LLDAP_URL/api/graphql" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"query":"query GetGroupList {groups {id displayName}}","operationName":"GetGroupList"}' | \
  jq -r '.data.groups[] | select(.displayName == "admins") | .id')

# Add test user to admins group
curl -s -X POST "$LLDAP_URL/api/graphql" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d "{\"query\":\"mutation AddUserToGroup(\$user: String!, \$group: Int!) {addUserToGroup(userId: \$user, groupId: \$group) {ok}}\",\"operationName\":\"AddUserToGroup\",\"variables\":{\"user\":\"testuser\",\"group\":$ADMINS_GROUP_ID}}" > /dev/null

echo "Added test user to admins group"

echo "LLDAP bootstrap completed successfully!"