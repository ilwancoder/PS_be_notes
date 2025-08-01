# Public Authentication API - Simple Reference

## Base URL
```
/api/v1/auth
```

## Response Format
All responses follow this structure:
```json
{
  "success": boolean,
  "message": string,
  "data": object | null
}
```

## Endpoints

### 1. Register User
**Method:** `POST /register`

**Request Body:**
```json
{
  "email": "string",
  "password": "string"
}
```

**Response:**
```json
{
  "success": true,
  "message": "User registered successfully",
  "data": {
    "id": "string",
    "email": "string",
    "role": "user",
    "created_at": "timestamp",
    "updated_at": "timestamp"
  }
}
```

### 2. Login
**Method:** `POST /login`

**Request Body:**
```json
{
  "email": "string",
  "password": "string"
}
```

**Response:**
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "token": "string"
  }
}
```

### 3. Refresh Token
**Method:** `POST /refresh`

**Request Body:**
```json
{
  "token": "string"
}
```

**Response:**
```json
{
  "success": true,
  "message": "Token refreshed",
  "data": {
    "token": "string"
  }
}
```
