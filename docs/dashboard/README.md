# Dashboard API Documentation

Dokumentasi lengkap untuk API Dashboard Simple Notes yang menyediakan statistik real-time, analytics, dan monitoring sistem.

## Base URL
```
/v1/dashboard
```

## Authentication
Semua endpoint dashboard memerlukan JWT token yang valid dalam header Authorization:
```
Authorization: Bearer <jwt-token>
```

## Endpoints Overview

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/statistics` | Mendapatkan statistik umum dashboard |
| GET | `/analytics/users` | Analytics data pengguna |
| GET | `/analytics/notes` | Analytics data catatan |
| GET | `/health` | Status kesehatan sistem |
| GET | `/activities` | Aktivitas terbaru |
| GET | `/config` | Konfigurasi dashboard pengguna |
| PUT | `/config` | Update konfigurasi dashboard |

---

## 1. Get Statistics

Mendapatkan statistik umum untuk dashboard.

### Request
```http
GET /v1/dashboard/statistics
Authorization: Bearer <jwt-token>
```

### Response
```json
{
  "code": 200,
  "success": true,
  "message": "Statistics retrieved successfully",
  "data": {
    "totalUsers": 150,
    "totalNotes": 1250,
    "activeUsers": 45,
    "newUsers": 12,
    "notesToday": 23,
    "usersToday": 5
  }
}
```

### Response Fields
- `totalUsers` (int): Total jumlah pengguna terdaftar
- `totalNotes` (int): Total jumlah catatan
- `activeUsers` (int): Pengguna aktif (24 jam terakhir)
- `newUsers` (int): Pengguna baru (24 jam terakhir)
- `notesToday` (int): Catatan dibuat hari ini
- `usersToday` (int): Pengguna baru hari ini

---

## 2. Get User Analytics

Mendapatkan data analytics pengguna dalam periode tertentu.

### Request
```http
GET /v1/dashboard/analytics/users?days=30
Authorization: Bearer <jwt-token>
```

### Query Parameters
- `days` (optional, default: 30): Jumlah hari untuk analytics (1-365)

### Response
```json
{
  "code": 200,
  "success": true,
  "message": "User analytics retrieved successfully",
  "data": [
    {
      "date": "2024-01-01",
      "registrations": 10,
      "logins": 150,
      "activeUsers": 120
    },
    {
      "date": "2024-01-02",
      "registrations": 8,
      "logins": 160,
      "activeUsers": 125
    },
    {
      "date": "2024-01-03",
      "registrations": 12,
      "logins": 145,
      "activeUsers": 118
    }
  ]
}
```

### Response Fields
- `date` (string): Tanggal dalam format YYYY-MM-DD
- `registrations` (int): Jumlah registrasi pengguna baru
- `logins` (int): Jumlah login
- `activeUsers` (int): Jumlah pengguna aktif

---

## 3. Get Notes Analytics

Mendapatkan data analytics catatan dalam periode tertentu.

### Request
```http
GET /v1/dashboard/analytics/notes?days=30
Authorization: Bearer <jwt-token>
```

### Query Parameters
- `days` (optional, default: 30): Jumlah hari untuk analytics (1-365)

### Response
```json
{
  "code": 200,
  "success": true,
  "message": "Notes analytics retrieved successfully",
  "data": [
    {
      "date": "2024-01-01",
      "notesCreated": 45,
      "notesUpdated": 23,
      "notesDeleted": 2
    },
    {
      "date": "2024-01-02",
      "notesCreated": 52,
      "notesUpdated": 31,
      "notesDeleted": 1
    },
    {
      "date": "2024-01-03",
      "notesCreated": 38,
      "notesUpdated": 19,
      "notesDeleted": 3
    }
  ]
}
```

### Response Fields
- `date` (string): Tanggal dalam format YYYY-MM-DD
- `notesCreated` (int): Jumlah catatan dibuat
- `notesUpdated` (int): Jumlah catatan diupdate
- `notesDeleted` (int): Jumlah catatan dihapus

---

## 4. Get System Health

Mendapatkan status kesehatan sistem.

### Request
```http
GET /v1/dashboard/health
Authorization: Bearer <jwt-token>
```

### Response
```json
{
  "code": 200,
  "success": true,
  "message": "System health retrieved successfully",
  "data": {
    "status": "healthy",
    "databaseStatus": "up",
    "uptime": "2d 14h 30m",
    "memoryUsage": 75,
    "cpuUsage": 45
  }
}
```

### Response Fields
- `status` (string): Status sistem keseluruhan ("healthy", "warning", "critical")
- `databaseStatus` (string): Status database ("up", "down", "slow")
- `uptime` (string): Waktu sistem berjalan
- `memoryUsage` (int): Penggunaan memori dalam persen
- `cpuUsage` (int): Penggunaan CPU dalam persen

---

## 5. Get Recent Activities

Mendapatkan daftar aktivitas terbaru sistem.

### Request
```http
GET /v1/dashboard/activities?limit=20
Authorization: Bearer <jwt-token>
```

### Query Parameters
- `limit` (optional, default: 20): Jumlah aktivitas yang ditampilkan (1-100)

### Response
```json
{
  "code": 200,
  "success": true,
  "message": "Recent activities retrieved successfully",
  "data": [
    {
      "id": "act_123456",
      "type": "user_registration",
      "description": "New user registered",
      "userId": "user_789",
      "userName": "john_doe",
      "timestamp": "2024-01-15T10:30:00Z",
      "details": {
        "email": "john@example.com",
        "source": "web"
      }
    },
    {
      "id": "act_123457",
      "type": "note_created",
      "description": "Note created",
      "userId": "user_456",
      "userName": "jane_smith",
      "timestamp": "2024-01-15T10:25:00Z",
      "details": {
        "noteId": "note_789",
        "title": "Meeting Notes"
      }
    }
  ]
}
```

### Response Fields
- `id` (string): ID unik aktivitas
- `type` (string): Tipe aktivitas
- `description` (string): Deskripsi aktivitas
- `userId` (string, nullable): ID pengguna yang melakukan aktivitas
- `userName` (string, nullable): Nama pengguna
- `timestamp` (string): Waktu aktivitas dalam format ISO 8601
- `details` (object): Detail tambahan aktivitas

### Activity Types
- `user_registration`: Registrasi pengguna baru
- `user_login`: Login pengguna
- `note_created`: Catatan dibuat
- `note_updated`: Catatan diupdate
- `note_deleted`: Catatan dihapus
- `admin_action`: Aksi admin

---

## 6. Get Dashboard Config

Mendapatkan konfigurasi dashboard pengguna.

### Request
```http
GET /v1/dashboard/config
Authorization: Bearer <jwt-token>
```

### Response
```json
{
  "code": 200,
  "success": true,
  "message": "Dashboard config retrieved successfully",
  "data": {
    "id": "config_123",
    "userId": "user_456",
    "theme": "dark",
    "refreshInterval": 30,
    "widgets": [
      "statistics",
      "user_analytics",
      "notes_analytics",
      "system_health"
    ],
    "layout": "grid",
    "createdAt": "2024-01-01T00:00:00Z",
    "updatedAt": "2024-01-15T10:30:00Z"
  }
}
```

### Response Fields
- `id` (string): ID konfigurasi
- `userId` (string): ID pengguna
- `theme` (string): Tema dashboard ("light", "dark")
- `refreshInterval` (int): Interval refresh dalam detik (5-300)
- `widgets` (array): Daftar widget yang aktif
- `layout` (string): Layout dashboard
- `createdAt` (string): Waktu dibuat
- `updatedAt` (string): Waktu terakhir diupdate

---

## 7. Update Dashboard Config

Mengupdate konfigurasi dashboard pengguna.

### Request
```http
PUT /v1/dashboard/config
Authorization: Bearer <jwt-token>
Content-Type: application/json
```

### Request Body
```json
{
  "theme": "dark",
  "refreshInterval": 60,
  "widgets": [
    "statistics",
    "user_analytics",
    "system_health"
  ],
  "layout": "grid"
}
```

### Request Fields
- `theme` (string, required): Tema dashboard ("light", "dark")
- `refreshInterval` (int, required): Interval refresh dalam detik (5-300)
- `widgets` (array, optional): Daftar widget yang aktif
- `layout` (string, optional): Layout dashboard

### Response
```json
{
  "code": 200,
  "success": true,
  "message": "Dashboard config updated successfully",
  "data": null
}
```

---

## Error Responses

### 400 Bad Request
```json
{
  "code": 400,
  "success": false,
  "message": "Invalid days parameter",
  "data": null
}
```

### 401 Unauthorized
```json
{
  "code": 401,
  "success": false,
  "message": "Unauthorized",
  "data": null
}
```

### 500 Internal Server Error
```json
{
  "code": 500,
  "success": false,
  "message": "Internal server error",
  "data": null
}
```

---

## Usage Examples

### JavaScript/Fetch
```javascript
// Get statistics
const getStatistics = async () => {
  const response = await fetch('/v1/dashboard/statistics', {
    headers: {
      'Authorization': `Bearer ${token}`
    }
  });
  const data = await response.json();
  return data;
};

