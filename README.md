# Shield Auth - Golang Backend Auth and Rate Limit

A production-ready backend project demonstrating authentication, refresh token rotation, distributed rate limiting, and secure architecture. 

## Features
- User registration and login
- JWT access token + refresh token with rotation and revocation
- Distributed Rate Limiter using Redis (per user)
- Role-based access control (RBAC)
- PostgreSQL as primary database
- Dockerized environment with Redis and RedisInsight

## Architecture

- Clean architecture: repository, service, handler, middleware
- Redis for distributed rate limiting
- JWT for stateless authentication
- Migration-ready DB using golang-migrate

## Quick Start

1. Clone the repo
2. Copy `.env.example` to `.env` and configure
3. Start services:

```bash
docker-compose up -d
```

---

## System Design Diagram

```mermaid
flowchart LR
    Client -->|HTTP| API[Shield Auth API]
    API --> AuthMiddleware[JWT Auth Middleware]
    API --> RateLimiter[Redis Rate Limiter]
    AuthMiddleware --> DB[(PostgreSQL)]
    RateLimiter --> Redis[(Redis)]
    API --> Handlers[Handlers]
    Handlers --> Services[Services Layer]
    Services --> Repositories[Repository Layer]
    Repositories --> DB
    Admin -->|RedisInsight UI| Redis
```

--- 

## Testing / Verification

Untuk memastikan semua fitur bekerja end-to-end, lakukan langkah berikut:

### 1️⃣ User Registration
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
-H "Content-Type: application/json" \
-d '{"email":"test@example.com","password":"secret"}'
```

Endpoint: POST /api/v1/auth/register
Body: {"email":"test@example.com","password":"secret"}
Expected: 201 Created, user baru dibuat di DB tanpa menyimpan password plaintext
Purpose: memastikan flow register aman dan database tersimpan

### 2️⃣ User Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
-H "Content-Type: application/json" \
-d '{"email":"test@example.com","password":"secret"}'
```

Endpoint: POST /api/v1/auth/login
Body: {"email":"test@example.com","password":"secret"}
Expected: 200 OK, menerima access_token + refresh_token
Purpose: memastikan JWT dibuat dengan secret yang benar dan siap dipakai untuk auth

### 3️⃣ Protected Endpoint Access
```bash
ACCESS_TOKEN="<paste_access_token_dari_login>"
curl -H "Authorization: Bearer $ACCESS_TOKEN" http://localhost:8080/api/v1/users/me
```

Endpoint: GET /api/v1/users/me
Header: Authorization: Bearer <access_token>
Expected: 200 OK, menampilkan data user
Test invalid token: tanpa token atau token salah → 401 Unauthorized
Purpose: memastikan middleware JWT validasi token & proteksi endpoint

### 4️⃣ Rate Limiter (Distributed, per user)
```bash
for i in {1..7}; do
  curl -H "Authorization: Bearer $ACCESS_TOKEN" http://localhost:8080/api/v1/users/me
done
```

Endpoint: salah satu protected route (misal /users/me)
Lakukan beberapa request lebih dari limit (misal 5 request per menit)
Expected: request ke-1..5 → 200 OK, request ke-6 → 429 Too Many Requests
Purpose: memastikan limiter per user berjalan, Redis menyimpan state, mendukung distributed environment

### 5️⃣ Refresh Token Rotation & Revocation
```bash
REFRESH_TOKEN="<paste_refresh_token_dari_login>"
curl -X POST http://localhost:8080/api/v1/auth/refresh \
-H "Content-Type: application/json" \
-d "{\"refresh_token\":\"$REFRESH_TOKEN\"}"
```

Endpoint: POST /api/v1/auth/refresh
Body: {"refresh_token":"<old_refresh_token>"}
Expected: menerima new access_token + refresh_token, old refresh token otomatis revoked
Test: reuse old refresh token → harus gagal (401 Unauthorized)
Purpose: memastikan flow refresh token aman, tidak ada token lama yang bisa dipakai ulang

### 6️⃣ Role-based Access Control (RBAC)
```bash
# Test endpoint admin-only
ADMIN_TOKEN="<paste_admin_access_token>"
curl -H "Authorization: Bearer $ADMIN_TOKEN" http://localhost:8080/api/v1/admin/dashboard

# Test user biasa
curl -H "Authorization: Bearer $ACCESS_TOKEN" http://localhost:8080/api/v1/admin/dashboard
```

Buat endpoint admin-only (misal /api/v1/admin/dashboard)
Test dengan user biasa → 403 Forbidden
Test dengan admin token → 200 OK
Purpose: memastikan akses sesuai role, membatasi hak akses sensitive

### 7️⃣ Database & Redis Integration Check
PostgreSQL: pastikan tabel users, refresh_tokens terisi sesuai action
Redis: cek keys rate_limit:user:<user_id> untuk rate limiter, refresh_tokens:* jika digunakan
Purpose: memastikan semua state dan metadata tersimpan sesuai design

### 8️⃣ Monitoring (Optional)
RedisInsight: buka http://localhost:5540 → connect ke Redis container
Bisa memantau key count, expirations, rate limiter state
Purpose: memudahkan observasi distribusi rate limiter dan refresh token state