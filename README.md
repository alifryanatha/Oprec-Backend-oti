# Penugasan Backend Open Recruitment 2026

RESTful API menggunakan **Golang (Gin + GORM + PostgreSQL)** untuk penugasan Open Recruitment Backend 2026.

- **URL Deployment (Live):** [https://oprec-backend-oti-production.up.railway.app](https://oprec-backend-oti-production.up.railway.app) (Health Check: [`/health`](https://oprec-backend-oti-production.up.railway.app/health))
- **Postman Collection:** [postman_collection.json](./postman_collection.json)

---

## Tech Stack & Fitur

- **Bahasa & Framework:** Golang + Gin
- **DBMS Relational:** PostgreSQL via GORM (`users` berelasi *One-to-Many* dengan `items` melalui `user_id`), mendukung SQLite untuk pengetesan lokal
- **Authentication:** Register & Login menggunakan **JWT (HS256)** dan hashing password **bcrypt**
- **Authorization:**
  - *Ownership check*: User hanya bisa melihat, mengedit, dan menghapus `item` miliknya sendiri
  - *Role-Based Access Control (RBAC)*: Endpoint `/api/admin/users` khusus role `admin`
- **Error Handling Terpusat:** Menggunakan custom `AppError` (`400`, `401`, `403`, `404`, `409`, `500`) dengan pembedaan `gorm.ErrRecordNotFound` vs internal DB error serta format validasi per-field tanpa membocorkan error internal ke client
- **Security:**
  - **Anti SQL Injection:** Seluruh query database memakai *parameterized query* (`?`) dari GORM
  - **Validasi Input:** Menggunakan binding validator (`required`, `email`, `min`, `oneof`)
  - **Proteksi Data Sensitif:** Password di-hash dengan bcrypt dan disembunyikan dari JSON (`json:"-"`)
  - **CORS & Security Headers dasar**
- **Fitur Tambahan:** Pencarian (`?search=`), filter status (`?status=`), automated testing (`go test`), dan Docker deployment

---

## Struktur Folder

```text
├── main.go
├── main_test.go
├── config/
│   └── database.go
├── models/
│   └── models.go
├── middleware/
│   └── auth_middleware.go
├── response/
│   └── response.go
├── repositories/
│   ├── user_repository.go
│   └── item_repository.go
├── services/
│   ├── auth_service.go
│   └── item_service.go
├── handlers/
│   ├── auth_handler.go
│   └── item_handler.go
├── postman_collection.json
├── Dockerfile
└── render.yaml
```

---

## Cara Menjalankan di Lokal

1. Copy `.env.example` menjadi `.env`:
   ```bash
   cp .env.example .env
   ```
2. Jalankan server:
   ```bash
   go run .
   ```
   Server berjalan di `http://localhost:8080`.
3. Menjalankan automated test:
   ```bash
   go test -v ./...
   ```

---

## Dokumentasi API & Postman

Import file [`postman_collection.json`](./postman_collection.json) ke Postman. Saat menjalankan request **Login**, token JWT otomatis tersimpan ke variable `{{token}}`.

### 1. Health Check
- **`GET /health`** — Mengecek status server & koneksi database.

### 2. Authentication
- **`POST /api/auth/register`** — Registrasi user baru (`201 Created`, atau `409 Conflict` jika email sudah dipakai)
  ```json
  {
    "name": "Budi",
    "email": "budi@mail.com",
    "password": "password123"
  }
  ```
- **`POST /api/auth/login`** — Login & mendapatkan token JWT
  ```json
  {
    "email": "budi@mail.com",
    "password": "password123"
  }
  ```
  Response:
  ```json
  {
    "success": true,
    "message": "login berhasil",
    "data": {
      "token": "<jwt_token>",
      "user": {
        "id": 2,
        "name": "Budi",
        "email": "budi@mail.com",
        "role": "user"
      }
    }
  }
  ```
- **`GET /api/auth/me`** *(Header: `Authorization: Bearer <token>`)* — Mengambil data profil user yang sedang login.

### 3. Items CRUD *(Wajib Header `Authorization: Bearer <token>`)*
- **`POST /api/items`** — Membuat item baru
  ```json
  {
    "title": "Belajar Golang",
    "description": "Membuat REST API untuk Oprec OTI",
    "status": "pending"
  }
  ```
- **`GET /api/items`** — Mengambil daftar item milik user (mendukung query `?search=kata` dan `?status=pending|on_progress|done`).
- **`GET /api/items/:id`** — Mengambil detail item berdasarkan ID.
- **`PUT /api/items/:id`** — Mengubah data item
  ```json
  {
    "title": "Belajar Golang (Selesai)",
    "status": "done"
  }
  ```
- **`DELETE /api/items/:id`** — Menghapus item berdasarkan ID.

### 4. Admin *(Khusus Role `admin`)*
- **`GET /api/admin/users`** — Melihat daftar seluruh user terdaftar.
