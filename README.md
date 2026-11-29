# PetCare – Manajemen Hewan Peliharaan

> Aplikasi web untuk membantu pengelolaan data hewan peliharaan, pelanggan, layanan, booking, dan riwayat perawatan secara terintegrasi.

---

## Informasi Kelompok

- **Nomor Kelompok:** Kelompok 2
- **Shift Praktikum:** Shift A

---

## Anggota Kelompok

| No | Nama Lengkap | NIM | Shift Awal | Shift Akhir | Jobdesk / Kontribusi | Link Video Penjelasan |
|---|---|---|---|---|---|---|
| 1 | Lulu Waskito Adi | H1H024001 | A | A | CRUD Jenis Hewan  | [YouTube](https://youtu.be/lC37YuAqml4?si=xTJn-YMoOlNRirJI) |
| 2 | Ghozi Itmam Aldani | H1H024004 | C | A | Konfigurasi Dasar Aplikasi, Autentikasi & Otorisasi, CRUD Data Hewan | [YouTube/Drive](https://...) |
| 3 | Diva Syahita Mawarni | H1H024015 | B | A | Konfigurasi Dasar Aplikasi, Autentikasi & Otorisasi, CRUD Data Hewan| | [YouTube/Drive](https://youtu.be/GNktmqpAlgA?si=ffLLufm4nO8jJdin)) |
| 4 | Nesa Dwi Cahyani | H1H024024 |A | A | xxxxxxxxxxxxxxxxxxxxxx | [YouTube/Drive](https://...) |

**Kontribusi bersama:** Integrasi frontend dan backend, dashboard, pengujian aplikasi, serta deployment.

---

## Deskripsi Aplikasi

PetCare merupakan aplikasi web manajemen hewan peliharaan yang dirancang untuk membantu pengelolaan data hewan, pelanggan, jenis hewan, layanan, booking, serta riwayat perawatan dalam satu sistem.

Aplikasi ini ditujukan untuk admin klinik atau petshop dan pemilik hewan peliharaan. Admin dapat mengelola data pelanggan, hewan, jenis hewan, layanan, booking, serta riwayat perawatan. Sementara itu, pelanggan dapat mengelola profil dan data hewan peliharaan miliknya, melihat layanan yang tersedia, membuat booking perawatan, serta memantau status booking dan riwayat perawatan.

Dengan adanya PetCare, proses pencatatan dan pengelolaan informasi perawatan hewan menjadi lebih terstruktur, mudah diakses, dan efisien.

---

## Penjelasan Teknis

### 1. Teknologi (Tech Stack)

- **Bahasa Pemrograman:** Go 1.26
- **Backend Framework:** Fiber v3.7.0
- **ORM:** GORM
- **Frontend:** HTML, CSS, dan JavaScript
- **Database:** MySQL / MariaDB, PostgreSQL, atau SQLite
- **Autentikasi:** JWT menggunakan `golang-jwt/jwt v5`
- **Password Hashing:** bcrypt
- **Validasi:** `go-playground/validator`
- **Environment Configuration:** `godotenv`
- **Testing:** Go Testing dengan SQLite in-memory
- **Deployment:** Docker

### 2. Fitur Utama & Modul

- **Autentikasi dan Otorisasi:** Registrasi, login, logout, autentikasi JWT, serta pembagian hak akses berdasarkan role admin dan pelanggan.
- **Manajemen Profil:** Melihat dan memperbarui profil pengguna serta mengunggah foto profil.
- **Dashboard:** Menampilkan ringkasan aktivitas, data hewan, booking terbaru, dan informasi perawatan.
- **Manajemen Pelanggan:** Admin dapat melihat, menambahkan, dan menghapus data pelanggan.
- **Manajemen Jenis Hewan:** Admin dapat menambahkan, melihat, mengubah, dan menghapus jenis hewan.
- **Manajemen Hewan:** Pengelolaan data hewan peliharaan, termasuk nama, ras, jenis kelamin, tanggal lahir, berat badan, warna, catatan, dan foto hewan.
- **Manajemen Layanan:** Admin dapat menambahkan, melihat, mengubah, dan menghapus layanan beserta harga, durasi, dan status aktif.
- **Manajemen Booking:** Pelanggan dapat mengajukan booking perawatan, sedangkan admin dapat mengonfirmasi atau menolak booking. Admin juga dapat mencatat layanan secara langsung melalui fitur walk-in.
- **Manajemen Riwayat Perawatan:** Admin dapat menambahkan, melihat, dan menghapus riwayat perawatan hewan, termasuk petugas, hasil pemeriksaan, biaya, dan catatan.
- **Pembatasan Hak Akses:** Pelanggan hanya dapat mengakses data miliknya sendiri, sedangkan admin dapat mengelola data seluruh pelanggan.
- **Validasi dan Keamanan:** Validasi input, hashing password, pemeriksaan kepemilikan data, pembatasan percobaan login, dan penanganan error.

### 3. Skema Data Singkat

| Tabel | Relasi | Keterangan |
|---|---|---|
| `users` | 1 : N `hewan` | Satu pengguna dapat memiliki beberapa hewan |
| `jenis_hewan` | 1 : N `hewan` | Satu jenis hewan dapat dimiliki banyak hewan |
| `users` | 1 : N `booking` | Satu pelanggan dapat membuat beberapa booking |
| `hewan` | 1 : N `booking` | Satu hewan dapat memiliki beberapa booking |
| `layanan` | 1 : N `booking` | Satu layanan dapat digunakan dalam beberapa booking |
| `hewan` | 1 : N `riwayat_perawatan` | Satu hewan dapat memiliki beberapa riwayat perawatan |
| `booking` | 1 : 0..1 `riwayat_perawatan` | Booking dapat memiliki satu riwayat perawatan |

---

## Dokumentasi API

Seluruh endpoint API menggunakan prefix `/api`. Endpoint yang membutuhkan autentikasi harus menyertakan header:

```http
Authorization: Bearer <token>
```

Keterangan:
- **Publik:** Tidak membutuhkan token.
- **Admin:** Hanya dapat diakses oleh pengguna dengan role `admin`.
- **Admin/Pelanggan:** Dapat diakses oleh kedua role yang sudah login, dengan pembatasan kepemilikan data untuk pelanggan.

### 1. Health Check

| Method | Endpoint | Keterangan | Auth | Role |
|---|---|---|---|---|
| GET | `/api/health` | Memeriksa status aplikasi | Tidak | Publik |

### 2. Autentikasi dan Profil

| Method | Endpoint | Keterangan | Auth | Role |
|---|---|---|---|---|
| POST | `/api/auth/register` | Registrasi pelanggan baru | Tidak | Publik |
| POST | `/api/auth/login` | Login dan mendapatkan token JWT | Tidak | Publik |
| GET | `/api/auth/profil` | Melihat profil pengguna | Ya | Admin/Pelanggan |
| PUT | `/api/auth/profil` | Memperbarui profil pengguna | Ya | Admin/Pelanggan |
| POST | `/api/auth/profil/foto` | Mengunggah foto profil | Ya | Admin/Pelanggan |
| POST | `/api/auth/logout` | Logout pengguna | Ya | Admin/Pelanggan |

### 3. Dashboard

| Method | Endpoint | Keterangan | Auth | Role |
|---|---|---|---|---|
| GET | `/api/dashboard` | Menampilkan ringkasan dashboard | Ya | Admin/Pelanggan |

### 4. Jenis Hewan

| Method | Endpoint | Keterangan | Auth | Role |
|---|---|---|---|---|
| GET | `/api/jenis-hewan/` | Menampilkan daftar jenis hewan | Ya | Admin/Pelanggan |
| GET | `/api/jenis-hewan/:id` | Melihat detail jenis hewan | Ya | Admin/Pelanggan |
| POST | `/api/jenis-hewan/` | Menambahkan jenis hewan | Ya | Admin |
| PUT | `/api/jenis-hewan/:id` | Mengubah jenis hewan | Ya | Admin |
| DELETE | `/api/jenis-hewan/:id` | Menghapus jenis hewan | Ya | Admin |

### 5. Hewan

| Method | Endpoint | Keterangan | Auth | Role |
|---|---|---|---|---|
| GET | `/api/hewan/` | Menampilkan daftar hewan | Ya | Admin/Pelanggan |
| GET | `/api/hewan/:id` | Melihat detail hewan | Ya | Admin/Pelanggan |
| POST | `/api/hewan/` | Menambahkan data hewan milik pengguna | Ya | Admin/Pelanggan |
| POST | `/api/hewan/pelanggan` | Menambahkan hewan untuk pelanggan tertentu | Ya | Admin |
| POST | `/api/hewan/:id/foto` | Mengunggah foto hewan | Ya | Admin/Pelanggan |
| PUT | `/api/hewan/:id` | Mengubah data hewan | Ya | Admin/Pelanggan |
| DELETE | `/api/hewan/:id` | Menghapus data hewan | Ya | Admin/Pelanggan |

### 6. Pelanggan

| Method | Endpoint | Keterangan | Auth | Role |
|---|---|---|---|---|
| GET | `/api/pelanggan/` | Menampilkan daftar pelanggan | Ya | Admin |
| POST | `/api/pelanggan/` | Menambahkan pelanggan | Ya | Admin |
| DELETE | `/api/pelanggan/:id` | Menghapus pelanggan | Ya | Admin |

### 7. Layanan

| Method | Endpoint | Keterangan | Auth | Role |
|---|---|---|---|---|
| GET | `/api/layanan/` | Menampilkan daftar layanan | Ya | Admin/Pelanggan |
| POST | `/api/layanan/` | Menambahkan layanan | Ya | Admin |
| PUT | `/api/layanan/:id` | Mengubah layanan | Ya | Admin |
| DELETE | `/api/layanan/:id` | Menghapus layanan | Ya | Admin |

### 8. Booking

| Method | Endpoint | Keterangan | Auth | Role |
|---|---|---|---|---|
| GET | `/api/booking/` | Menampilkan daftar booking | Ya | Admin/Pelanggan |
| POST | `/api/booking/` | Mengajukan booking perawatan | Ya | Admin/Pelanggan |
| PATCH | `/api/booking/:id/status` | Mengubah status booking sesuai hak akses | Ya | Admin/Pelanggan |
| POST | `/api/booking/walk-in` | Membuat booking secara langsung tanpa pengajuan online | Ya | Admin |

Status booking yang digunakan:
- Menunggu Konfirmasi
- Dikonfirmasi
- Ditolak
- Selesai
- Dibatalkan

Admin dapat mengonfirmasi atau menolak booking. Penolakan wajib disertai catatan. Pelanggan dapat membatalkan booking yang masih aktif.

### 9. Riwayat Perawatan

| Method | Endpoint | Keterangan | Auth | Role |
|---|---|---|---|---|
| GET | `/api/riwayat/` | Menampilkan daftar riwayat perawatan | Ya | Admin/Pelanggan |
| POST | `/api/riwayat/` | Menambahkan riwayat perawatan | Ya | Admin |
| DELETE | `/api/riwayat/:id` | Menghapus riwayat perawatan | Ya | Admin |

---

## Akun Uji

Aplikasi menyediakan akun demo melalui seeder apabila `SEED_DEMO=true`.

| Role | Email | Password |
|---|---|---|
| Admin Demo | `admin-demo@petcare.local` | `DemoAdmin123` |
| Pelanggan | Registrasi melalui halaman aplikasi | Password sesuai saat registrasi |
| Pelanggan Demo | diva@gmail.com | kucing123 |


**Catatan:**
- Akun admin demo dibuat oleh seeder di `internal/config/seed.go`.
- Akun pelanggan demo tetap perlu dibuat melalui fitur registrasi karena proyek tidak menyediakan akun pelanggan demo dengan kredensial tetap.
- Akun admin utama juga dapat dibuat melalui konfigurasi `ADMIN_EMAIL` dan `ADMIN_PASSWORD` pada file `.env`.
- Untuk deployment publik, gunakan password dan secret yang berbeda serta jangan menggunakan kredensial demo.

---

## Panduan Instalasi Lokal

### 1. Persiapan

Pastikan perangkat sudah memiliki:
- Go 1.26 atau versi yang kompatibel.
- Git.
- MySQL/MariaDB atau SQLite.
- Laragon (opsional, untuk menjalankan MySQL/MariaDB).

### 2. Clone Repository

```bash
git clone <URL_REPOSITORY>
cd petcare
```

### 3. Konfigurasi Environment

Salin file `.env.example` menjadi `.env`.

Windows PowerShell:

```powershell
Copy-Item .env.example .env
```

Linux/macOS:

```bash
cp .env.example .env
```

Sesuaikan konfigurasi database dan akun admin pada file `.env`.

Contoh konfigurasi MySQL:

```env
APP_PORT=3000
APP_TZ=Asia/Jakarta

CORS_ORIGINS=*
UPLOAD_DIR=./uploads

DB_DRIVER=mysql
DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASSWORD=
DB_NAME=petcare

JWT_SECRET=ganti-dengan-secret-acak-minimal-16-karakter
JWT_EXPIRE_HOURS=24

ADMIN_NAMA=Administrator
ADMIN_EMAIL=admin@petcare.local
ADMIN_PASSWORD=GantiPasswordIni123

SEED_DEMO=true
```

Pastikan database `petcare` sudah dibuat pada MySQL/MariaDB.

### 4. Install Dependensi

```bash
go mod tidy
```

### 5. Jalankan Pengujian

```bash
go test ./...
```

### 6. Jalankan Aplikasi

```bash
go run ./cmd/api
```

Buka aplikasi melalui browser:

```text
http://localhost:3000
```

### 7. Alternatif Menggunakan SQLite

Untuk menjalankan aplikasi tanpa MySQL, ubah konfigurasi database menjadi:

```env
DB_DRIVER=sqlite
DB_NAME=petcare.db
```

Aplikasi akan membuat tabel secara otomatis menggunakan GORM saat pertama kali dijalankan.

---

## Deployment

PetCare menggunakan satu layanan yang menggabungkan backend Go Fiber dan frontend HTML, CSS, serta JavaScript. Dengan demikian, frontend dan backend dapat dijalankan dalam satu deployment.

**URL Deployment:** [Isi URL aplikasi setelah berhasil di-deploy]

Langkah deployment:

1. Siapkan hosting yang mendukung aplikasi Go atau Docker.
2. Siapkan database MySQL atau PostgreSQL yang dapat diakses aplikasi.
3. Atur environment variable seperti `DB_DRIVER`, `DATABASE_URL` atau konfigurasi `DB_*`, `JWT_SECRET`, `ADMIN_EMAIL`, `ADMIN_PASSWORD`, dan `UPLOAD_DIR`.
4. Deploy aplikasi menggunakan `Dockerfile` yang tersedia di root proyek.
5. Pastikan folder upload menggunakan penyimpanan persisten.

Alternatif build tanpa Docker:

```bash
go build -o petcare ./cmd/api
```

Jalankan aplikasi:

```bash
./petcare
```

Aplikasi juga mendukung environment variable `PORT` dari platform hosting apabila `APP_PORT` tidak ditentukan.

---

## Struktur Proyek

```text
petcare/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── config/
│   │   ├── config.go
│   │   ├── seed.go
│   │   └── seed_demo.go
│   ├── handler/
│   │   ├── auth.go
│   │   ├── dashboard.go
│   │   ├── handler.go
│   │   ├── hewan.go
│   │   ├── jadwal.go
│   │   ├── jenis.go
│   │   ├── petshop.go
│   │   └── riwayat.go
│   ├── middleware/
│   │   └── auth.go
│   ├── model/
│   │   └── model.go
│   ├── response/
│   │   └── response.go
│   ├── router/
│   │   ├── router.go
│   │   └── router_test.go
│   └── validation/
│       └── validation.go
├── uploads/
├── web/
│   ├── assets/
│   │   └── 3d/
│   ├── app.js
│   ├── index.html
│   └── style.css
├── .env.example
├── .gitignore
├── Dockerfile
├── go.mod
└── go.sum
```

---

## Tampilan & Aset

- **Frontend:** `web/index.html`, `web/style.css`, dan `web/app.js`.
- **Ikon Hewan 3D:** Tersimpan di `web/assets/3d/`.
- **Lisensi Aset:** Microsoft Fluent Emoji dengan lisensi MIT, informasi lisensi tersedia di `web/assets/3d/LICENSE.txt`.
- **Foto Landing Page:** `web/assets/landing-pet.jpg` (opsional).
- **Foto Login:** `web/assets/login-pet.jpg` (opsional).

Aplikasi menggunakan ilustrasi 3D yang disesuaikan dengan jenis hewan dan layanan. Foto landing page dan halaman login dapat ditambahkan untuk menggantikan ilustrasi bawaan.

---

## Video Penjelasan

| No | Nama Anggota | Link Video |
|---|---|---|
| 1 | Lulu Waskito Adi | [YouTube](https://youtu.be/lC37YuAqml4?si=xTJn-YMoOlNRirJI) |
| 2 | Ghozi Itmam Aldani | [Link Video](https://...) |
| 3 | Diva Syahita Mawarni | [Link Video](https://youtu.be/GNktmqpAlgA?si=ffLLufm4nO8jJdin) |
| 4 | Nesa Dwi Cahyani | [Link Video](https://...) |
