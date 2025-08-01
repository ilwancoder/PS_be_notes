# Public Authentication API

This document describes the public authentication endpoints available without requiring prior authentication. These routes handle user registration, login, and token refresh.

## Base URL
All endpoints are relative to `/api/v1/auth`

## Response Format
All responses follow this structure:
```json
{
  \"success\": boolean,
  \"message\": string,
  \"data\": object | null
}
```

## Endpoints

### 1. Register User
- **Method**: POST
- **Path**: `/register`
- **Description**: Creates a new user account with default 'user' role.

#### Request Body
```json
{
  \"email\": \"string\" // Required, valid email address
  \"password\": \"string\" // Required, minimum 6 characters
}
```

#### Successful Response (201 Created)
```json
{
  \"success\": true,
  \"message\": \"User registered successfully\",
  \"data\": {
    \"id\": \"string\",
    \"email\": \"string\",
    \"role\": \"user\",
    \"created_at\": \"timestamp\",
    \"updated_at\": \"timestamp\"
  }
}
```

#### Error Responses
- 400 Bad Request: Invalid input, user already exists, etc.
  ```json
  {
    \"success\": false,
    \"message\": \"Error message\",
    \"data\": null
  }
  ```

### 2. Login
- **Method**: POST
- **Path**: `/login`
- **Description**: Authenticates a user and returns a JWT token. Tracks login activity using User-Agent and IP.

#### Request Body
```json
{
  \"email\": \"string\" // Required
  \"password\": \"string\" // Required
}
```

#### Successful Response (200 OK)
```json
{
  \"success\": true,
  \"message\": \"Login successful\",
  \"data\": {
    \"token\": \"string\" // JWT token
  }
}
```

#### Error Responses
- 400 Bad Request: Invalid input
- 401 Unauthorized: Invalid credentials
  ```json
  {
    \"success\": false,
    \"message\": \"Invalid credentials\",
    \"data\": null
  }
  ```

### 3. Refresh Token
- **Method**: POST
- **Path**: `/refresh`
- **Description**: Refreshes a valid JWT token, extending its expiration.

#### Request Body
```json
{
  \"token\": \"string\" // Required, existing valid token
}
```

#### Successful Response (200 OK)
```json
{
  \"success\": true,
  \"message\": \"Token refreshed\",
  \"data\": {
    \"token\": \"string\" // New JWT token
  }
}
```

#### Error Responses
- 400 Bad Request: Invalid input
- 401 Unauthorized: Invalid or expired token
  ```json
  {
    \"success\": false,
    \"message\": \"Invalid token\",
    \"data\": null
  }
  ```

## Notes
- Tokens are JWT signed with HS256.
- Token claims include: sub (user ID), role, exp, iat.
- Expiration: 24 hours.
- No logout endpoint; handle token invalidation on client-side.
- All endpoints are public and do not require authentication.
