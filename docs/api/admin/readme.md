# Admin API Documentation

## Overview
Complete API documentation for administrative endpoints in the Personal Notes Backend system. These endpoints provide comprehensive management capabilities for administrators including user management, system monitoring, analytics, and configuration.

## Quick Navigation
- [Dashboard & Analytics](./dashboard/README.md) - Statistics, analytics, and system monitoring
- [User Management](./users/README.md) - Complete user CRUD operations and role management
- [Notes Management](./notes/README.md) - Admin access to user notes
- [System Management](./system/README.md) - System health, activities, and configuration

## Authentication & Authorization

### Requirements
All admin endpoints require:
1. **Valid JWT Token**: Must be included in Authorization header
2. **Admin Role**: User must have "admin" role in the system

### Headers
```
Authorization: Bearer <jwt_token>
Content-Type: application/json
```

### Middleware Chain
```
JWT Authentication → Role Validation (admin) → Route Handler
```

## Base URL
```
http://localhost:8080/api/v1
```

## Admin Endpoint Categories

### 1. Dashboard & Analytics (`/dashboard`)
- **Statistics**: Total users, active users, notes count, averages
- **User Analytics**: Registration trends, demographics, activity patterns
- **Notes Analytics**: Creation trends, usage patterns
- **System Health**: Database status, server metrics, performance
- **Recent Activities**: System activity logs and user actions
- **Configuration**: Dashboard settings and preferences

### 2. User Management (`/users`)
- **CRUD Operations**: Create, read, update, delete users
- **Role Management**: Change user roles and permissions
- **User Statistics**: Enhanced user listings with activity data
- **Bulk Operations**: Mass user management capabilities

### 3. Notes Management (`/admin/users/:userId/notes`)
- **User Notes Access**: View all notes for any user
- **Content Moderation**: Review user-generated content
- **Data Analysis**: Analyze note patterns across users

### 4. System Management
- **Health Monitoring**: Real-time system health checks
- **Activity Logging**: Comprehensive audit trails
- **Configuration**: System-wide settings management

## Common Response Format

### Success Response
```json
{
  "success": true,
  "message": "Operation completed successfully",
  "data": {
    // Response data object
  }
}
```

### Error Response
```json
{
  "success": false,
  "message": "Error description",
  "data": null
}
```

## HTTP Status Codes

| Code | Description | Usage |
|------|-------------|-------|
| 200 | OK | Successful GET, PUT operations |
| 201 | Created | Successful POST operations |
| 400 | Bad Request | Invalid input data |
| 401 | Unauthorized | Invalid or missing JWT token |
| 403 | Forbidden | Insufficient permissions (non-admin) |
| 404 | Not Found | Resource not found |
| 500 | Internal Server Error | Server-side errors |

## Error Handling

### Authentication Errors
```json
{
  "success": false,
  "message": "Invalid or expired token",
  "data": null
}
```

### Authorization Errors
```json
{
  "success": false,
  "message": "Admin access required",
  "data": null
}
```

### Validation Errors
```json
{
  "success": false,
  "message": "Validation failed: email is required",
  "data": null
}
```

## Security Considerations

### Access Control
- **Role-Based**: Strict admin role requirement
- **Token Validation**: JWT signature and expiration checks
- **Request Validation**: Input sanitization and validation

### Audit & Monitoring
- **Activity Logging**: All admin actions are logged
- **Rate Limiting**: Prevent abuse of admin endpoints
- **IP Tracking**: Monitor admin access patterns

### Data Protection
- **Sensitive Data**: Careful handling of user information
- **Privacy Compliance**: Adherence to data protection regulations
- **Secure Transmission**: HTTPS enforcement in production

## Rate Limiting

### Default Limits
- **Dashboard Endpoints**: 100 requests/minute
- **User Management**: 50 requests/minute
- **System Health**: 20 requests/minute

### Headers
```
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 95
X-RateLimit-Reset: 1642694400
```

## Pagination

### Query Parameters
```
?page=1&limit=10
```

### Response Format
```json
{
  "success": true,
  "message": "Data retrieved successfully",
  "data": {
    "items": [...],
    "pagination": {
      "page": 1,
      "limit": 10,
      "total": 150,
      "totalPages": 15
    }
  }
}
```

## Testing

### Authentication Setup
```bash
# Login as admin to get token
curl -X POST "http://localhost:8080/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"email": "admin@example.com", "password": "admin123"}'

# Use token in subsequent requests
export ADMIN_TOKEN="eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

### Example Test Sequence
```bash
# 1. Check system health
curl -X GET "http://localhost:8080/api/v1/dashboard/health" \
  -H "Authorization: Bearer $ADMIN_TOKEN"

# 2. Get dashboard statistics
curl -X GET "http://localhost:8080/api/v1/dashboard/statistics" \
  -H "Authorization: Bearer $ADMIN_TOKEN"

# 3. List users with stats
curl -X GET "http://localhost:8080/api/v1/users/stats" \
  -H "Authorization: Bearer $ADMIN_TOKEN"
```

## Support & Troubleshooting

### Common Issues
1. **401 Unauthorized**: Check JWT token validity and format
2. **403 Forbidden**: Verify user has admin role
3. **500 Internal Error**: Check server logs and database connectivity

### Debug Headers
```
X-Request-ID: unique-request-identifier
X-Debug-Mode: true (development only)
```

### Logging
All admin operations are logged with:
- User ID and email
- Action performed
- Timestamp
- IP address
- Request details

For detailed endpoint documentation, please refer to the specific feature documentation in their respective directories.
