# Notes Management API - Simple Reference

## Base URL
```
/api/v1/admin
```

## Authentication
All endpoints require:
- Valid JWT token in Authorization header: `Bearer <token>`
- User role: `admin`

## Endpoints

### 1. List Notes by User
**Method:** `GET /api/v1/admin/users/:userId/notes`

**Response:**
```json
{
  "success": true,
  "message": "",
  "data": [
    {
      "id": "note_456",
      "title": "Meeting Notes - Q1 Planning",
      "content": "Discussed quarterly objectives and key milestones...",
      "userId": "user_123",
      "createdAt": "2024-01-10T09:30:00Z",
      "updatedAt": "2024-01-12T14:20:00Z"
    }
  ]
}
```
