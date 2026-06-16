# XYZ Football Backend — Dokumentasi API

Base URL: `http://localhost:8080`
Prefix API: `/api/v1`
Format: JSON.

## Format Respons

Semua respons mengikuti envelope berikut.

Sukses:

```json
{ "success": true, "message": "...", "data": { } }
```

Gagal:

```json
{ "success": false, "message": "...", "errors": { } }
```

## Kode Status

| Status | Makna |
|---|---|
| 200 | OK |
| 201 | Resource dibuat |
| 400 | Permintaan tidak valid |
| 401 | Tidak terautentikasi / kredensial salah |
| 404 | Resource tidak ditemukan |
| 409 | Konflik (duplikasi) |
| 422 | Validasi gagal |
| 429 | Terlalu banyak permintaan |

## Autentikasi

Gunakan header berikut pada seluruh endpoint terproteksi:

```
Authorization: Bearer <token>
```

Token diperoleh dari endpoint login/register.

---

## Auth

### POST /api/v1/auth/register

Body:

```json
{ "username": "admin", "password": "password123" }
```

Respons `201`:

```json
{
  "success": true,
  "message": "registration successful",
  "data": {
    "token": "eyJhbGciOi...",
    "expires_at": "2026-06-16T13:00:00Z",
    "user": { "id": 1, "username": "admin" }
  }
}
```

### POST /api/v1/auth/login

Body:

```json
{ "username": "admin", "password": "password123" }
```

Respons `200`: sama dengan register.

---

## Teams (terproteksi)

Field tim: `name`, `logo_url` (opsional, URL), `founded_year`, `headquarters_address`, `city`.

### POST /api/v1/teams

```json
{
  "name": "Garuda FC",
  "logo_url": "https://example.com/garuda.png",
  "founded_year": 1990,
  "headquarters_address": "Jl. Merdeka No. 1",
  "city": "Jakarta"
}
```

Respons `201` mengembalikan objek tim.

### GET /api/v1/teams

Daftar seluruh tim aktif.

### GET /api/v1/teams/{id}

Detail satu tim.

### PUT /api/v1/teams/{id}

Body sama dengan create. Mengganti seluruh field.

### DELETE /api/v1/teams/{id}

Soft delete. Respons `200`.

### POST /api/v1/teams/{id}/logo

Upload file logo (multipart/form-data). Field file: `logo`. Tipe diizinkan: PNG, JPEG, WEBP. Ukuran maksimum: `MAX_UPLOAD_MB` (default 2 MB). Server menyimpan file, mengisi `logo_url` tim dengan URL publik, dan menyajikannya di `/media/...`.

Contoh (curl):

```bash
curl -X POST http://localhost:8080/api/v1/teams/1/logo \
  -H "Authorization: Bearer <TOKEN>" \
  -F "logo=@/path/ke/logo.png"
```

Respons `200` mengembalikan objek tim dengan `logo_url` baru, mis. `http://localhost:8080/media/ab12...png`. Error: `400` (file tidak ada), `413` (terlalu besar), `415` (tipe tidak didukung).

File logo dapat diakses publik via `GET /media/{filename}` (tanpa autentikasi).

---

## Players (terproteksi)

Aturan: 1 pemain hanya milik 1 tim; nomor punggung unik per tim. Posisi: `penyerang`, `gelandang`, `bertahan`, `penjaga_gawang`.

### POST /api/v1/players

```json
{
  "team_id": 1,
  "name": "Budi Santoso",
  "height_cm": 180,
  "weight_kg": 75,
  "position": "penyerang",
  "jersey_number": 10
}
```

Respons `201` objek pemain. `409` bila nomor punggung sudah dipakai di tim tersebut. `400` bila tim tidak ada.

### GET /api/v1/players

Daftar pemain. Filter opsional: `?team_id=1`.

### GET /api/v1/players/{id}

Detail pemain.

### PUT /api/v1/players/{id}

Body sama dengan create.

### DELETE /api/v1/players/{id}

Soft delete.

---

## Matches (terproteksi)

### POST /api/v1/matches

Menjadwalkan pertandingan. Tim home dan away harus berbeda dan harus ada.

```json
{
  "match_date": "2026-07-01",
  "match_time": "19:30",
  "home_team_id": 1,
  "away_team_id": 2
}
```

Respons `201`:

```json
{
  "success": true,
  "message": "match scheduled",
  "data": {
    "id": 1,
    "match_date": "2026-07-01",
    "match_time": "19:30",
    "home_team_id": 1,
    "away_team_id": 2,
    "home_team_name": "Garuda FC",
    "away_team_name": "Rajawali FC",
    "status": "scheduled",
    "home_score": 0,
    "away_score": 0
  }
}
```

### GET /api/v1/matches

Daftar pertandingan (terbaru lebih dulu).

### GET /api/v1/matches/{id}

Detail pertandingan.

### PUT /api/v1/matches/{id}

Mengubah jadwal (body sama dengan create).

### DELETE /api/v1/matches/{id}

Soft delete.

### POST /api/v1/matches/{id}/result

Melaporkan hasil. Skor akhir dihitung dari daftar gol. Setiap gol: `player_id`, `team_id` (harus salah satu dari home/away dan sesuai tim pemain), `minute`.

```json
{
  "goals": [
    { "player_id": 10, "team_id": 1, "minute": 23 },
    { "player_id": 11, "team_id": 1, "minute": 67 },
    { "player_id": 25, "team_id": 2, "minute": 80 }
  ]
}
```

Untuk hasil imbang 0-0 kirim `{ "goals": [] }`. Mengubah status menjadi `completed`. `409` bila hasil sudah dilaporkan.

### GET /api/v1/matches/{id}/report

Report lengkap pertandingan.

```json
{
  "success": true,
  "message": "match report retrieved",
  "data": {
    "match_id": 1,
    "match_date": "2026-07-01",
    "match_time": "19:30",
    "home_team": { "team_id": 1, "name": "Garuda FC", "score": 2 },
    "away_team": { "team_id": 2, "name": "Rajawali FC", "score": 1 },
    "final_score": "2 - 1",
    "status": "completed",
    "result": "Tim Home Menang",
    "top_scorer": { "player_id": 10, "player_name": "Budi Santoso", "goals": 1 },
    "home_team_total_wins": 5,
    "away_team_total_wins": 2,
    "goals": [
      { "id": 1, "match_id": 1, "player_id": 10, "player_name": "Budi Santoso", "team_id": 1, "minute": 23 }
    ]
  }
}
```

`result` bernilai `Tim Home Menang`, `Tim Away Menang`, atau `Draw`. `home_team_total_wins` / `away_team_total_wins` adalah akumulasi kemenangan masing-masing tim sampai dan termasuk pertandingan ini.

---

## Health

### GET /health

```json
{ "status": "ok" }
```
