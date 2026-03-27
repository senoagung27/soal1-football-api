# Football Management API (XYZ)

Backend REST JSON untuk aplikasi Android pengelola tim amatir. Stack: **Go**, **Gin**, **GORM**, **SQLite** (file database).

## Asumsi

- **Logo tim** disimpan sebagai URL string (`logo_url`); unggah file dilakukan di layanan lain / CDN; API hanya menyimpan tautan.
- **Admin** satu akun awal dibuat otomatis dari environment (bisa ditambah manual ke DB nanti).
- **Autentikasi** JWT HS256; operasi tulis hanya untuk admin.
- **Baca** daftar tim/pemain/pertandingan bersifat publik agar aplikasi mobile dapat menampilkan data tanpa login (dapat diubah menjadi JWT-only jika diperlukan).
- **Soft delete**: semua penghapusan memakai kolom `deleted_at` (GORM); data tidak hilang permanen.
- **Urutan pertandingan** untuk akumulasi kemenangan: `match_date`, lalu `match_time` (format `HH:MM`), lalu `id` pertandingan.
- **Posisi pemain** (JSON): `penyerang`, `gelandang`, `bertahan`, `penjaga_gawang` (disimpan sebagai `penjaga_gawang` dengan underscore).

## Keamanan

- Set **`JWT_SECRET`** minimal 32 karakter di production.
- Ubah **`ADMIN_EMAIL`** dan **`ADMIN_PASSWORD`** saat deploy.
- Header respons keamanan: `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`.
- Password admin di-hash **bcrypt**; tidak pernah dikembalikan di JSON.
- Validasi input (binding Gin) untuk mencegah data tidak konsisten.

## Menjalankan server

```bash
cd soal1-football-api
export JWT_SECRET="ganti-dengan-string-panjang-minimal-32-karakter"
export ADMIN_EMAIL="admin@xyz.id"
export ADMIN_PASSWORD="GantiPasswordKuat"
export DATABASE_PATH="./data/football.db"
export PORT=8080
go run .
```

Health check: `GET http://localhost:8080/health`

## Autentikasi

### `POST /api/v1/auth/login`

**Body JSON:**

```json
{
  "email": "admin@xyz.id",
  "password": "GantiPasswordKuat"
}
```

**Respon 200:**

```json
{
  "access_token": "<jwt>",
  "token_type": "Bearer",
  "expires_in": 259200
}
```

Header untuk endpoint admin:

```http
Authorization: Bearer <jwt>
```

---

## Tim

### `GET /api/v1/teams`

Daftar tim (tanpa auth).

### `GET /api/v1/teams/:id`

Detail tim.

### `POST /api/v1/teams` (admin)

```json
{
  "name": "PS XYZ Jakarta",
  "logo_url": "https://cdn.example.com/logo.png",
  "founded_year": 2010,
  "address": "Jl. Sport No. 1",
  "city": "Jakarta"
}
```

### `PUT /api/v1/teams/:id` (admin)

Body sama seperti POST.

### `DELETE /api/v1/teams/:id` (admin)

Soft delete.

---

## Pemain

Satu pemain hanya pada satu tim. **Nomor punggung unik per tim** untuk pemain yang belum di-soft-delete.

### `GET /api/v1/teams/:teamId/players`

Daftar pemain suatu tim.

### `GET /api/v1/players/:id`

Detail pemain (+ preload tim).

### `POST /api/v1/teams/:teamId/players` (admin)

```json
{
  "name": "Budi Strikter",
  "height_cm": 175,
  "weight_kg": 70,
  "position": "penyerang",
  "jersey_number": 10
}
```

### `PUT /api/v1/players/:id` (admin)

Body sama; `team_id` tidak berubah lewat endpoint ini (harus hapus/buat baru jika pindah tim).

### `DELETE /api/v1/players/:id` (admin)

Soft delete.

---

## Jadwal pertandingan

### `GET /api/v1/matches`

Semua jadwal + preload tim home/away dan `result` jika ada.

### `GET /api/v1/matches/:id`

Detail satu pertandingan.

### `POST /api/v1/matches` (admin)

```json
{
  "home_team_id": "<uuid>",
  "away_team_id": "<uuid>",
  "match_date": "2025-04-01",
  "match_time": "15:30"
}
```

`match_time` format **24 jam** `HH:MM`. Home dan away harus berbeda.

