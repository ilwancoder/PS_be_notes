# Protected Notes API - Simple Reference

## Base URL
```
/api/v1/notes
```

## Authentication
All endpoints require:
- Valid JWT token in Authorization header: `Bearer <token>`

## Endpoints

### 1. Create Note
**Method:** `POST /api/v1/notes`

**Request Body:**
```json
{
  "title": "Meeting Notes",
  "content": "Discussed project timeline and deliverables for Q1."
}
```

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

### 2. List Notes
**Method:** `GET /api/v1/notes`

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
    }
  ]
}
```

### 3. Get Note by ID
**Method:** `GET /api/v1/notes/:id`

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

### 4. Update Note
**Method:** `PUT /api/v1/notes/:id`

**Request Body:**
```json
{
  "title": "Updated Meeting Notes",
  "content": "Discussed project timeline, deliverables for Q1, and assigned tasks to team members."
}
```

**Response:**
```json
{
  "success": true,
  "message": "Note updated",
  "data": null
}
```

### 5. Delete Note
**Method:** `DELETE /api/v1/notes/:id`

**Response:**
```json
{
  "success": true,
  "message": "Note deleted",
  "data": null
}
```
