# Protected Notes API

## Overview
Protected endpoints for notes management that can be accessed by any authenticated user. These endpoints allow users to perform CRUD operations on their own notes only.

## Authentication
All protected endpoints require:
- Valid JWT token in Authorization header: `Bearer <token>`

## Base URL
```
/api/v1/notes
```

## Endpoints

### 1. Create Note
Create a new note for the authenticated user.

**Endpoint:** `POST /api/v1/notes`

**Headers:**
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**Request Body:**
```json
{
  "title": "Meeting Notes",
  "content": "Discussed project timeline and deliverables for Q1."
}
```

**Request Fields:**
- `title` (required): Title of the note
- `content` (required): Content of the note

**Response:**
```json
{
  "success": true,
  "message": "Note created",
  "data": {
    "id": "note_123",
    "userId": "user_456",
    "title": "Meeting Notes",
    "content": "Discussed project timeline and deliverables for Q1.",
    "createdAt": "2024-01-15T10:30:00Z",
    "updatedAt": "2024-01-15T10:30:00Z"
  }
}
```

---

### 2. List Notes
Get all notes created by the authenticated user.

**Endpoint:** `GET /api/v1/notes`

**Headers:**
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**Response:**
```json
{
  "success": true,
  "message": "",
  "data": [
    {
      "id": "note_123",
      "userId": "user_456",
      "title": "Meeting Notes",
      "content": "Discussed project timeline and deliverables for Q1.",
      "createdAt": "2024-01-15T10:30:00Z",
      "updatedAt": "2024-01-15T10:30:00Z"
    },
    {
      "id": "note_124",
      "userId": "user_456",
      "title": "Shopping List",
      "content": "Milk, Eggs, Bread, Fruits",
      "createdAt": "2024-01-14T16:45:00Z",
      "updatedAt": "2024-01-14T16:45:00Z"
    }
  ]
}
```

---

### 3. Get Note by ID
Retrieve a specific note by ID (must be owned by the authenticated user).

**Endpoint:** `GET /api/v1/notes/:id`

**Headers:**
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**Path Parameters:**
- `id` (required): Note ID

**Example:** `GET /api/v1/notes/note_123`

**Response:**
```json
{
  "success": true,
  "message": "",
  "data": {
    "id": "note_123",
    "userId": "user_456",
    "title": "Meeting Notes",
    "content": "Discussed project timeline and deliverables for Q1.",
    "createdAt": "2024-01-15T10:30:00Z",
    "updatedAt": "2024-01-15T10:30:00Z"
  }
}
```

---

### 4. Update Note
Update an existing note (must be owned by the authenticated user).

**Endpoint:** `PUT /api/v1/notes/:id`

**Headers:**
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**Path Parameters:**
- `id` (required): Note ID

**Request Body:**
```json
{
  "title": "Updated Meeting Notes",
  "content": "Discussed project timeline, deliverables for Q1, and assigned tasks to team members."
}
```

**Request Fields:**
- `title` (required): Updated title of the note
- `content` (required): Updated content of the note

**Response:**
```json
{
  "success": true,
  "message": "Note updated",
  "data": null
}
```

---

### 5. Delete Note
Delete a note by ID (must be owned by the authenticated user).

**Endpoint:** `DELETE /api/v1/notes/:id`

**Headers:**
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**Path Parameters:**
- `id` (required): Note ID

**Example:** `DELETE /api/v1/notes/note_123`

**Response:**
```json
{
  "success": true,
  "message": "Note deleted",
  "data": null
}
```

## Error Responses

### 400 Bad Request
```json
{
  "success": false,
  "message": "title and content are required",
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

### 404 Not Found
```json
{
  "success": false,
  "message": "Note not found",
  "data": null
}
```

### 500 Internal Server Error
```json
{
  "success": false,
  "message": "Failed to create note",
  "data": null
}
```

## Usage Examples

### Create a New Note
```bash
curl -X POST \
  http://localhost:8080/api/v1/notes \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Meeting Notes",
    "content": "Discussed project timeline and deliverables for Q1."
  }'
```

### Get All User's Notes
```bash
curl -X GET \
  http://localhost:8080/api/v1/notes \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

### Update a Note
```bash
curl -X PUT \
  http://localhost:8080/api/v1/notes/note_123 \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Updated Meeting Notes",
    "content": "Discussed project timeline, deliverables for Q1, and assigned tasks to team members."
  }'
```

### Delete a Note
```bash
curl -X DELETE \
  http://localhost:8080/api/v1/notes/note_123 \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

## Security Considerations

- All endpoints require valid JWT authentication
- Users can only access notes they own
- Input validation is performed on all request bodies
- Proper error handling without exposing sensitive information