### `PUT /api/v1/matches/:id` (admin)

Body sama seperti POST.

### `DELETE /api/v1/matches/:id` (admin)

Soft delete.

---

## Hasil pertandingan & gol

Satu pertandingan maksimal satu baris hasil. **`home_score` / `away_score` harus sama dengan jumlah kejadian gol** yang diatribusikan ke pemain tim home/away.

### `POST /api/v1/matches/:id/result` (admin)

Buat hasil baru. Jika sudah ada → **409 Conflict**.

```json
{
  "home_score": 2,
  "away_score": 1,
  "goals": [
    { "player_id": "<uuid>", "occurred_minute": 12 },
    { "player_id": "<uuid>", "occurred_minute": 56 },
    { "player_id": "<uuid>", "occurred_minute": 78 }
  ]
}
```

Untuk skor **0–0**, `goals` boleh array kosong.

### `PUT /api/v1/matches/:id/result` (admin)

Buat atau ganti hasil (menghapus gol lama secara soft delete, lalu menulis ulang).

### `DELETE /api/v1/matches/:id/result` (admin)

Soft delete hasil dan gol terkait.

---

## Laporan pertandingan

### `GET /api/v1/matches/:id/report` (publik)

Hanya jika pertandingan sudah punya hasil. Contoh respon:

```json
{
  "data": {
    "match": {
      "id": "...",
      "match_date": "2025-04-01",
      "match_time": "15:30",
      "home_team": { "...": "..." },
      "away_team": { "...": "..." },
      "final_score": { "home": 2, "away": 1 },
      "final_status": "Tim Home Menang"
    },
    "top_scorers": [
      {
        "player_id": "...",
        "player_name": "Budi Strikter",
        "goals": 2
      }
    ],
    "cumulative_wins_until_match": {
      "home_team_id": "...",
      "home_team_name": "PS XYZ Jakarta",
      "home_wins": 3,
      "away_team_id": "...",
      "away_team_name": "PS lawan",
      "away_wins": 1
    }
  }
}
```

- **`final_status`**: `Tim Home Menang` | `Tim Away Menang` | `Draw`
- **`top_scorers`**: pemain dengan gol terbanyak di pertandingan ini (bisa lebih dari satu jika seri)
- **Akumulasi kemenangan**: jumlah kemenangan tim home dan tim away **pada pertandingan selesai** (yang sudah punya hasil) dari awal urutan jadwal hingga pertandingan ini **inklusif**.

---

## Kode status HTTP umum

| Kode | Arti |
|------|------|
| 200 | Sukses |
| 201 | Dibuat |
| 400 | Validasi / input salah |
| 401 | Token tidak valid / tidak ada |
| 404 | Tidak ditemukan |
| 409 | Konflik (mis. hasil sudah ada) |
| 500 | Kesalahan server |

## Model data (ringkas)

| Entitas | Field penting |
|--------|----------------|
| Team | `name`, `logo_url`, `founded_year`, `address`, `city` |
| Player | `team_id`, `name`, `height_cm`, `weight_kg`, `position`, `jersey_number` |
| Match | `home_team_id`, `away_team_id`, `match_date`, `match_time` |
| MatchResult | `match_id`, `home_score`, `away_score` |
| Goal | `match_result_id`, `player_id`, `occurred_minute` |

Semua primary key bertipe UUID string di JSON.

## Postman / klien HTTP

**Koleksi siap impor:** [Football-Management-API.postman_collection.json](./Football-Management-API.postman_collection.json)

1. Postman → **Import** → pilih file JSON tersebut.
2. Di koleksi → tab **Variables**: sesuaikan `base_url`, `admin_email`, `admin_password` dengan environment server.
3. Jalankan **Auth → Login (admin)**; tab **Tests** pada request itu menyimpan `access_token` ke variabel koleksi `token` secara otomatis bila respon 200.
4. Folder **admin** memakai **Bearer Token** `{{token}}`. Untuk uji `GET .../:id`, isi `team_id`, `player_id`, `match_id`, dll. dari hasil list/create.

Tanpa file impor, Anda bisa menyalin contoh request di dokumen ini dan memakai variabel:

- `base_url`: `http://localhost:8080`
- `token`: diisi dari respons login

```js
// Tab Tests pada request Login (contoh):
// pm.collectionVariables.set("token", pm.response.json().access_token);
```
