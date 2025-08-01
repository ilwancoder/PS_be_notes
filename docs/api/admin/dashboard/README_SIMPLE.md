# Dashboard API - Simple Reference

## Base URL
```
/api/v1/dashboard
```

## Authentication
All endpoints require:
- Valid JWT token in Authorization header: `Bearer <token>`
- User role: `admin`

## Endpoints

### 1. Get Statistics
**Method:** `GET /api/v1/dashboard/statistics`

**Response:**
```json
{
  "success": true,
  "message": "Statistics retrieved successfully",
  "data": {
    "totalUsers": 150,
    "activeUsers": 89,
    "totalNotes": 1247,
    "averageNotesPerUser": 8.31,
    "newUsers": 12,
    "usersToday": 3,
    "notesToday": 45
  }
}
```

### 2. Get User Analytics
**Method:** `GET /api/v1/dashboard/analytics/users`

**Response:**
```json
{
  "success": true,
  "message": "User analytics retrieved successfully",
  "data": {
    "registrationTrends": [
      {
        "date": "2024-01-01",
        "count": 15
      },
      {
        "date": "2024-01-02",
        "count": 23
      }
    ],
    "demographics": {
      "roleDistribution": {
        "admin": 2,
        "user": 148
      },
      "activityPatterns": {
        "daily": 45,
        "weekly": 89,
        "monthly": 150
      }
    }
  }
}
```

### 3. Get Notes Analytics
**Method:** `GET /api/v1/dashboard/analytics/notes`

**Response:**
```json
{
  "success": true,
  "message": "Notes analytics retrieved successfully",
  "data": {
    "creationTrends": [
      {
        "date": "2024-01-01",
        "count": 67
      },
      {
        "date": "2024-01-02",
        "count": 89
      }
    ],
    "activityPatterns": {
      "averageLength": 245,
      "mostActiveHours": [14, 15, 16],
      "topCategories": ["work", "personal", "ideas"]
    }
  }
}
```

### 4. Get System Health
**Method:** `GET /api/v1/dashboard/health`

**Response:**
```json
{
  "success": true,
  "message": "System health retrieved successfully",
  "data": {
    "database": {
      "status": "healthy",
      "connectionPool": {
        "active": 5,
        "idle": 10,
        "max": 20
      },
      "responseTime": "2ms"
    },
    "system": {
      "uptime": "72h 15m 30s",
      "memoryUsage": "45%",
      "cpuUsage": "12%",
      "diskUsage": "67%"
    },
    "api": {
      "requestsPerMinute": 145,
      "averageResponseTime": "150ms",
      "errorRate": "0.02%"
    }
  }
}
```

### 5. Get Recent Activities
**Method:** `GET /api/v1/dashboard/activities`

**Response:**
```json
{
  "success": true,
  "message": "Recent activities retrieved successfully",
  "data": {
    "activities": [
      {
        "id": "act_123",
        "type": "user_login",
        "userId": "user_456",
        "userEmail": "john@example.com",
        "timestamp": "2024-01-15T10:30:00Z",
        "details": {
          "ip": "192.168.1.100",
          "userAgent": "Mozilla/5.0..."
        }
      },
      {
        "id": "act_124",
        "type": "note_created",
        "userId": "user_789",
        "userEmail": "jane@example.com",
        "timestamp": "2024-01-15T10:25:00Z",
        "details": {
          "noteId": "note_101",
          "title": "Meeting Notes"
        }
      }
    ],
    "pagination": {
      "total": 1250,
      "page": 1,
      "limit": 20,
      "hasNext": true
    }
  }
}
```

### 6. Get Dashboard Configuration
**Method:** `GET /api/v1/dashboard/config`

**Response:**
```json
{
  "success": true,
  "message": "Dashboard config retrieved successfully",
  "data": {
    "userId": "admin_123",
    "theme": "dark",
    "refreshInterval": 30,
    "widgets": [
      "statistics",
      "user-analytics",
      "notes-analytics",
      "system-health"
    ],
    "layout": "grid",
    "createdAt": "2024-01-01T00:00:00Z",
    "updatedAt": "2024-01-15T10:30:00Z"
  }
}
```

### 7. Update Dashboard Configuration
**Method:** `PUT /api/v1/dashboard/config`

**Request Body:**
```json
{
  "theme": "light",
  "refreshInterval": 60,
  "widgets": [
    "statistics",
    "user-analytics",
    "system-health"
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
    "userId": "admin_123",
    "theme": "light",
    "refreshInterval": 60,
    "widgets": [
      "statistics",
      "user-analytics",
      "system-health"
    ],
    "layout": "list",
    "updatedAt": "2024-01-15T11:00:00Z"
  }
}
```
