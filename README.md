# WMS Laravel Go

**Warehouse Management System (Inventory Gudang → Inbound → Outbound → Shipping)** full-stack dengan arsitektur **Modular Monolith**, dibangun menggunakan **Laravel for Go (`go.laravel.com`)**, **Inertia v3 + Svelte 5 (Pure JS)**, **Bootstrap 5.3**, dan **MariaDB**.

[![Go Version](./docs/badges/go.svg)](https://go.dev/)
[![Laravel for Go](./docs/badges/laravel-go.svg)](https://go.laravel.com)
[![Svelte](./docs/badges/svelte.svg)](https://svelte.dev/)
[![MariaDB](./docs/badges/mariadb.svg)](https://mariadb.org/)
[![License: MIT](./docs/badges/license-mit.svg)](./LICENSE.md)

Dikembangkan & dikelola oleh **Igoy Creative Lab.** · Repositori: [`ogibinedi/wms-laravel-go`](https://github.com/ogibinedi/wms-laravel-go) · Versi Aplikasi: **`v0.0.4`**

---

## Mengapa Proyek Ini Dibuat?

Repo ini dirancang bukan hanya sebagai aplikasi WMS yang langsung jalan, tetapi juga sebagai **referensi belajar end-to-end** bagi developer yang ingin memahami bagaimana membangun sistem inventori nyata di Go tanpa mengorbankan produktivitas UI modern.

### Apa yang Bisa Dipelajari dari Repo Ini?

| Topik Belajar | Implementasi Nyata di Kodebase | Panduan Mendalam |
| :--- | :--- | :--- |
| **Modular Monolith & Port/Adapter** | Setiap domain berdiri di `modules/*` tanpa circular import, disambungkan lewat adapter di [`services/services.go`](./services/services.go) | [docs/ARCHITECTURE.md](./docs/ARCHITECTURE.md) |
| **Anti-Deadlock & Concurrency MariaDB** | Row locking (`FOR UPDATE`), lock ordering deterministik, retry transaksi terluar, dan optimistic locking (`version`) | [docs/CONCURRENCY.md](./docs/CONCURRENCY.md) |
| **Rapid Barcode Scan & Idempotency** | Multi-barcode (`PCS`, `BOX`, `CARTON` + `pack_qty`), cetak barcode `JsBarcode`, serta proteksi double-scan berbasis `scan_id` | [docs/API_AND_ROUTES.md](./docs/API_AND_ROUTES.md) |
| **Full-Stack SPA Tanpa REST/GraphQL Terpisah** | Server Go merender halaman Svelte 5 melalui Inertia v3 (`inertia.Render`), murni JavaScript tanpa TypeScript | [docs/ARCHITECTURE.md](./docs/ARCHITECTURE.md) |
| **RBAC 5 Peran & Audit Trail** | Pembagian tugas gudang (`admin`, `inbound`, `picker`, `packer`, `shipping`) dan kolom `performed_by` pada setiap mutasi | [docs/SECURITY.md](./docs/SECURITY.md) |
| **Defense-in-Depth Security Hardening** | WAF (SQLi/XSS/Traversal/Probe), IP Block & Auto-Ban, Rate Limiting bertingkat, `BodyLimit`, strict CSP, CSRF, & nol `{@html}` | [docs/SECURITY.md](./docs/SECURITY.md) |

---

## Peta Belajar (Urutan Membaca Kode)

Jika baru pertama kali membuka repo ini, ikuti urutan pembacaan berikut agar alur kodenya cepat dipahami:

1. **Titik Masuk & Pipeline Middleware:** [`bootstrap/app.go`](./bootstrap/app.go) — lihat bagaimana database, migrasi, seeder, middleware keamanan, session, dan Inertia dirangkai.
2. **Daftar Rute Aplikasi:** [`routes/web.go`](./routes/web.go) & [`routes/api.go`](./routes/api.go) — pahami pemisahan rute tamu (`/login`), rute terautentikasi + RBAC, dan internal scanner `/api/*`.
3. **Composition Root (Penyambung Modul):** [`services/services.go`](./services/services.go) — lihat bagaimana modul terpisah berkomunikasi melalui interface/adapter.
4. **Fondasi Bersama (DRY & Transaksi):** [`modules/shared/`](./modules/shared/) — pelajari `Base[T]`, `SoftDeleteBase[T]`, dan `DBTransactor`.
5. **Modul Inti Stok & Dokumen Gudang:**
   - [`modules/catalog/`](./modules/catalog/) → Produk, multi-barcode, dan soft delete.
   - [`modules/inventory/`](./modules/inventory/) → Saldo O(1), mutasi ledger, opname, dan transfer anti-deadlock.
   - [`modules/inbound/`](./modules/inbound/) → Supplier, GRN, dan rapid barcode scan penerimaan.
   - [`modules/outbound/`](./modules/outbound/) → Order keluar, reservasi anti-deadlock, scan picking & packing.
   - [`modules/shipping/`](./modules/shipping/) → Kurir, pengiriman/resi, potong stok final `FulfillReserved`, serta cetak Label & Surat Jalan.
6. **Keamanan & RBAC:** [`models/user.go`](./models/user.go), [`policies/rbac.go`](./policies/rbac.go), [`modules/auth/`](./modules/auth/), dan [`modules/security/`](./modules/security/).
7. **Frontend Svelte 5 & Inertia:** [`resources/js/app.js`](./resources/js/app.js), [`resources/js/components/Layout.svelte`](./resources/js/components/Layout.svelte), dan [`resources/js/pages/`](./resources/js/pages/).

---

## Fitur Lengkap Aplikasi

| Modul | Ringkasan Fitur |
| :--- | :--- |
| **Ventorie Dashboard** (`/dashboard`) | KPI real-time, grafik Donut distribusi stok per zona, grafik Area Spline aktivitas 7 hari, segmentasi level stok, status GRN terbaru, kepadatan rak, & timeline mutasi dengan nama pelaku (`performed_by`). |
| **Katalog Produk & Barcode** (`/products`) | CRUD produk, filter kategori/status stok, multi-barcode per SKU (`pack_qty`, barcode utama), pencarian cepat `/api/barcodes/lookup`, modal preview & print label `JsBarcode`, serta Soft Delete + Sampah + Restore. |
| **Inventori & Lokasi Rak** (`/inventory`, `/locations`) | Saldo stok per `(product_id, location_id)` dengan pemisahan `on_hand`, `reserved`, & `available`; Stock Opname (`Adjust`); Transfer antar rak anti-deadlock; serta buku besar mutasi (`stock_movements`) append-only. |
| **Inbound & Supplier (GRN)** (`/inbound`, `/suppliers`) | CRUD Supplier + Soft Delete, dokumen penerimaan `DRAFT -> COMPLETED / CANCELLED` dengan optimistic lock `version`, dan Rapid Barcode Scan (`pack_qty × multiplier`) idempoten berbasis `scan_id`. |
| **Outbound (Picking & Packing)** (`/outbound`) | Siklus penuh `DRAFT -> RESERVED -> PICKING -> PACKING -> READY_TO_SHIP -> SHIPPED` (+ `CANCELLED`), reservasi & pembatalan stok anti-deadlock, rapid scan pick & pack dengan validasi anti over-pick/over-pack (`422`). |
| **Shipping, Kurir & Cetak Dokumen** (`/shipping`, `/couriers`) | CRUD Kurir Ekspedisi, pembuatan resi dari order `READY_TO_SHIP`, serah-terima kurir atomik (`FulfillReserved` + `MarkShipped`), konfirmasi terkirim (`DELIVERED`), serta cetak **Label Paket** & **Surat Jalan**. |
| **Autentikasi & Manajemen Staf** (`/login`, `/users`) | Login session berbasis database + bcrypt, proteksi akun nonaktif, pembatasan login 5 kali/menit, CRUD staf oleh Admin dengan guard anti hapus/nonaktifkan diri sendiri & admin terakhir. |
| **Security Center** (`/security`) | Inspeksi WAF (SQLi, XSS, Traversal, Probe), Auto-Ban otomatis, daftar IP terblokir (`blocked_ips`) dengan fitur blokir/buka blokir manual, serta log insiden keamanan (`security_events`). |
| **Monitoring, Backup, Cache & Storage** (`/monitoring/errors`) | Error tracking & log harian, backup/restore MariaDB (`db:backup`/`db:restore`), caching app/Redis (`RememberJSON` + flush admin), upload foto produk & bukti kirim POD (`go.laravel.com/storage`), serta config VPS Docker/Caddy/systemd. |

---

## Alur Bisnis & Arsitektur

### Alur Pergerakan Stok (End-to-End)

```mermaid
flowchart LR
    S["Supplier"] -->|"Inbound GRN (+on_hand)"| INV["Inventory Balances & Rak"]
    INV -->|"Transfer Antar Rak (Anti-Deadlock)"| INV
    INV -->|"Outbound Reserve (+reserved)"| PICK["Picking & Packing Scan"]
    PICK -->|"READY_TO_SHIP"| SHP["Shipping Dispatch (-on_hand, -reserved)"]
    SHP -->|"DELIVERED"| CUST["Customer & Surat Jalan"]
```

### Arsitektur Modular Monolith

```mermaid
flowchart TD
    UI["Browser (Svelte 5 + Inertia v3 + Bootstrap 5.3)"] --> MW["Middleware Pipeline (Headers, BodyLimit, WAF/IPBlock, Session, CSRF, Throttle, RBAC)"]
    MW --> RT["routes/web.go & routes/api.go"]
    RT --> SVC["services/services.go (Composition Root + Port/Adapter)"]
    SVC --> MOD["Domain Modules (catalog, inventory, inbound, outbound, shipping, auth, security, monitoring, dashboard)"]
    MOD --> SH["modules/shared (Base Repository, SoftDeleteBase, DBTransactor, Cache)"]
    SH --> DB["MariaDB (InnoDB FOR UPDATE & Ledger)"]
```

---

## Tech Stack & Struktur Direktori

| Lapisan | Teknologi |
| :--- | :--- |
| **Backend & Framework** | Go `1.27`, Laravel for Go (`go.laravel.com v0.3.0`) |
| **Database** | MariaDB (`mariadb://` via `go.laravel.com/db/mysql`), InnoDB row locking |
| **Frontend** | Svelte `^5.60.2` (Pure JS), Inertia.js `^3.11.0` (`@inertiajs/svelte`), Vite `^8.4.1` |
| **UI & Barcode** | Bootstrap `^5.3.9`, Font Awesome `^7.3.1`, JsBarcode `^3.12.3`, Plus Jakarta Sans |
| **Testing** | `go test` (unit test dengan in-memory fake repo + HTTP/Inertia feature test & MariaDB concurrency stress test) |

```text
.
├── bootstrap/          # Konfigurasi app, middleware stack, registrasi migrasi & seeder
├── buildinfo/          # Metadata build (Version, Commit, BuildTime) untuk /api/version
├── commands/           # Console command (db:backup, db:restore) & scheduler
├── database/
│   ├── factories/      # Data factory untuk pengujian
│   ├── migrations/     # 24 file migrasi skema forward-only
│   ├── schema/         # Schema dump
│   └── seeders/        # Seeder idempoten (akun 5 role, produk, rak, GRN, outbound, kurir)
├── deploy/             # Konfigurasi deployment VPS (Caddyfile, wms.service)
├── docs/               # Dokumentasi teknis mendalam (Arsitektur, Concurrency, Security, API, PRD)
├── models/             # Model auth bersama (User, Role, Users provider)
├── modules/            # Vertical slices domain bisnis + unit test *_test.go
│   ├── auth/
│   ├── catalog/
│   ├── dashboard/
│   ├── inbound/
│   ├── inventory/
│   ├── monitoring/
│   ├── outbound/
│   ├── security/
│   ├── shared/         # Base[T], SoftDeleteBase[T], DBTransactor, Cache
│   └── shipping/
├── policies/           # Kebijakan otorisasi & middleware RBAC (policies.RequireRoles)
├── resources/js/       # Entry Inertia app.js, komponen Svelte 5, lib/http.js, & halaman pages/
├── routes/             # Registrasi route Web (termasuk internal /api/*) & API publik
├── scripts/            # Local CI (ci.sh), install-hooks.sh, & SemVer release (release.sh)
├── services/           # Composition root & adapter antar-modul
├── tests/feature/      # Feature test HTTP/Inertia & MariaDB concurrency stress test
├── start.sh            # Skrip startup satu perintah (khusus lingkungan Termux/Android)
├── CHANGELOG.md        # Riwayat rilis per fase pengembangan
└── CONTRIBUTING.md     # Panduan kontribusi & standar kode
```

---

## Panduan Instalasi & Menjalankan (Quick Start)

### Prasyarat

- **Go** `1.27+`
- **Node.js** `^22.18.0 || ^24.11.0 || >=26.0.0` dan **npm**
- **MariaDB Server** `10.6+` / `11+`

### 1. Clone Repositori & Siapkan Environment

```bash
# Via SSH
git clone git@github.com:ogibinedi/wms-laravel-go.git
cd wms-laravel-go

# Atau via HTTPS
git clone https://github.com/ogibinedi/wms-laravel-go.git
cd wms-laravel-go

# Salin konfigurasi environment
cp .env.example .env
```

Pastikan MariaDB berjalan dan buat database sesuai `DATABASE_URL` di `.env` (default `.env.example`: `mariadb://laravel_go:secret@127.0.0.1:3306/laravel_go?parseTime=true`):

```sql
CREATE DATABASE IF NOT EXISTS laravel_go CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER IF NOT EXISTS 'laravel_go'@'127.0.0.1' IDENTIFIED BY 'secret';
GRANT ALL PRIVILEGES ON laravel_go.* TO 'laravel_go'@'127.0.0.1';
FLUSH PRIVILEGES;
```

### 2. Menjalankan Aplikasi

#### Opsi A — Mode Satu Perintah di Termux (Android)

Repo ini menyediakan [`start.sh`](./start.sh) yang otomatis menyalakan `mariadbd`, menginstal/membuild aset bila belum ada, menjalankan migrasi, lalu menyalakan server:

```bash
chmod +x start.sh
./start.sh        # default port 8000
# atau custom port:
./start.sh 8080
```

> Untuk mengisi data demo pertama kali setelah database dibuat, jalankan `./app db:seed` (atau `go run . db:seed`).

#### Opsi B — Langkah Manual (Linux / macOS / Termux)

```bash
# 1. Unduh dependensi Go & buat APP_KEY jika belum terisi
go mod tidy
go run . key:generate

# 2. Jalankan seluruh migrasi database & isi data demo (idempoten)
go run . migrate
go run . db:seed

# 3. Instal dependensi frontend & build aset production
npm install
npm run build

# 4. Jalankan server web
go run . serve --port 8000
```

Untuk pengembangan UI dengan hot-reload Vite + watcher Go secara bersamaan:

```bash
npm run dev
```

Buka browser di `http://127.0.0.1:8000`.

---

## Akun Demo & Matriks Hak Akses (RBAC)

Seeder [`database/seeders/seeders.go`](./database/seeders/seeders.go) menyiapkan 6 akun siap pakai. Semua akun demo menggunakan password **`password`**:

| Email | Peran (`role`) | Cakupan Hak Akses |
| :--- | :--- | :--- |
| `admin@wms.test` | `admin` | Akses penuh seluruh modul + Manajemen Staf (`/users`) + Security Center (`/security`) |
| `inbound@wms.test` | `inbound` | Katalog Produk & Barcode, Lokasi Rak & Inventori (`Adjust`/`Transfer`), Supplier, & Inbound GRN |
| `picker@wms.test` | `picker` | Inventori (`Adjust`/`Transfer`), Buat/Reserve/Cancel Outbound Order, & **Scan Picking** |
| `packer@wms.test` | `packer` | Inventori (`Adjust`/`Transfer`), Lihat/Reserve/Cancel Outbound Order, & **Scan Packing** |
| `shipping@wms.test` | `shipping` | Manajemen Kurir (`/couriers`), Buat Resi, Dispatch (`FulfillReserved`), Deliver, & Cetak Label/Surat Jalan |
| `test@example.com` | `admin` | Akun admin tambahan bawaan template |

> **Catatan RBAC:** Seluruh pengguna login tetap dapat melihat halaman baca Dashboard (`/dashboard`), daftar Produk (`/products`), dan daftar/riwayat Inventori (`/inventory`, `/inventory/movements`, `/locations`), sementara aksi tulis & modul operasional dibatasi ketat oleh [`policies/rbac.go`](./policies/rbac.go).

---

## Pengujian & Stress Test Concurrency

Seluruh test suite mencakup unit test modul (memakai in-memory fake repository & `shared.NoopTransactor`), HTTP/Inertia feature test, keamanan WAF/RBAC, serta **3 uji stres concurrency goroutine nyata di MariaDB**.

```bash
# Jalankan seluruh test suite (unit test + feature test + concurrency test)
go test -v ./modules/... ./tests/...

# Hanya unit test logika domain (cepat, tanpa database)
go test ./modules/...

# Hanya 3 stress test concurrency MariaDB (20 goroutine & race dispatch)
go test -v ./tests/feature -run 'Concurrency|Concurrent'

# Hanya test RBAC & Security Hardening (WAF, CSP, Auto-Ban, BodyLimit)
go test -v ./tests/feature -run 'Auth|RBAC|Security|WAF|BodyLimit|Guests'

# Cek static analysis Go & build aset frontend
go vet ./...
npm run build
```

---

## Dokumentasi Lanjutan

- [Arsitektur & Pola Modular Monolith](./docs/ARCHITECTURE.md) — cara kerja vertical slice, adapter di `services/services.go`, repository generik, dan Inertia + Svelte 5.
- [Concurrency, Anti-Deadlock & Ledger Stok](./docs/CONCURRENCY.md) — penjelasan teknis `FOR UPDATE`, lock ordering, retry Error `1213`/`1205`/`1020`, dan `idempotency_key`.
- [Security Hardening & Checklist Production](./docs/SECURITY.md) — arsitektur WAF, Auto-Ban, CSP, Rate Limit, CSRF, dan panduan hardening sebelum deploy ke internet publik.
- [Referensi Route, Scanner API & State Machine](./docs/API_AND_ROUTES.md) — daftar lengkap seluruh endpoint, payload JSON scanner, dan diagram siklus status dokumen.
- [Product Requirements Document (PRD)](./docs/PRD.md) & [Milestones Fase 0–6](./docs/MILESTONES.md) — spesifikasi awal & capaian tiap fase.
- [Changelog](./CHANGELOG.md) — catatan lengkap setiap rilis.
- [Panduan Kontribusi](./CONTRIBUTING.md) — aturan kode & cara ikut berkontribusi.

---

## Lisensi & Kredit

Proyek ini dirilis di bawah **MIT License** — silakan digunakan, dipelajari, dimodifikasi, maupun dijadikan bahan portofolio dengan tetap menyertakan pemberitahuan hak cipta di [`LICENSE.md`](./LICENSE.md).

**Copyright © 2026 Igoy Creative Lab.**
