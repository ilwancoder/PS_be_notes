# Admin System Management API - Simple Reference

## Base URL
```
/api/v1
```

## Authentication
All endpoints require:
- Valid JWT token in Authorization header: `Bearer <token>`
- User role: `admin`

## Endpoints

### 1. System Health Check
**Method:** `GET /api/v1/dashboard/health`

**Response:**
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

### 2. Recent Activities Log
**Method:** `GET /api/v1/dashboard/activities`

**Response:**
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
    }
  ]
}
```

### 3. Get Dashboard Configuration
**Method:** `GET /api/v1/dashboard/config`

**Response:**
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

### 4. Update Dashboard Configuration
**Method:** `PUT /api/v1/dashboard/config`

**Request Body:**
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

**Response:**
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
