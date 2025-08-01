# User Management API - Simple Reference

## Base URL
```
/api/v1/users
```

## Authentication
All endpoints require:
- Valid JWT token in Authorization header: `Bearer <token>`
- User role: `admin`

## Endpoints

### 1. Create User
**Method:** `POST /api/v1/users`

**Request Body:**
```json
{
  "email": "newuser@example.com",
  "password": "securePassword123",
  "role": "user"
}
```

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

### 2. List Users
**Method:** `GET /api/v1/users`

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

### 3. List Users with Statistics
**Method:** `GET /api/v1/users/stats`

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

### 4. Get User by ID
**Method:** `GET /api/v1/users/:id`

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

### 5. Update User
**Method:** `PUT /api/v1/users/:id`

**Request Body:**
```json
{
  "email": "newemail@example.com",
  "password": "newSecurePassword123",
  "role": "admin"
}
```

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

### 6. Delete User
**Method:** `DELETE /api/v1/users/:id`

**Response:**
```json
{
  "success": true,
  "message": "User deleted successfully",
  "data": null
}
```

### 7. Change User Role
**Method:** `PATCH /api/v1/users/:id/role`

**Request Body:**
```
