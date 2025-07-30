# Auth API Documentation

## Overview
This section documents the authentication-related endpoints for user registration, login, and token refresh. All endpoints are public and do not require authentication.

## Routes

### POST /v1/auth/register
- **Description**: Registers a new user with email and password.
- **Request**:
  - Method: POST
  - Body (JSON):
    ```json
    {
      "email": "user@example.com",
      "password": "securepassword123"
    }
    ```
- **Response**:
  - Success (201 Created):
    ```json
    {
      "success": true,
      "message": "User registered",
      "data": {
        "id": "uuid-string",
        "email": "user@example.com",
        "role": "user",
        "created_at": "timestamp"
      }
    }
    ```
  - Error (400 Bad Request, e.g., invalid input):
    ```json
    {
      "success": false,
      "message": "Invalid input",
      "data": null
    }
    ```
  - Error (500 Internal Server Error, e.g., email already exists):
    ```json
    {
      "success": false,
      "message": "Email already registered",
      "data": null
    }
    ```

- **Code Snippet** (Handler Example):
  ```go
  func (h *Handler) Register(c fiber.Ctx) error {
    var req struct {
      Email    string `json:"email"`
      Password string `json:"password"`
    }
    if err := c.BodyParser(&req); err != nil {
      return response.JSON(c, fiber.StatusBadRequest, false, errs.ErrInvalidInput.Error(), nil)
    }
    user, err := h.service.Register(req.Email, req.Password)
    if err != nil {
      return response.JSON(c, fiber.StatusInternalServerError, false, err.Error(), nil)
    }
    return response.JSON(c, fiber.StatusCreated, true, "User registered", user)
  }
  ```

- **Notes**:
  - Passwords are hashed using bcrypt.
  - Default role is "user".
  - Ensure email is unique; duplicates will return an error.

### POST /v1/auth/login
- **Description**: Authenticates a user and returns a JWT token.
- **Request**:
  - Method: POST
  - Body (JSON):
    ```json
    {
      "email": "user@example.com",
      "password": "securepassword123"
    }
    ```
- **Response**:
  - Success (200 OK):
    ```json
    {
      "success": true,
      "message": "Login successful",
      "data": {
        "token": "jwt-token-string"
      }
    }
    ```
  - Error (401 Unauthorized, e.g., invalid credentials):
    ```json
    {
      "success": false,
      "message": "Invalid credentials",
      "data": null
    }
    ```

- **Code Snippet** (Handler Example):
  ```go
  func (h *Handler) Login(c fiber.Ctx) error {
    var req struct {
      Email    string `json:"email"`
      Password string `json:"password"`
    }
    if err := c.BodyParser(&req); err != nil {
      return response.JSON(c, fiber.StatusBadRequest, false, errs.ErrInvalidInput.Error(), nil)
    }
    token, err := h.service.Login(req.Email, req.Password)
    if err != nil {
      return response.JSON(c, fiber.StatusUnauthorized, false, err.Error(), nil)
    }
    return response.JSON(c, fiber.StatusOK, true, "Login successful", map[string]string{"token": token})
  }
  ```

- **Notes**:
  - Token expires after a configurable duration (e.g., 15 minutes).
  - Use the token in Authorization header for protected routes.

### POST /v1/auth/refresh
- **Description**: Refreshes an existing JWT token.
- **Request**:
  - Method: POST
  - Body (JSON):
    ```json
    {
      "token": "existing-jwt-token-string"
    }
    ```
- **Response**:
  - Success (200 OK):
    ```json
    {
      "success": true,
      "message": "Token refreshed",
      "data": {
        "token": "new-jwt-token-string"
      }
    }
    ```
  - Error (401 Unauthorized, e.g., invalid token):
    ```json
    {
      "success": false,
      "message": "Invalid token",
      "data": null
    }
    ```

- **Code Snippet** (Handler Example):
  ```go
  func (h *Handler) Refresh(c fiber.Ctx) error {
    var req struct {
      Token string `json:"token"`
    }
    if err := c.BodyParser(&req); err != nil {
      return response.JSON(c, fiber.StatusBadRequest, false, errs.ErrInvalidInput.Error(), nil)
    }
    newToken, err := h.service.Refresh(req.Token)
    if err != nil {
      return response.JSON(c, fiber.StatusUnauthorized, false, err.Error(), nil)
    }
    return response.JSON(c, fiber.StatusOK, true, "Token refreshed", map[string]string{"token": newToken})
  }
  ```

- **Notes**:
  - Only valid, non-expired tokens can be refreshed.
  - New token has the same claims but refreshed expiration.
