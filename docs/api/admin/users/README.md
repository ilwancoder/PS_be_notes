# User Management API Documentation

## Overview
User management endpoints allow administrators to perform CRUD operations on all users in the system, including role management and detailed user statistics.

## Authentication
All user management endpoints require:
- Valid JWT token in Authorization header: `Bearer <token>`
- User role: `admin`

## Base URL
```
/api/v1/users
```

## Endpoints

### 1. Create User
Create a new user account (admin-initiated, different from public registration).

**Endpoint:** `POST /api/v1/users`

**Headers:**
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**Request Body:**
```json
{
  "email": "newuser@example.com",
  "password": "securePassword123",
  "role": "user"
}
```

**Request Fields:**
- `email` (required): User's email address
- `password` (required): User's password
- `role` (optional): User role, defaults to "user" if not specified

**Response:**
```json
{
  "success": true,
  "message": "User created successfully",
  "data": {
    "id": "user_123",
    "email": "newuser@example.com",
    "role": "user",
    "createdAt": "2024-01-15T10:30:00Z",
    "updatedAt": "2024-01-15T10:30:00Z"
  }
}
```

---

### 2. List Users (Basic)
Get a paginated list of all users with basic information.

**Endpoint:** `GET /api/v1/users`

**Headers:**
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**Query Parameters:**
- `page` (optional): Page number, defaults to 1
- `limit` (optional): Items per page (1-100), defaults to 10

**Example:** `GET /api/v1/users?page=2&limit=20`

**Response:**
```json
{
  "success": true,
  "message": "Users retrieved successfully",
  "data": {
    "users": [
      {
        "id": "user_123",
        "email": "john@example.com",
        "role": "user",
        "createdAt": "2024-01-10T08:00:00Z",
        "updatedAt": "2024-01-15T10:30:00Z"
      },
      {
        "id": "user_124",
        "email": "jane@example.com",
        "role": "admin",
        "createdAt": "2024-01-12T14:20:00Z",
        "updatedAt": "2024-01-14T16:45:00Z"
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 10,
      "total": 150
    }
  }
}
```

---

### 3. List Users with Statistics
Get a paginated list of all users with detailed statistics including notes count, last login, and status.

**Endpoint:** `GET /api/v1/users/stats`

**Headers:**
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**Query Parameters:**
- `page` (optional): Page number, defaults to 1
- `limit` (optional): Items per page (1-100), defaults to 10

**Example:** `GET /api/v1/users/stats?page=1&limit=15`

**Response:**
```json
{
  "success": true,
  "message": "Users with statistics retrieved successfully",
  "data": {
    "users": [
      {
        "id": "user_123",
        "email": "john@example.com",
        "role": "user",
        "status": "active",
        "notesCount": 15,
        "lastLogin": "2024-01-15T09:30:00Z",
        "createdAt": "2024-01-10T08:00:00Z",
        "updatedAt": "2024-01-15T10:30:00Z"
      },
      {
        "id": "user_124",
        "email": "jane@example.com",
        "role": "admin",
        "status": "active",
        "notesCount": 8,
        "lastLogin": "2024-01-15T10:15:00Z",
        "createdAt": "2024-01-12T14:20:00Z",
        "updatedAt": "2024-01-14T16:45:00Z"
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 15,
      "total": 150
    }
  }
}
```

**Response Fields:**
- `status`: User account status (active, inactive, suspended)
- `notesCount`: Total number of notes created by the user
- `lastLogin`: Timestamp of user's last login

---

### 4. Get User by ID
Retrieve detailed information about a specific user.

**Endpoint:** `GET /api/v1/users/:id`

**Headers:**
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**Path Parameters:**
- `id` (required): User ID

**Example:** `GET /api/v1/users/user_123`

**Response:**
```json
{
  "success": true,
  "message": "User retrieved successfully",
  "data": {
    "id": "user_123",
    "email": "john@example.com",
    "role": "user",
    "status": "active",
    "notesCount": 15,
    "lastLogin": "2024-01-15T09:30:00Z",
    "createdAt": "2024-01-10T08:00:00Z",
    "updatedAt": "2024-01-15T10:30:00Z"
  }
}
```

---

### 5. Update User
Update user information including email, password, and role.

**Endpoint:** `PUT /api/v1/users/:id`

**Headers:**
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**Path Parameters:**
- `id` (required): User ID

**Request Body:**
```json
{
  "email": "newemail@example.com",
  "password": "newSecurePassword123",
  "role": "admin"
}
```

**Request Fields (all optional):**
- `email`: New email address
- `password`: New password
- `role`: New user role

**Response:**
```json
{
  "success": true,
  "message": "User updated successfully",
  "data": {
    "id": "user_123",
    "email": "newemail@example.com",
    "role": "admin",
    "updatedAt": "2024-01-15T11:00:00Z"
  }
}
```

---

### 6. Delete User
Permanently delete a user account and all associated data.

**Endpoint:** `DELETE /api/v1/users/:id`

**Headers:**
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**Path Parameters:**
- `id` (required): User ID

**Example:** `DELETE /api/v1/users/user_123`

**Response:**
```json
{
  "success": true,
  "message": "User deleted successfully",
  "data": null
}
```

---

### 7. Change User Role
Update a user's role (dedicated endpoint for role management).

**Endpoint:** `PATCH /api/v1/users/:id/role`

**Headers:**
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**Path Parameters:**
- `id` (required): User ID

**Request Body:**
```json
{
  "role": "admin"
}
```

**Request Fields:**
- `role` (required): New role for the user ("user", "admin")

**Response:**
```json
{
  "success": true,
  "message": "User role updated successfully",
  "data": {
    "id": "user_123",
    "email": "john@example.com",
    "role": "admin",
    "updatedAt": "2024-01-15T11:15:00Z"
  }
}
```

## Error Responses

### 400 Bad Request
```json
{
  "success": false,
  "message": "Email and password are required",
  "data": null
}
```

### 401 Unauthorized
```json
{
  "success": false,
  "message": "Unauthorized access",
  "data": null
}
```

### 403 Forbidden
```json
{
  "success": false,
  "message": "Admin role required",
  "data": null
}
```

### 404 Not Found
```json
{
  "success": false,
  "message": "User not found",
  "data": null
}
```

### 409 Conflict
```json
{
  "success": false,
  "message": "Email already exists",
  "data": null
}
```

## Usage Examples

### Create a New User
```bash
curl -X POST \
  http://localhost:8080/api/v1/users \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -H "Content-Type: application/json" \
  -d '{
    "email": "newuser@example.com",
    "password": "securePassword123",
    "role": "user"
  }'
```

### Get Users with Statistics
```bash
curl -X GET \
  "http://localhost:8080/api/v1/users/stats?page=1&limit=20" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

### Update User Role
```bash
curl -X PATCH \
  http://localhost:8080/api/v1/users/user_123/role \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -H "Content-Type: application/json" \
  -d '{
    "role": "admin"
  }'
```

### Delete User
```bash
curl -X DELETE \
  http://localhost:8080/api/v1/users/user_123 \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

## Notes
- All user operations are logged for audit purposes
- Deleting a user will also delete all their associated notes
- Email addresses must be unique across the system
- Password requirements: minimum 8 characters
- Available roles: "user", "admin"
