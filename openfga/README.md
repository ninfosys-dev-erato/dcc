# OpenFGA Authorization Model for DCC

## Overview

This directory contains the OpenFGA authorization model and configuration for the DCC (Digital Content Collaboration) application.

## Authorization Model

Our FGA model defines the following types and relationships:

### Types

1. **user** - Individual users of the system
2. **organization** - Top-level organizational units
3. **project** - Projects within organizations
4. **notice** - Individual notices/todos within projects
5. **comment** - Comments on notices

### Relationships

#### Organization
- `member`: Users who belong to the organization
- `admin`: Users who can administer the organization
- `can_view`: Members and admins can view organization content
- `can_edit`: Only admins can edit organization settings
- `can_delete`: Only admins can delete organization content

#### Project
- `organization`: The organization this project belongs to
- `owner`: Project owner (full control)
- `editor`: Users who can edit project content
- `viewer`: Users who can view project content
- `can_view`: Viewers, editors, owners, and organization members can view
- `can_edit`: Editors, owners, and organization admins can edit
- `can_delete`: Owners and organization admins can delete
- `can_manage`: Owners and organization admins can manage

#### Notice
- `project`: The project this notice belongs to
- `author`: The user who created the notice
- `assignee`: The user assigned to the notice
- `can_view`: Author, assignee, and project viewers can view
- `can_edit`: Author and project editors can edit
- `can_delete`: Author and project editors can delete
- `can_assign`: Project editors can assign notices
- `can_complete`: Assignee and project editors can mark complete

#### Comment
- `notice`: The notice this comment belongs to
- `author`: The user who created the comment
- `can_view`: Author and notice viewers can view
- `can_edit`: Author and notice editors can edit (within time limit)
- `can_delete`: Author and notice editors can delete

## Usage Examples

### Check if user can edit a notice
```
check(user:alice, can_edit, notice:123)
```

### Check if user can view a project
```
check(user:bob, can_view, project:456)
```

### Grant project access
```
write(user:charlie, editor, project:456)
```

## Integration Points

### Go Backend
- Add OpenFGA client to check permissions before operations
- Integrate with GraphQL resolvers for field-level authorization
- Create middleware for route-level authorization

### Frontend
- Check permissions before showing UI elements
- Disable actions user cannot perform
- Show appropriate error messages

## Deployment

The OpenFGA service is configured in docker-compose.yml with:
- API endpoint: https://fga.dcc.local
- Playground: https://fga-playground.dcc.local
- PostgreSQL backend for persistence