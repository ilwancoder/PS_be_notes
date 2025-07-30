# Notes API Documentation

## Overview
This section documents the note management endpoints. All routes require authentication via JWT token in the Authorization header (Bearer token). Routes are grouped under /v1/notes.

## Routes

### POST /v1/notes
- **Description**: Creates a new note for the authenticated user.
- **Request**:
  - Method: POST
  - Headers: Authorization: Bearer {token}
  - Body (JSON):
    ```json
    {
      "title": "My First Note",
      "content": "This is the content of the note."
    }
    ```
- **Response**:
  - Success (201 Created):
    ```json
    {
      "success": true,
      "message": "Note created",
      "data": {
        "id": "uuid-string",
        "user_id": "uuid-string",
        "title": "My First Note",
        "content": "This is the content of the note.",
        "created_at": "timestamp",
        "updated_at": "timestamp"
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

- **Code Snippet** (Handler Example):
  ```go
  func (h *Handler) Create(c fiber.Ctx) error {
    var req struct {
      Title   string `json:"title"`
      Content string `json:"content"`
    }
    if err := c.BodyParser(&req); err != nil {
      return response.JSON(c, fiber.StatusBadRequest, false, errs.ErrInvalidInput.Error(), nil)
    }
    userId := c.Locals("userId").(string)
    note, err := h.service.Create(userId, req.Title, req.Content)
    if err != nil {
      return response.JSON(c, fiber.StatusInternalServerError, false, err.Error(), nil)
    }
    return response.JSON(c, fiber.StatusCreated, true, "Note created", note)
  }
  ```

- **Notes**:
  - Notes are tied to the user's ID from the JWT.
  - Title and content are required.

### GET /v1/notes
- **Description**: Lists all notes for the authenticated user.
- **Request**:
  - Method: GET
  - Headers: Authorization: Bearer {token}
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
  func (h *Handler) List(c fiber.Ctx) error {
    userId := c.Locals("userId").(string)
    notes, err := h.service.List(userId)
    if err != nil {
      return response.JSON(c, fiber.StatusInternalServerError, false, err.Error(), nil)
    }
    return response.JSON(c, fiber.StatusOK, true, "", notes)
  }
  ```

- **Notes**:
  - Returns an array of notes owned by the user.

### GET /v1/notes/:id
- **Description**: Retrieves a specific note by ID for the authenticated user.
- **Request**:
  - Method: GET
  - Headers: Authorization: Bearer {token}
  - Params: id (UUID string)
- **Response**:
  - Success (200 OK):
    ```json
    {
      "success": true,
      "message": "",
      "data": {
        "id": "uuid-string",
        "user_id": "uuid-string",
        "title": "Note Title",
        "content": "Note Content",
        "created_at": "timestamp",
        "updated_at": "timestamp"
      }
    }
    ```
  - Error (404 Not Found):
    ```json
    {
      "success": false,
      "message": "Note not found",
      "data": null
    }
    ```

- **Code Snippet** (Handler Example):
  ```go
  func (h *Handler) Get(c fiber.Ctx) error {
    id := c.Params("id")
    userId := c.Locals("userId").(string)
    note, err := h.service.Get(id, userId)
    if err != nil {
      return response.JSON(c, fiber.StatusNotFound, false, err.Error(), nil)
    }
    return response.JSON(c, fiber.StatusOK, true, "", note)
  }
  ```

- **Notes**:
  - Ensures the note belongs to the requesting user.

### PUT /v1/notes/:id
- **Description**: Updates a specific note by ID for the authenticated user.
- **Request**:
  - Method: PUT
  - Headers: Authorization: Bearer {token}
  - Params: id (UUID string)
  - Body (JSON):
    ```json
    {
      "title": "Updated Title",
      "content": "Updated Content"
    }
    ```
- **Response**:
  - Success (200 OK):
    ```json
    {
      "success": true,
      "message": "Note updated",
      "data": null
    }
    ```
  - Error (400 Bad Request):
    ```json
    {
      "success": false,
      "message": "Invalid input",
      "data": null
    }
    ```

- **Code Snippet** (Handler Example):
  ```go
  func (h *Handler) Update(c fiber.Ctx) error {
    id := c.Params("id")
    var req struct {
      Title   string `json:"title"`
      Content string `json:"content"`
    }
    if err := c.BodyParser(&req); err != nil {
      return response.JSON(c, fiber.StatusBadRequest, false, errs.ErrInvalidInput.Error(), nil)
    }
    userId := c.Locals("userId").(string)
    err := h.service.Update(id, userId, req.Title, req.Content)
    if err != nil {
      return response.JSON(c, fiber.StatusInternalServerError, false, err.Error(), nil)
    }
    return response.JSON(c, fiber.StatusOK, true, "Note updated", nil)
  }
  ```

- **Notes**:
  - Partial updates are allowed; only provided fields are updated.

### DELETE /v1/notes/:id
- **Description**: Deletes a specific note by ID for the authenticated user.
- **Request**:
  - Method: DELETE
  - Headers: Authorization: Bearer {token}
  - Params: id (UUID string)
- **Response**:
  - Success (200 OK):
    ```json
    {
      "success": true,
      "message": "Note deleted",
      "data": null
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
  func (h *Handler) Delete(c fiber.Ctx) error {
    id := c.Params("id")
    userId := c.Locals("userId").(string)
    err := h.service.Delete(id, userId)
    if err != nil {
      return response.JSON(c, fiber.StatusInternalServerError, false, err.Error(), nil)
    }
    return response.JSON(c, fiber.StatusOK, true, "Note deleted", nil)
  }
  ```

- **Notes**:
  - Permanent deletion; no soft delete.
