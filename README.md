# Penugasan Backend Open Recruitment 2026

RESTful API sederhana menggunakan **Golang (Gin + GORM + PostgreSQL)** untuk memenuhi penugasan Open Recruitment Backend 2026.

- **URL Deployment:** `https://<nama-service>.onrender.com` *(update setelah deploy)*
- **Postman Collection:** [postman_collection.json](./postman_collection.json)

---

## Tech Stack & Fitur

- **Bahasa & Framework:** Golang + Gin
- **DBMS Relational:** PostgreSQL via GORM (`users` berelasi *One-to-Many* dengan `items` melalui `user_id`), mendukung SQLite untuk pengetesan lokal
- **Authentication:** Register & Login menggunakan **JWT (HS256)** dan hashing password **bcrypt**
- **Authorization:**
  - *Ownership check*: User hanya bisa melihat, mengedit, dan menghapus `item` miliknya sendiri
  - *Role-Based Access Control (RBAC)*: Endpoint `/api/admin/users` khusus role `admin`
- **Security:**
  - **Anti SQL Injection:** Seluruh query database memakai *parameterized query* (`?`) dari GORM
  - **Validasi Input:** Menggunakan binding validator bawaan Gin (`required`, `email`, `min`, `oneof`)
  - **Proteksi Data Sensitif:** Password di-hash dengan bcrypt dan disembunyikan dari JSON (`json:"-"`)
  - **CORS & Security Headers dasar**
- **Fitur Tambahan:** Pencarian (`?search=`), filter status (`?status=`), automated testing (`go test`), dan Docker deployment

---

## Struktur Folder (3-Layered Architecture)

Project dibagi menjadi 3 layer utama (**Handler → Service → Repository**) agar kode rapi dan mudah dibaca:

```text
├── main.go                        # Entry point server & daftar route API
├── main_test.go                   # Automated testing (Auth, CRUD, Security)
├── config/
│   └── database.go                # Koneksi DBMS, AutoMigrate, dan seeder admin
├── models/
│   └── models.go                  # Struct tabel User & Item serta struct validasi input
├── middleware/
│   └── auth_middleware.go         # Verifikasi token JWT, cek role admin, & CORS
├── repositories/                  # Layer akses database (query GORM)
│   ├── user_repository.go
│   └── item_repository.go
├── services/                      # Layer logika bisnis (bcrypt, JWT, cek hak akses)
│   ├── auth_service.go
│   └── item_service.go
├── handlers/                      # Layer HTTP (terima request & kirim JSON response)
│   ├── auth_handler.go
│   └── item_handler.go
├── postman_collection.json        # File import untuk Postman
├── Dockerfile                     # Konfigurasi container untuk deployment
└── render.yaml                    # Konfigurasi deploy ke Render + PostgreSQL
```

---

## Cara Menjalankan di Lokal

1. Copy `.env.example` menjadi `.env`:
   ```bash
   cp .env.example .env
   ```
   *(Untuk jalan cepat di lokal tanpa setup PostgreSQL, ubah `DB_DRIVER=sqlite` dan `DATABASE_URL=app.db` di `.env`).*

2. Jalankan server:
   ```bash
   go run .
   ```
   Server akan berjalan di `http://localhost:8080`.

3. Menjalankan automated test:
   ```bash
   go test -v ./...
   ```

---

## Dokumentasi API & Postman

Untuk mencoba lewat **Postman**, import file [`postman_collection.json`](./postman_collection.json) ke aplikasi Postman. Saat menjalankan request **Login**, token JWT akan otomatis tersimpan ke variable `{{token}}`.

### 1. Health Check
- **`GET /health`** — Mengecek apakah server berjalan normal.

### 2. Authentication
- **`POST /api/auth/register`** — Registrasi user baru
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
    "message": "login berhasil",
    "token": "<jwt_token>",
    "data": {
      "id": 2,
      "name": "Budi",
      "email": "budi@mail.com",
      "role": "user"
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
- **`GET /api/items`** — Mengambil daftar item milik user (bisa ditambah query `?search=kata` dan `?status=pending|on_progress|done`).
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
- **`GET /api/admin/users`** — Melihat daftar seluruh user terdaftar (akun admin default dari `.env`: `admin@mail.com` / `admin12345`).
