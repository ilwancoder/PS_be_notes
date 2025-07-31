# Dashboard API Documentation

## Overview
Dashboard endpoints provide comprehensive analytics, statistics, and system monitoring capabilities for administrators. All endpoints require admin authentication.

## Authentication
All dashboard endpoints require:
- Valid JWT token in Authorization header: `Bearer <token>`
- User role: `admin`

## Base URL
```
/api/v1/dashboard
```

## Endpoints

### 1. Get Statistics
Get overall system statistics including user and notes metrics.

**Endpoint:** `GET /api/v1/dashboard/statistics`

**Headers:**
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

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

**Response Fields:**
- `totalUsers`: Total number of registered users
- `activeUsers`: Number of users who have logged in recently
- `totalNotes`: Total number of notes in the system
- `averageNotesPerUser`: Average number of notes per user
- `newUsers`: New users registered this month
- `usersToday`: Users registered today
- `notesToday`: Notes created today

---

### 2. Get User Analytics
Get detailed user analytics including registration trends and demographics.

**Endpoint:** `GET /api/v1/dashboard/analytics/users`

**Headers:**
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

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

---

### 3. Get Notes Analytics
Get detailed notes analytics including creation trends and activity patterns.

**Endpoint:** `GET /api/v1/dashboard/analytics/notes`

**Headers:**
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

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

---

### 4. Get System Health
Monitor system health including database status and resource usage.

**Endpoint:** `GET /api/v1/dashboard/health`

**Headers:**
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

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

---

### 5. Get Recent Activities
Get recent system activities and user actions log.

**Endpoint:** `GET /api/v1/dashboard/activities`

**Headers:**
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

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

---

### 6. Get Dashboard Configuration
Get current dashboard configuration for the admin user.

**Endpoint:** `GET /api/v1/dashboard/config`

**Headers:**
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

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

---

### 7. Update Dashboard Configuration
Update dashboard configuration settings.

**Endpoint:** `PUT /api/v1/dashboard/config`

**Headers:**
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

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

## Error Responses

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

### 500 Internal Server Error
```json
{
  "success": false,
  "message": "Failed to get statistics",
  "data": null
}
```

## Usage Examples

### Get System Statistics
```bash
curl -X GET \
  http://localhost:8080/api/v1/dashboard/statistics \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

### Update Dashboard Config
```bash
curl -X PUT \
  http://localhost:8080/api/v1/dashboard/config \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -H "Content-Type: application/json" \
  -d '{
    "theme": "dark",
    "refreshInterval": 30,
    "widgets": ["statistics", "user-analytics"],
    "layout": "grid"
  }'
```
