# PetCare - Manajemen Hewan Peliharaan

Go Fiber v3 + GORM + validator + JWT (golang-jwt v5) + bcrypt. Frontend HTML/CSS/JS dilayani langsung oleh Fiber dari folder `web/` (satu layanan, satu deploy, tanpa masalah CORS).

## Menjalankan lokal

```bash
cp .env.example .env        # isi JWT_SECRET, kredensial DB, ADMIN_*
go mod tidy                 # mengunduh dependensi & membuat go.sum
go test ./...               # tes otomatis (memakai SQLite in-memory)
go run ./cmd/api            # buka http://localhost:3000
```

Tanpa MySQL/PostgreSQL untuk uji cepat: `DB_DRIVER=sqlite` dan `DB_NAME=petcare.db`.
Saat start, aplikasi otomatis membuat tabel, seeder jenis hewan (Kucing, Anjing, Kelinci), dan akun admin dari `ADMIN_EMAIL` / `ADMIN_PASSWORD`.

## Data contoh & akun

Saat start pertama (dan `SEED_DEMO` tidak diisi `false`), database otomatis berisi contoh data:

| Akun | Email | Kata sandi |
|---|---|---|
| Admin | `ADMIN_EMAIL` di `.env` (default `admin@petcare.local`) | `ADMIN_PASSWORD` di `.env` |
| User demo | `diva@gmail.com` | `kucing123` |

Akun demo memiliki 6 hewan (kucing, anjing, kelinci, burung, hamster), jadwal (ada yang hari ini, ≤ 7 hari, selesai, dibatalkan), dan riwayat perawatan. Tanggal dibuat relatif terhadap hari ini. Seeder idempoten dan dilewati jika `demo@petcare.local` sudah ada. Untuk produksi set `SEED_DEMO=false`.

Untuk mengulang dari awal pada SQLite, hapus file `petcare.db` lalu jalankan ulang. Pada MySQL, hapus/ganti database-nya.

## Struktur

```
cmd/api/main.go            titik masuk
internal/config            env, koneksi DB, migrasi + seeder
internal/model             User, JenisHewan, Hewan, Jadwal, Riwayat
internal/handler           auth + 4 CRUD + aturan bisnis
internal/middleware        Auth (JWT) & HanyaPeran (role)
internal/response          format respons + global error handler
internal/validation        go-playground/validator, pesan Bahasa Indonesia
internal/router            routing & middleware global (Recover, Logger, CORS)
web/                       frontend (login, register, 4 halaman CRUD)
```

## Endpoint (semua `/api`, kecuali register/login wajib `Authorization: Bearer <token>`)

| Modul | Endpoint |
|---|---|
| Dashboard | `GET /dashboard` (ringkasan angka, komposisi jenis, jadwal terdekat, riwayat terbaru) |
| Auth | `POST /auth/register`, `POST /auth/login` (rate limit), `GET /auth/profil`, `POST /auth/logout` |
| Jenis Hewan | `GET /jenis-hewan?q=&page=`, `GET /:id`, `POST/PUT/DELETE` (**admin saja**) |
| Hewan | `GET /hewan?q=&id_jenis=&page=`, `GET /:id`, `GET /:id/riwayat`, `POST`, `PUT /:id`, `POST /:id/foto`, `DELETE /:id` |
| Jadwal | `GET /jadwal?id_hewan=&jenis_perawatan=&status=&dari=&sampai=`, `GET /:id`, `POST`, `PUT /:id`, `PATCH /:id/batal`, `DELETE /:id` |
| Riwayat | `GET /riwayat?id_hewan=&jenis_perawatan=&dari=&sampai=` (+ `total_biaya`), `GET /:id`, `POST`, `PUT /:id`, `DELETE /:id` |

Respons: `{ "sukses": bool, "pesan": "...", "data": ..., "meta": ..., "errors": {field: pesan} }`.
Status: 200, 201, 400, 401, 403, 404, 422 (validasi), 429 (rate limit), 500 (pesan generik, detail hanya di log server).

## Pemetaan ke ketentuan praktikum

- 4 resource CRUD (Jenis Hewan, Hewan, Jadwal, Riwayat); relasi dimuat dengan `Preload` (Hewan→Jenis, Jadwal→Hewan, Riwayat→Hewan/Jadwal).
- Pagination + pencarian/filter pada semua daftar.
- Role `admin` dan `user`. Registrasi publik hanya membuat `user`; admin dibuat dari env. `HanyaPeran("admin")` diletakkan **sebelum** handler (lihat `internal/router/router.go`) → non-admin mendapat **403**.
- Hewan/Jadwal/Riwayat dibatasi per pemilik (admin melihat semua); data milik orang lain → 404.
- Aturan bisnis PRD: nama jenis unik (tak peka huruf besar/kecil), jenis terpakai tak bisa dihapus ("Jenis ini masih digunakan oleh N hewan."), jadwal bentrok ditolak, jadwal Selesai/Dibatalkan tak bisa diubah, riwayat dari jadwal otomatis menyelesaikan jadwal, satu jadwal satu riwayat, hapus hewan = cascade (dengan konfirmasi di UI), foto JPG/PNG ≤ 2 MB (tipe dicek dari isi file).
- Nilai tambah: `go test`, rate limiting login.

## Deployment

Satu layanan (backend + frontend). Contoh dengan Docker (Render, Railway, Fly.io, VPS):

1. Buat database MySQL/PostgreSQL terkelola; salin URL koneksinya.
2. Set environment variable: `DB_DRIVER`, `DATABASE_URL` (atau `DB_*`), `JWT_SECRET`, `ADMIN_EMAIL`, `ADMIN_PASSWORD`, `CORS_ORIGINS` (domain aplikasi). Platform yang memberi `PORT` otomatis didukung.
3. Deploy dari repositori memakai `Dockerfile` (atau build command `go build -o petcare ./cmd/api`, start command `./petcare`).
4. Catatan: foto disimpan di `UPLOAD_DIR`. Di hosting dengan disk sementara, pasang volume persisten pada folder tersebut, atau foto akan hilang saat redeploy.

Jika frontend dipisah hosting, set `window.API_BASE = "https://domain-api"` sebelum memuat `app.js` dan isi `CORS_ORIGINS` dengan domain frontend.

## Tampilan & aset

- Frontend: `web/index.html`, `web/style.css`, `web/app.js` (tanpa framework).
- Ikon 3D hewan/dekorasi ada di `web/assets/3d/` (Microsoft Fluent Emoji, lisensi MIT, lihat `LICENSE.txt` di folder itu). Ikon dipilih otomatis dari nama jenis hewan (Kucing, Anjing, Kelinci, Hamster, Burung, Ikan, Kura-kura, dst.) dan nama layanan.
- Foto opsional: letakkan `web/assets/landing-pet.jpg` (beranda) dan/atau `web/assets/login-pet.jpg` (halaman masuk). Jika file ada, otomatis menggantikan ilustrasi 3D.
