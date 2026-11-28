# PetCare – Manajemen Hewan Peliharaan

> Aplikasi web untuk membantu pengelolaan data hewan peliharaan, jadwal perawatan, dan riwayat perawatan secara terintegrasi.

---

## 📌 Informasi Kelompok

- **Nomor Kelompok:** Kelompok 2
- **Shift Praktikum:** Shift A

---

## 👥 Anggota Kelompok

| No | Nama Lengkap | NIM | Shift Awal | Shift Akhir | Jobdesk / Kontribusi | Link Video Penjelasan |
|---|---|---|---|---|---|---|
| 1 | Lulu Waskito Adi | [H1H024001] | Shift A | [A] | [Jobdesk / Kontribusi] | [YouTube/Drive](https://...) |
| 2 | [Ghozi itmam aldani] | [H1H024004] | [Shift Awal] | [A] | [Jobdesk / Kontribusi] | [YouTube/Drive](https://...) |
| 3 | [Diva Syahita Mawarni] | [H1H024015] | [B] | [A] | [Jobdesk / Kontribusi] | [YouTube/Drive](https://...) |
| 4 | [Nama Lengkap] | [H1H024024] | [Shift Awal] | [A] | [Jobdesk / Kontribusi] | [YouTube/Drive](https://...) |

---

## 📖 Deskripsi Aplikasi

PetCare merupakan aplikasi web manajemen hewan peliharaan yang dirancang untuk membantu pengelolaan data hewan, jenis hewan, jadwal perawatan, serta riwayat perawatan dalam satu sistem.

Aplikasi ini ditujukan untuk admin klinik atau petshop dan pemilik hewan peliharaan. Admin dapat mengelola data pengguna, jenis hewan, data hewan, jadwal, dan riwayat perawatan. Sementara itu, pelanggan dapat mengelola profil dan data hewan peliharaan miliknya, membuat jadwal perawatan, serta melihat status jadwal dan riwayat perawatan.

Dengan adanya PetCare, proses pencatatan dan pengelolaan informasi perawatan hewan menjadi lebih terstruktur, mudah diakses, dan efisien.

---

## ⚙️ Penjelasan Teknis

### 1. Teknologi (Tech Stack)

- **Backend:** Go dengan Fiber v3
- **ORM:** GORM
- **Frontend:** HTML, CSS, dan JavaScript
- **Database:** MySQL / MariaDB atau SQLite
- **Autentikasi:** JWT menggunakan `golang-jwt v5`
- **Password Hashing:** bcrypt
- **Validasi:** `go-playground/validator`
- **Testing:** Go Testing dengan SQLite in-memory
- **Deployment:** Docker

### 2. Fitur Utama & Modul

- **Autentikasi & Otorisasi:** Registrasi, login, logout, profil pengguna, JWT, serta pembagian hak akses berdasarkan role admin dan user.
- **Dashboard:** Menampilkan ringkasan data, komposisi jenis hewan, jadwal terdekat, dan riwayat perawatan terbaru.
- **Manajemen Jenis Hewan:** Admin dapat menambah, melihat, mengubah, dan menghapus data jenis hewan.
- **Manajemen Hewan:** Pengelolaan data hewan peliharaan, pencarian, filter, detail hewan, serta upload foto.
- **Manajemen Jadwal:** Pembuatan dan pengelolaan jadwal perawatan, pencarian, filter, serta pembatalan jadwal.
- **Manajemen Riwayat Perawatan:** Pencatatan dan pengelolaan riwayat perawatan hewan, termasuk informasi total biaya.
- **Pembatasan Hak Akses:** Pelanggan hanya dapat mengakses data miliknya sendiri, sedangkan admin dapat mengelola seluruh data.
- **Validasi & Keamanan:** Validasi input, pembatasan percobaan login, pemeriksaan kepemilikan data, serta penanganan error.
- **Pengujian Otomatis:** Pengujian aplikasi menggunakan `go test ./...`.

### 3. Skema Data Singkat

- `users` (1 : N) `hewan`
- `jenis_hewan` (1 : N) `hewan`
- `hewan` (1 : N) `jadwal`
- `hewan` (1 : N) `riwayat_perawatan`
- `jadwal` (1 : 0..1) `riwayat_perawatan`

Relasi digunakan untuk menghubungkan pengguna dengan hewan peliharaan, serta menghubungkan hewan dengan jadwal dan riwayat perawatannya.

---

## 🚀 Panduan Instalasi Lokal

### 1. Persiapan

Pastikan perangkat sudah memiliki:
- Go
- Git
- MySQL/MariaDB (jika menggunakan database MySQL)
- Laragon (opsional, untuk menjalankan MySQL/MariaDB)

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

Linux / macOS:

```bash
cp .env.example .env
```

Sesuaikan konfigurasi database, JWT, dan akun admin pada file `.env`, termasuk:

```env
JWT_SECRET=isi_secret_yang_aman
ADMIN_EMAIL=admin@petcare.local
ADMIN_PASSWORD=password_admin
```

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

### 7. Konfigurasi Database Alternatif

Untuk pengujian cepat tanpa MySQL atau PostgreSQL, aplikasi dapat menggunakan SQLite dengan konfigurasi:

```env
DB_DRIVER=sqlite
DB_NAME=petcare.db
```

Saat pertama kali dijalankan, aplikasi akan membuat tabel secara otomatis, melakukan seeding jenis hewan, dan membuat akun admin berdasarkan konfigurasi environment.

---

## 🚀 Deployment

Aplikasi PetCare menggunakan satu layanan yang menggabungkan backend Go Fiber dan frontend sehingga dapat dijalankan dalam satu deployment tanpa perlu memisahkan hosting frontend dan backend.

Langkah deployment:

1. Siapkan layanan hosting yang mendukung aplikasi Go atau Docker.
2. Siapkan database MySQL/PostgreSQL yang dapat diakses oleh aplikasi.
3. Atur environment variable seperti `DB_DRIVER`, `DATABASE_URL` atau konfigurasi `DB_*`, `JWT_SECRET`, `ADMIN_EMAIL`, dan `ADMIN_PASSWORD`.
4. Deploy aplikasi menggunakan `Dockerfile` atau build command berikut:

```bash
go build -o petcare ./cmd/api
```

5. Jalankan aplikasi menggunakan:

```bash
./petcare
```

Pastikan folder penyimpanan foto menggunakan penyimpanan persisten agar file foto tidak hilang ketika aplikasi di-deploy ulang.

---

## 🎨 Tampilan & Aset

- **Frontend:** `web/index.html`, `web/style.css`, dan `web/app.js`.
- **Aset Ikon:** Ikon hewan 3D menggunakan Microsoft Fluent Emoji dengan lisensi MIT.
- **Foto Landing Page:** `web/assets/landing-pet.jpg`.
- **Foto Login:** `web/assets/login-pet.jpg`.

Aplikasi menggunakan ikon hewan yang disesuaikan dengan jenis hewan dan layanan. Foto landing page dan login bersifat opsional dan dapat menggantikan ilustrasi bawaan apabila tersedia.
