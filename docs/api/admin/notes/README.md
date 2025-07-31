# Notes Management API Documentation

## Overview
Notes management endpoints allow administrators to access and manage notes from all users in the system. This provides oversight capabilities for content moderation and system administration.

## Authentication
All admin notes endpoints require:
- Valid JWT token in Authorization header: `Bearer <token>`
- User role: `admin`

## Base URL
```
/api/v1/admin
```

## Endpoints

### 1. List Notes by User
Get all notes created by a specific user (admin access only).

**Endpoint:** `GET /api/v1/admin/users/:userId/notes`

**Headers:**
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

**Path Parameters:**
- `userId` (required): ID of the user whose notes to retrieve

**Example:** `GET /api/v1/admin/users/user_123/notes`

**Response:**
```json
{
  "success": true,
  "message": "",
  "data": [
    {
      "id": "note_456",
      "title": "Meeting Notes - Q1 Planning",
      "content": "Discussed quarterly objectives and key milestones for the upcoming quarter. Focus areas include...",
      "userId": "user_123",
      "createdAt": "2024-01-10T09:30:00Z",
      "updatedAt": "2024-01-12T14:20:00Z"
    },
    {
      "id": "note_457",
      "title": "Project Ideas",
      "content": "Collection of innovative project concepts for future development. Ideas include mobile app improvements...",
      "userId": "user_123",
      "createdAt": "2024-01-08T16:45:00Z",
      "updatedAt": "2024-01-08T16:45:00Z"
    },
    {
      "id": "note_458",
      "title": "Daily Standup - Jan 15",
      "content": "Team updates and blockers discussion. John completed the authentication module...",
      "userId": "user_123",
      "createdAt": "2024-01-15T10:00:00Z",
      "updatedAt": "2024-01-15T10:00:00Z"
    }
  ]
}
```

**Response Fields:**
- `id`: Unique note identifier
- `title`: Note title
- `content`: Full note content
- `userId`: ID of the user who created the note
- `createdAt`: Timestamp when the note was created
- `updatedAt`: Timestamp when the note was last modified

## Error Responses

### 400 Bad Request
```json
{
  "success": false,
  "message": "userId is required",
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

### 500 Internal Server Error
```json
{
  "success": false,
  "message": "Failed to retrieve notes",
  "data": null
}
```

## Usage Examples

### Get All Notes for a Specific User
```bash
curl -X GET \
  http://localhost:8080/api/v1/admin/users/user_123/notes \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

### Response Example with Empty Notes
```json
{
  "success": true,
  "message": "",
  "data": []
}
```

## Use Cases

### Content Moderation
Administrators can review user-generated content to ensure compliance with platform policies:

```bash
# Review notes from a specific user
curl -X GET \
  http://localhost:8080/api/v1/admin/users/user_456/notes \
  -H "Authorization: Bearer <admin_token>"
```

### User Support
When users report issues or need assistance, administrators can access their notes to provide better support:

```bash
# Access user's notes for support purposes
curl -X GET \
  http://localhost:8080/api/v1/admin/users/user_789/notes \
  -H "Authorization: Bearer <admin_token>"
```

### System Analytics
Combine with user management endpoints to analyze user engagement and content patterns:

```bash
# Get user info first
curl -X GET \
  http://localhost:8080/api/v1/users/user_123 \
  -H "Authorization: Bearer <admin_token>"

# Then get their notes
curl -X GET \
  http://localhost:8080/api/v1/admin/users/user_123/notes \
  -H "Authorization: Bearer <admin_token>"
```

## Security Considerations

### Access Control
- Only users with `admin` role can access these endpoints
- JWT token must be valid and not expired
- All access is logged for audit purposes

### Privacy
- Admin access to user notes should be used responsibly
- Consider implementing additional logging for admin actions
- Ensure compliance with privacy regulations

### Rate Limiting
Consider implementing rate limiting for admin endpoints to prevent abuse:

```bash
# Example with rate limiting headers
HTTP/1.1 200 OK
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 95
X-RateLimit-Reset: 1642248000
```

## Integration with Other Admin Features

### Combined with User Management
```bash
# Get user statistics including notes count
curl -X GET \
  http://localhost:8080/api/v1/users/stats \
  -H "Authorization: Bearer <admin_token>"

# Then get detailed notes for specific users
curl -X GET \
  http://localhost:8080/api/v1/admin/users/user_123/notes \
  -H "Authorization: Bearer <admin_token>"
```

### Combined with Dashboard Analytics
```bash
# Get overall notes analytics
curl -X GET \
  http://localhost:8080/api/v1/dashboard/analytics/notes \
  -H "Authorization: Bearer <admin_token>"

# Drill down to specific user's notes
curl -X GET \
  http://localhost:8080/api/v1/admin/users/user_123/notes \
  -H "Authorization: Bearer <admin_token>"
```

## Future Enhancements

### Potential Additional Endpoints
- `GET /api/v1/admin/notes` - List all notes across all users with pagination
- `GET /api/v1/admin/notes/:id` - Get specific note details with user information
- `DELETE /api/v1/admin/notes/:id` - Admin delete specific note (content moderation)
- `PUT /api/v1/admin/notes/:id/flag` - Flag note for review

### Search and Filtering
- Add query parameters for content search
- Filter by date ranges, note length, or keywords
- Sort options (newest, oldest, most recent update)

### Bulk Operations
- Bulk export of user notes
- Bulk content moderation actions
- Batch processing for compliance reviews
