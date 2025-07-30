# Admin API Documentation

## Overview
This section documents the admin-only endpoints for managing users and their notes. Routes require authentication via JWT and "admin" role. Grouped under /v1/admin.

## Routes

### GET /v1/admin/users
- **Description**: Lists all users (admin only).
- **Request**:
  - Method: GET
  - Headers: Authorization: Bearer {token} (with admin role)
- **Response**:
  - Success (200 OK):
    ```json
    {
      "success": true,
      "message": "",
      "data": [
        {
          "id": "uuid-string",
          "email": "user@example.com",
          "role": "user",
          "created_at": "timestamp"
        }
      ]
    }
    ```
  - Error (500 Internal Server Error):
    ```json
    {
      "success": false,
      "message": "Internal server error",
      "data": null
    }
    ```

- **Code Snippet** (Handler Example):
  ```go
  func (h *Handler) ListUsers(c fiber.Ctx) error {
    users, err := h.service.ListUsers()
    if err != nil {
      return response.JSON(c, fiber.StatusInternalServerError, false, err.Error(), nil)
    }
    return response.JSON(c, fiber.StatusOK, true, "", users)
  }
  ```

- **Notes**:
  - Returns all users without passwords.

### GET /v1/admin/users/:userId/notes
- **Description**: Lists all notes for a specific user (admin only).
- **Request**:
  - Method: GET
  - Headers: Authorization: Bearer {token} (with admin role)
  - Params: userId (UUID string)
- **Response**:
  - Success (200 OK):
    ```json
    {
      "success": true,
      "message": "",
      "data": [
        {
          "id": "uuid-string",
          "user_id": "uuid-string",
          "title": "Note Title",
          "content": "Note Content",
          "created_at": "timestamp",
          "updated_at": "timestamp"
        }
      ]
    }
    ```
  - Error (500 Internal Server Error):
    ```json
    {
      "success": false,
      "message": "Internal server error",
      "data": null
    }
    ```

- **Code Snippet** (Handler Example):
  ```go
  func (h *Handler) ListNotesByUser(c fiber.Ctx) error {
    userId := c.Params("userId")
    notes, err := h.service.ListNotesByUser(userId)
    if err != nil {
      return response.JSON(c, fiber.StatusInternalServerError, false, err.Error(), nil)
    }
    return response.JSON(c, fiber.StatusOK, true, "", notes)
  }
  ```

- **Notes**:
  - Admin can view any user's notes.
  - Ensure userId is valid UUID.
