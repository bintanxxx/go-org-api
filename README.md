# 🚀 Organization Member Registration API

API Backend sederhana namun tangguh untuk mengelola pendaftaran anggota organisasi kampus. Proyek ini dibangun dengan fokus pada performa tinggi, struktur direktori yang modular (pendekatan Clean Architecture/MVC), dan kemudahan _deployment_ menggunakan kontainerisasi Docker.

## 🛠 Tech Stack

[cite_start]Proyek ini menggunakan teknologi berikut[cite: 21]:

- **Language:** Golang (Go)
- **Framework:** Gin HTTP Framework
- **ORM:** GORM
- **Database:** PostgreSQL
- **Containerization:** Docker & Docker Compose
- **Architecture:** Clean Architecture (Controller -> Service -> Repository)

## 📁 Struktur Direktori

[cite_start]Proyek ini memisahkan _logic_ ke dalam struktur direktori yang modular dan rapi untuk memudahkan kolaborasi dan skalabilitas[cite: 18]:

> ```text
> go-org-api/
> ├── docs/              # Dokumentasi (Postman, Swagger, dan Gambar)
> ├── src/
> │   ├── config/        # Setup koneksi database PostgreSQL
> │   ├── controllers/   # Menangani HTTP request & response
> │   ├── models/        # Definisi struktur data (Entity/Struct)
> │   ├── repositories/  # Lapisan interaksi langsung dengan database
> │   ├── routes/        # Definisi endpoint URL API
> │   └── services/      # Logika bisnis (Business Logic)
> ├── .env.example       # Contoh environment variables
> ├── docker-compose.yml # Konfigurasi container database
> └── main.go            # Entry point aplikasi
> ```

## ⚙️ Cara Menjalankan Aplikasi

[cite_start]Aplikasi ini menggunakan Docker untuk menjalankan database secara terisolasi[cite: 13]. Ikuti langkah berikut untuk menjalankan di _local environment_:

**1. Persiapan Environment Variables**
[cite_start]Jangan pernah menaruh kredensial database langsung di dalam kode[cite: 19]. [cite_start]Duplikat file `.env.example` menjadi `.env` dan pastikan konfigurasi sudah sesuai[cite: 20]:

> ```bash
> cp .env.example .env
> ```

**2. Jalankan Database (Docker Compose)**
[cite_start]Jalankan service database PostgreSQL menggunakan satu perintah sakti berikut[cite: 13]:

> ```bash
> docker-compose up -d
> ```

**3. Jalankan Server Aplikasi**
[cite_start]Setelah database berstatus _Up_ dan berjalan di Docker network, jalankan server Golang[cite: 14]. (GORM akan secara otomatis melakukan _auto-migration_ tabel):

> ```bash
> go run main.go
> ```
>
> Server akan berjalan pada `http://localhost:8080`.

## 📡 API Documentation

### Register New Member

[cite_start]Endpoint ini berfungsi untuk memasukkan data pendaftar baru ke tabel `members` di dalam database[cite: 8].

- **URL:** `/api/members`
- [cite_start]**Method:** `POST` [cite: 7]
- **Headers:** `Content-Type: application/json`

[cite_start]**Contoh Payload (Request Body):** [cite: 21]

> ```json
> {
>   "name": "Bintang Adji Pratama",
>   "email": "bintang.adji@example.com",
>   "institution": "Universitas Sriwijaya"
> }
> ```

[cite_start]**Contoh Response (201 Created):** [cite: 15]

> ```json
> {
>   "message": "Pendaftaran berhasil!",
>   "data": {
>     "id": 1,
>     "name": "Bintang Adji Pratama",
>     "email": "bintang.adji@example.com",
>     "institution": "Universitas Sriwijaya",
>     "created_at": "2026-03-29T19:00:00.000Z",
>     "updated_at": "2026-03-29T19:00:00.000Z"
>   }
> }
> ```

## 📸 Bukti Pengujian (Screenshots)

[cite_start]Berikut adalah bukti bahwa koneksi berhasil terjalin via Docker Network dan endpoint POST mengembalikan HTTP Status 201[cite: 30].

### 1. Pengujian via Postman

[cite_start]_Menunjukkan payload sukses dieksekusi dan mengembalikan HTTP Status 201 Created._ [cite: 15, 21]

![Screenshot Postman](docs/images/postman.png)

### 2. Data Mentah (Raw Data) di Database PostgreSQL

[cite_start]_Menunjukkan row data berhasil masuk dan tersimpan ke dalam tabel database di dalam container Docker._ [cite: 21]

![Screenshot Database](docs/images/db.png)
