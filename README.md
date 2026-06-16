
# XYZ Football Backend API

Backend REST API untuk pengelolaan tim sepak bola amatir perusahaan XYZ. Dibangun dengan **Go + Gin**, **PostgreSQL** (sqlx + golang-migrate), autentikasi **JWT**, dan dikemas dengan **Docker**.
Public Website Test: https://football-api-g7dp.onrender.com/


## Fitur

- Manajemen tim (CRUD) — nama, logo (URL atau upload file), tahun berdiri, alamat & kota markas.
- Upload file logo tim (multipart) dengan validasi tipe (PNG/JPEG/WEBP) & ukuran, disajikan via `/media/...`.
- Manajemen pemain (CRUD) — 1 pemain milik 1 tim, nomor punggung unik per tim, posisi terbatas (penyerang/gelandang/bertahan/penjaga_gawang).
- Penjadwalan pertandingan antar tim.
- Pelaporan hasil pertandingan (skor akhir + daftar gol: pencetak gol & menit).
- Report pertandingan: skor akhir, status (Home/Away menang/draw), top scorer, akumulasi kemenangan tim home & away sampai pertandingan tersebut.
- Soft delete di seluruh entitas.
- Keamanan: JWT, bcrypt, validasi input, secure headers, CORS, rate limiting.

## Dokumentasi & cara uji coba API

Tersedia tiga cara — pilih yang paling nyaman:

1. **Swagger UI (interaktif)** — buka `http://localhost:8080/` setelah server berjalan. Bisa langsung uji coba: klik **Authorize**, tempel token JWT dari `/auth/login`, lalu **Try it out** di tiap endpoint. Cocok untuk eksplorasi cepat.
2. **Postman** — import file [`postman_collection.json`](postman_collection.json) ke Postman. Jalankan request **Register/Login** lebih dulu (token otomatis tersimpan ke variable koleksi), lalu request lain tinggal klik. Cocok untuk pengujian berulang & sharing tim.
3. **Markdown** — referensi lengkap semua endpoint di [`API_DOCUMENTATION.md`](API_DOCUMENTATION.md). Cocok untuk dibaca cepat tanpa menjalankan apa pun.

## Menjalankan dengan Docker (disarankan)

```bash
docker compose up --build
```

API tersedia di `http://localhost:8080`. Migrasi database dijalankan otomatis saat startup. Health check: `GET http://localhost:8080/health`.

Dokumentasi interaktif (Swagger UI) terbuka di `http://localhost:8080/` — bisa dipakai untuk uji coba cepat: klik **Authorize**, tempel token dari `/auth/login`, lalu **Try it out** di tiap endpoint.

Matikan & bersihkan volume:

```bash
docker compose down -v
```

## Menjalankan secara lokal (tanpa Docker)

Prasyarat: Go 1.22+, PostgreSQL berjalan.

```bash
cp .env.example .env        # sesuaikan kredensial DB & JWT_SECRET
go mod tidy
make run                    # atau: go run ./cmd/api
```

## Testing

```bash
export GOTOOLCHAIN=auto      # Windows PowerShell: $env:GOTOOLCHAIN="auto"
go mod tidy
make test                    # go test ./...
```

Test mencakup unit test service (mock), repository (sqlmock), dan JWT — tidak memerlukan koneksi database nyata.

Catatan: `GOTOOLCHAIN=auto` diperlukan jika Go lokal kamu < 1.25, karena sebagian dependency test (transitif) meminta toolchain lebih baru. Docker image tidak terpengaruh (hanya meng-compile binary, tanpa dependency test).

## Konfigurasi (environment variables)

| Variable | Default | Keterangan |
|---|---|---|
| `APP_ENV` | `development` | `production` mengaktifkan gin release mode |
| `HTTP_PORT` | `8080` | Port HTTP |
| `DATABASE_URL` | - | DSN penuh; jika kosong dibangun dari `DB_*` |
| `DB_HOST`/`DB_PORT`/`DB_USER`/`DB_PASSWORD`/`DB_NAME`/`DB_SSLMODE` | lihat `.env.example` | Komponen koneksi DB |
| `JWT_SECRET` | - | **Wajib**, minimal 16 karakter |
| `JWT_TTL_MINUTES` | `60` | Masa berlaku token |
| `BCRYPT_COST` | `12` | Cost bcrypt (10-15) |
| `RATE_LIMIT_RPS` / `RATE_LIMIT_BURST` | `10` / `20` | Rate limit per IP |
| `CORS_ALLOWED_ORIGINS` | `*` | Daftar origin dipisah koma |
| `UPLOAD_DIR` | `uploads` | Folder penyimpanan file logo |
| `MAX_UPLOAD_MB` | `2` | Ukuran maksimum upload (MB) |
| `PUBLIC_BASE_URL` | - | Base URL untuk `logo_url`; jika kosong diturunkan dari request |

## Dokumentasi API

Lihat [`API_DOCUMENTATION.md`](API_DOCUMENTATION.md) untuk seluruh endpoint, atau import [`postman_collection.json`](postman_collection.json) ke Postman.

## Struktur Proyek

```
cmd/api            entry point
internal/config    pemuatan konfigurasi
internal/database  koneksi & migrasi
internal/apperr    error domain -> HTTP status
internal/httpx     helper response & validasi JSON
internal/middleware auth JWT, secure headers, CORS, rate limit
internal/auth      registrasi & login admin (JWT)
internal/team      modul tim
internal/player    modul pemain
internal/match     modul pertandingan, hasil & report
migrations         migrasi SQL (embedded)
```

## Asumsi

- Admin perusahaan adalah pengguna terautentikasi. Endpoint write/read data domain memerlukan JWT; registrasi & login bersifat publik.
- Skor akhir dihitung dari daftar gol yang dilaporkan (konsistensi terjaga). Pertandingan tanpa gol = 0-0 (Draw).
- "Akumulasi kemenangan tim home/away" dihitung sebagai total kemenangan tim tersebut (sebagai tuan rumah maupun tamu) pada seluruh pertandingan berstatus `completed` sampai dan termasuk pertandingan yang di-report, diurutkan berdasarkan tanggal, waktu, lalu id.
- Hasil hanya dapat dilaporkan satu kali per pertandingan (status berubah menjadi `completed`).
- Nomor punggung unik per tim hanya divalidasi terhadap pemain yang belum dihapus (soft delete).