// Update config
const updateConfig = async (config) => {
  const response = await fetch('/v1/dashboard/config', {
    method: 'PUT',
    headers: {
      'Authorization': `Bearer ${token}`,
      'Content-Type': 'application/json'
    },
    body: JSON.stringify(config)
  });
  const data = await response.json();
  return data;
};
```

### cURL
```bash
# Get statistics
curl -X GET "http://localhost:3000/v1/dashboard/statistics" \
  -H "Authorization: Bearer your-jwt-token"

# Get user analytics for 7 days
curl -X GET "http://localhost:3000/v1/dashboard/analytics/users?days=7" \
  -H "Authorization: Bearer your-jwt-token"

# Update dashboard config
curl -X PUT "http://localhost:3000/v1/dashboard/config" \
  -H "Authorization: Bearer your-jwt-token" \
  -H "Content-Type: application/json" \
  -d '{
    "theme": "dark",
    "refreshInterval": 60,
    "widgets": ["statistics", "user_analytics"]
  }'
```

---

## Rate Limiting

Dashboard API endpoints memiliki rate limiting:
- **Statistics**: 60 requests per minute
- **Analytics**: 30 requests per minute  
- **Activities**: 100 requests per minute
- **Config**: 20 requests per minute

## Caching

Beberapa endpoint menggunakan caching untuk performa:
- Statistics: Cache 1 menit
- Analytics: Cache 5 menit
- System Health: Cache 30 detik

## Notes

1. Semua timestamp menggunakan format ISO 8601 UTC
2. Analytics data dibatasi maksimal 365 hari
3. Konfigurasi dashboard bersifat per-user
4. Widget yang tersedia: `statistics`, `user_analytics`, `notes_analytics`, `system_health`, `recent_activities`
5. Layout yang didukung: `grid`, `list`, `compact`
