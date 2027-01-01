# Customer Service

Aplikasi aduan (tiket) untuk pengguna produk.

- **Halaman Bantuan:** klien membuat dan memantau aduan, tanpa login.
- **Panel CS:** menangani aduan, mengelola produk dan pengumuman, wajib login.
- **Halaman status:** status layanan per produk, terbuka untuk umum.

Teknologi: Go, PostgreSQL 18, Vue 3 + TypeScript.

## Yang perlu dipasang

- Go (versi sesuai `backend/go.mod`)
- Node.js 22.18 ke atas (22.x) atau 24.12 ke atas
- pnpm
- PostgreSQL 18

Semua perintah di bawah memakai cmd Windows.

## 1. Siapkan database

Buat database kosong:

```
psql -U postgres -c "CREATE DATABASE customer_service;"
```

Kalau memakai Docker, jalankan `docker compose up -d`. Portnya 5433.

## 2. Isi .env

Salin contohnya, lalu isi:

```
copy .env.example .env
```

| Variabel | Keterangan |
|---|---|
| `DATABASE_URL` | Contoh: `postgres://postgres:SANDI@localhost:5432/customer_service?sslmode=disable` |
| `APP_ADDR` | Alamat server, contoh `:8080` |
| `CLIENT_SECRET_KEY` | 32 byte acak dalam base64 (wajib untuk halaman Bantuan) |
| `COOKIE_SECURE` | `false` untuk uji lokal tanpa HTTPS. Kosong berarti `true` |
| `VAPID_PUBLIC_KEY`, `VAPID_PRIVATE_KEY`, `VAPID_SUBJECT` | Untuk notifikasi popup. Kedua kunci diisi semua atau dikosongkan semua |
| `TRUSTED_PROXIES` | IP atau CIDR proxy tepercaya. Kosongkan bila tanpa proxy |
| `API_DOCS` | `true` untuk membuka `/docs` saat pengembangan |
| `UPLOAD_DIR` | Folder foto. Bawaan: `uploads` |
| `SESSION_IDLE_MINUTES` | Batas diam sebelum keluar otomatis. Bawaan: 30 |
| `SESSION_MAX_HOURS` | Batas umur sesi. Bawaan: 12 |
| `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB` | Hanya untuk Docker |

Membuat `CLIENT_SECRET_KEY`:

```
node -e "console.log(require('crypto').randomBytes(32).toString('base64'))"
```

Membuat kunci VAPID:

```
pnpm dlx web-push generate-vapid-keys
```

Jangan commit file `.env`.

## 3. Muat .env

Jalankan ini di setiap terminal backend:

```
cd backend
for /f "usebackq eol=# tokens=1,* delims==" %a in ("..\.env") do @set "%a=%b"
```

## 4. Migrasi database

```
go run github.com/pressly/goose/v3/cmd/goose@v3.24.3 -dir migrations postgres "%DATABASE_URL%" up
```

## 5. Buat akun CS

Kata sandi 8 sampai 128 karakter. Sistem hanya memakai satu akun.

```
set SET_USER_PASSWORD=GANTI_SANDI_INI
go run ./cmd/set-user -username admin
set SET_USER_PASSWORD=
```

Menjalankannya lagi dengan username yang sama akan mengganti kata sandi.

## 6. Jalankan

Terminal 1 (server), setelah langkah 3:

```
go run ./cmd/api
```

Terminal 2 (web):

```
cd web
pnpm install
pnpm dev
```

Buka http://localhost:5180 lalu masuk dengan akun CS.

## 7. Membuka halaman Bantuan (uji lokal)

Di terminal baru, setelah langkah 3:

```
go run ./cmd/client-token -product KODE_PRODUK -user tes1 -name "Tes Satu"
```

`KODE_PRODUK` dilihat di halaman Produk. Buka tautan yang muncul. Token hanya berlaku sekitar 5 menit.

Pelapor mengakhiri sesinya lewat `DELETE /v1/help/{kode}/session`. Kiriman (POST) halaman Bantuan wajib menyertakan header `X-Bantuan-Reporter` berisi ID pelapor yang untuknya halaman dibuka (`GET /v1/help/{kode}/session`); bila sesi di browser sudah milik orang lain, server menjawab 412.

## 8. Deploy

Dua image: `backend/Dockerfile` (api) dan `web/Dockerfile` (Caddy: berkas web dan penerus `/v1`, satu alamat). Database PostgreSQL 18. Hanya web yang diberi domain publik.

| Layanan | Variabel |
|---|---|
| backend | `DATABASE_URL`, `APP_ADDR`, `PORT`, `CLIENT_SECRET_KEY`, `COOKIE_SECURE`, `TRUSTED_PROXIES` (jaringan web), `UPLOAD_DIR`, `VAPID_*` |
| web | `BACKEND_URL` (alamat privat backend), `PORT`, `EDGE_PROXIES` (proxy di depan web yang boleh mengisi `X-Real-IP`) |

- Foto disimpan di `UPLOAD_DIR` (`/data/uploads`); pasang volume di `/data`. Di Railway tambahkan `RAILWAY_RUN_UID=0` supaya volume bisa ditulis.
- Migrasi: perintah `migrate` di image backend (pre-deploy di `backend/railway.toml`).
- Akun CS pertama, di dalam kontainer backend:

```
read -s SET_USER_PASSWORD; export SET_USER_PASSWORD
set-user -username admin
unset SET_USER_PASSWORD
```