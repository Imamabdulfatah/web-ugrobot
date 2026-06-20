# UG Robot Purbaya Web System

Sistem web terpadu untuk Laboratorium UG Robot Purbaya. Platform ini terdiri dari sistem Frontend (Next.js) dan sistem Backend berskala Microservices (Golang).

## 🚀 Fitur Utama
- **Dashboard Admin:** Pengelolaan Data (User, Informasi, Penelitian, Modul) secara real-time.
- **Sistem Blog Informasi:** Tampilan modern bergaya *blog* untuk membaca informasi publik.
- **Showcase Proyek:** Katalog interaktif proyek-proyek Robotika, AI, dan IoT.
- **Autentikasi Aman:** Menggunakan JWT Token dan Oauth2 (Google Login).
- **Arsitektur Microservices:** Memisahkan *load* pada sistem menjadi komponen-komponen mandiri.

---

## 📂 Struktur Proyek

```text
ugrobot_ai/
├── backend/          # Microservices Backend (Golang & GORM)
│   ├── cmd/          # Entrypoints untuk masing-masing service
│   ├── internal/     # Core logic (Model, Service, Repository, Handler)
│   └── run_microservices.ps1 # Skrip runner otomatis untuk Windows
└── frontend/         # Frontend Web App (Next.js & Tailwind CSS)
    └── myapp/        # Root Next.js project
```

---

## ⚙️ Backend (Golang Microservices)

Backend telah dirombak menggunakan pola arsitektur **Microservices**. Terdapat 5 layanan mandiri yang dirutekan melalui sebuah **API Gateway**:

1. **API Gateway (Port 8080):** Reverse proxy yang meneruskan traffic frontend ke layanan yang sesuai.
2. **Auth Service (Port 8081):** Registrasi, Login, Google Auth, Manajemen User & Dashboard Stats.
3. **Information Service (Port 8082):** Operasi CRUD Sistem Informasi (Berita/Artikel).
4. **Penelitian Service (Port 8083):** Operasi CRUD Sistem Penelitian.
5. **Modul Service (Port 8084):** Operasi CRUD Sistem Modul Pembelajaran.

### Cara Menjalankan Backend
Karena ini berbasis microservices, cara termudah untuk menjalankan semuanya secara bersamaan di OS Windows adalah menggunakan script PowerShell:

1. Buka Terminal / PowerShell.
2. Pindah ke direktori backend:
   ```bash
   cd backend
   ```
3. Jalankan script:
   ```powershell
   .\run_microservices.ps1
   ```
*(Catatan: Pastikan Anda telah mengatur file `.env` dan Database PostgreSQL sudah berjalan).*

---

## 🎨 Frontend (Next.js)

Frontend dikembangkan menggunakan **Next.js 14+** (App Router) dan **Tailwind CSS**. Tampilan antarmuka ini dirancang dengan gaya futuristik, efek glassmorphism, animasi interaktif, dan fully responsive.

### Cara Menjalankan Frontend

1. Buka Terminal baru.
2. Pindah ke direktori myapp:
   ```bash
   cd frontend/myapp
   ```
3. Instal dependensi (jika belum):
   ```bash
   npm install
   ```
4. Mulai development server:
   ```bash
   npm run dev
   ```
5. Akses website melalui browser di: `http://localhost:3000`

---

## 🗄️ Database (PostgreSQL)
Aplikasi ini secara default dikonfigurasi untuk terhubung ke database PostgreSQL lokal (`ugrobot_db`). Pastikan server PostgreSQL Anda berjalan. Saat layanan pertama kali dijalankan, `GORM` akan secara otomatis melakukan migrasi skema tabel (*Auto Migrate*).

### Akun Default
- **Admin**: `admin@ugrobot.com` / `adminpassword`
- **Superadmin**: `superadmin@ugrobot.com` / `superadmin`
