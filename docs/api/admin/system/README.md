# Admin System Management API

## Overview
System-level administrative endpoints for monitoring, configuration, and maintenance tasks. These endpoints provide insights into system health and allow configuration of system-wide settings.

## Authentication
- **Required**: JWT Token + Admin Role
- **Headers**: `Authorization: Bearer <jwt_token>`
- **Middleware**: JWT + RequireRole("admin")

## Endpoints

### System Health Check
Monitor overall system health including database connectivity and resource usage.

**Endpoint**: `GET /api/v1/dashboard/health`

**Request Example**:
```bash
curl -X GET "http://localhost:8080/api/v1/dashboard/health" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

**Response Example**:
```json
{
  "success": true,
  "message": "System health retrieved successfully",
  "data": {
    "status": "healthy",
    "database": {
      "status": "connected",
      "responseTime": "2ms",
      "activeConnections": 5,
      "maxConnections": 100
    },
    "server": {
      "uptime": "72h30m15s",
      "memoryUsage": "256MB",
      "cpuUsage": "15%",
      "goroutines": 45
    },
    "api": {
      "requestsPerMinute": 150,
      "averageResponseTime": "45ms",
      "errorRate": "0.2%"
    },
    "timestamp": "2024-01-15T10:30:00Z"
  }
}
```

### Recent Activities Log
View recent system activities and user actions for monitoring and auditing.

**Endpoint**: `GET /api/v1/dashboard/activities`

**Query Parameters**:
- `limit` (optional): Number of activities to return (default: 50, max: 200)
- `type` (optional): Filter by activity type (login, note_created, user_created, etc.)

**Request Example**:
```bash
curl -X GET "http://localhost:8080/api/v1/dashboard/activities?limit=20&type=login" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

**Response Example**:
```json
{
  "success": true,
  "message": "Recent activities retrieved successfully",
  "data": [
    {
      "id": "activity-uuid-1",
      "type": "user_login",
      "userId": "123e4567-e89b-12d3-a456-426614174000",
      "userEmail": "user@example.com",
      "description": "User logged in successfully",
      "ipAddress": "192.168.1.100",
      "userAgent": "Mozilla/5.0...",
      "timestamp": "2024-01-15T10:25:00Z"
    },
    {
      "id": "activity-uuid-2",
      "type": "note_created",
      "userId": "456e7890-e89b-12d3-a456-426614174001",
      "userEmail": "another@example.com",
      "description": "New note created: 'Project Planning'",
      "metadata": {
        "noteId": "note-uuid-123",
        "noteTitle": "Project Planning"
      },
      "timestamp": "2024-01-15T10:20:00Z"
    }
  ]
}
```

### Dashboard Configuration
Get and update dashboard configuration settings for admin users.

#### Get Dashboard Config
**Endpoint**: `GET /api/v1/dashboard/config`

**Request Example**:
```bash
curl -X GET "http://localhost:8080/api/v1/dashboard/config" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

**Response Example**:
```json
{
  "success": true,
  "message": "Dashboard config retrieved successfully",
  "data": {
    "userId": "admin-uuid",
    "theme": "dark",
    "refreshInterval": 30,
    "widgets": [
      "statistics",
      "user_analytics",
      "recent_activities",
      "system_health"
    ],
    "layout": "grid",
    "createdAt": "2024-01-10T08:00:00Z",
    "updatedAt": "2024-01-15T09:30:00Z"
  }
}
```

#### Update Dashboard Config
**Endpoint**: `PUT /api/v1/dashboard/config`

**Request Body**:
```json
{
  "theme": "light",
  "refreshInterval": 60,
  "widgets": [
    "statistics",
    "user_analytics",
    "system_health"
  ],
  "layout": "list"
}
```

**Request Example**:
```bash
curl -X PUT "http://localhost:8080/api/v1/dashboard/config" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -H "Content-Type: application/json" \
  -d '{
    "theme": "light",
    "refreshInterval": 60,
    "widgets": ["statistics", "user_analytics", "system_health"],
    "layout": "list"
  }'
```

**Response Example**:
```json
{
  "success": true,
  "message": "Dashboard config updated successfully",
  "data": {
    "userId": "admin-uuid",
    "theme": "light",
    "refreshInterval": 60,
    "widgets": [
      "statistics",
      "user_analytics",
      "system_health"
    ],
    "layout": "list",
    "updatedAt": "2024-01-15T10:30:00Z"
  }
}
```

## Configuration Options

### Theme Options
- `light`: Light theme
- `dark`: Dark theme
- `auto`: System preference

### Refresh Intervals
- `15`: 15 seconds
- `30`: 30 seconds (default)
- `60`: 1 minute
- `300`: 5 minutes

### Available Widgets
- `statistics`: User and notes statistics
- `user_analytics`: User registration and activity trends
- `notes_analytics`: Notes creation and usage patterns
- `recent_activities`: Recent system activities
- `system_health`: Server and database health

### Layout Options
- `grid`: Grid layout (default)
- `list`: List layout
- `compact`: Compact view

## Error Responses

*Unauthorized (401)*:
```json
{
  "success": false,
  "message": "Invalid or expired token",
  "data": null
}
```

*Forbidden (403)*:
```json
{
  "success": false,
  "message": "Admin access required",
  "data": null
}
```

*Internal Server Error (500)*:
```json
{
  "success": false,
  "message": "Failed to retrieve system information",
  "data": null
}
```

## Security Considerations

- **Admin Only**: All endpoints require admin role
- **Sensitive Data**: Health endpoints may expose system internals
- **Rate Limiting**: Implement appropriate rate limits
- **Audit Logging**: Log all admin system access
- **Data Retention**: Configure appropriate retention for activity logs
