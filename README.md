# Backend LinguaLoop

---

## Installation

Clone repository

```bash
git clone https://github.com/hadinuryani/backend-lingualoop.git
cd backend-lingualoop
```

Install dependency

```bash
go mod tidy
```

Copy environment

```bash
cp .env.example .env
```

setup  `.env`.

---

## Database Setup

### 1. Jalankan Migration (`cmd/migration`)

Default (menjalankan semua migrasi yang masih pending):

```bash
go run ./cmd/migration
```

Atau menggunakan flag eksplisit (`--up`, `--down`, `--status`):

```bash
# Cek status setiap versi migrasi (APPLIED / PENDING & ketersediaan file .down.sql)
go run ./cmd/migration --status

# Jalankan semua migrasi pending (UP)
go run ./cmd/migration --up

# Jalankan maksimal 1 migrasi pending berikutnya
go run ./cmd/migration --up --steps=1

# Rollback 1 migrasi terakhir (DOWN, default --steps=1)
go run ./cmd/migration --down

# Rollback sejumlah langkah tertentu
go run ./cmd/migration --down --steps=2
```

**Opsi Flag Migration:**

| Flag | Default | Keterangan |
|---|---|---|
| `--up` | `true` (default) | Menjalankan migrasi yang belum diterapkan |
| `--down` | `false` | Melakukan rollback migrasi menggunakan file `.down.sql` |
| `--status` | `false` | Menampilkan status migrasi tanpa mengubah database |
| `--steps` | `0` (`1` saat `--down`) | Jumlah langkah migrasi (`0` pada `--up` = semua pending) |
| `--all` | `false` | Dengan `--down`, rollback seluruh migrasi secara berurutan |
| `--dir` | `database/migrations` | Lokasi folder file migrasi SQL |

> **Konvensi file migrasi baru:** gunakan format `NNN_nama_migrasi.up.sql` dan `NNN_nama_migrasi.down.sql` (file lama `NNN_nama_migrasi.sql` tetap terbaca sebagai `UP`).

---

### 2. Jalankan Seeder (`cmd/seed`)

Secara default (`go run ./cmd/seed` tanpa flag), seeder hanya menyiapkan **akun admin bawaan** agar aman dijalankan di production tanpa menyuntikkan data dummy testing atau ribuan data CSV wilayah.

```bash
# 1. Seed akun admin bawaan saja (username: admin / password: admin123)
go run ./cmd/seed --admin

# 2. Seed akun admin dengan username / email / password custom saja
go run ./cmd/seed --admin --admin-username=superadmin --admin-email=superadmin@sekolah.sch.id --admin-password=rahasia --admin-name="Super Admin"

# 3. Seed admin + data lokasi Indonesia (provinsi, kota/kabupaten, kecamatan, kelurahan, kode pos)
go run ./cmd/seed --admin --wilayah

# 4. Seed data lokasi Indonesia saja (bisa juga pakai --lokasi)
go run ./cmd/seed --wilayah

# 5. Injek akun & data lengkap untuk kebutuhan testing (admin + @teacher + @student + kelas/jadwal/tugas/nilai)
go run ./cmd/seed --test

# 6. Jalankan seluruh seeder sekaligus (admin + lokasi Indonesia + data testing)
go run ./cmd/seed --all
```

**Opsi Flag Seeder:**

| Flag | Default | Keterangan |
|---|---|---|
| `--admin` | `false` (aktif otomatis jika tanpa flag lain) | Membuat akun admin saja |
| `--admin-username` | `admin` | Username akun admin |
| `--admin-email` | `admin@lingualoop.com` / `<username>@lingualoop.com` | Email akun admin |
| `--admin-password` | `admin123` | Kata sandi akun admin |
| `--admin-name` | `Administrator LinguaLoop` | Nama lengkap akun admin |
| `--wilayah` / `--lokasi` | `false` | Mengimpor CSV wilayah Indonesia |
| `--wilayah-dir` | `Wilayah-Indonesia-Beserta-Kode-Pos/CSV` | Path folder CSV wilayah Indonesia |
| `--test` (alias `--demo`) | `false` | Menyuntikkan akun & data simulasi lengkap untuk testing |
| `--all` | `false` | Menjalankan `--admin` + `--wilayah` + `--test` sekaligus |

---

##  Run Application

```bash
go run cmd/api/main.go
```

---

## API Documentation

iki nk kene:

```
http://localhost:8080/swagger/index.html
```

---

```text
                                 ____             _                  _
                                | __ )  __ _  ___| | _____ _ __   __| |
                                |  _ \ / _` |/ __| |/ / _ \ '_ \ / _` |
                                | |_) | (_| | (__|   <  __/ | | | (_| |
                                |____/ \__,_|\___|_|\_\___|_| |_|\__,_|

                         _     _                         _
                        | |   (_)_ __   __ _ _   _  __ _| |    ___   ___  _ __
                        | |   | | '_ \ / _` | | | |/ _` | |   / _ \ / _ \| '_ \
                        | |___| | | | | (_| | |_| | (_| | |__| (_) | (_) | |_) |
                        |_____|_|_| |_|\__, |\__,_|\__,_|_____\___/ \___/| .__/
                                        |___/                            |_|
```


go run github.com/swaggo/swag/cmd/swag@latest init -g cmd/api/main.go