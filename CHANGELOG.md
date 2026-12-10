# Changelog

All notable changes to this project are documented here.
Format: [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), versioning: [SemVer](https://semver.org/).

## [Unreleased]

### Changed
- `AGENTS.md`: menambahkan aturan wajib sinkronisasi dokumentasi dan versi pada setiap perubahan.

## [0.0.4] - 2026-12-10

### Changed
- Upgrade framework `go.laravel.com` dari `v0.2.0` ke `v0.3.0`.
- `models.User` mengimplementasikan `auth.Authenticatable` dan `auth.MustVerifyEmail` dengan value receiver (`AuthIdentifier`, `AuthPassword`, `AuthRememberToken`, `HasVerifiedEmail`, `EmailForVerification`).
- Penyesuaian penanganan CSRF mismatch `v0.3.0` (`403 Forbidden` + `middleware.ErrCSRFTokenMismatch` & header `X-CSRF-Error: token-mismatch`): menambahkan `renderError` pada `web.Errors.Render` di `bootstrap/app.go` untuk redirect `303` dengan flash status pada request Inertia, serta menghapus status `419` yang sudah usang di `resources/js/pages/Error.svelte`.
- Pembaruan dokumentasi (`README.md`, `CHANGELOG.md`, `docs/SECURITY.md`, `docs/API_AND_ROUTES.md`, `docs/ARCHITECTURE.md`, `docs/badges/laravel-go.svg`, dan `.agents/skills/auth-and-authorization/SKILL.md`) serta menambahkan `/temuan.txt` ke `.gitignore`.

## [0.0.3] - 2026-12-08

### Added
- `go.laravel.com/storage` (Foto Produk & Bukti Kirim POD): migrasi kolom `products.image_path` & `shipments.pod_image_path`, `security.BodyLimit.UploadMaxBytes` (`5 MB` untuk multipart upload, tetap `1 MB` untuk payload biasa), endpoint upload/preview/hapus foto produk & POD dengan pembersihan file lama otomatis, UI di `Products/Show.svelte` & `Shipping/Show.svelte`, serta feature test di `tests/feature/storage_test.go`.
- Hosting & Deployment VPS: multi-stage `Dockerfile`, `.dockerignore`, `docker-compose.yml` (App + Scheduler + MariaDB 11 + Redis 7 + Caddy 2), `deploy/Caddyfile` (HTTPS/TLS otomatis & cache header `/build/*`), dan `deploy/wms.service` (`systemd`).

## [0.0.2] - 2026-12-08

### Added
- `commands/db_backup.go` & `commands/schedule.go`: perintah konsol `db:backup` (dump MariaDB terkompresi gzip dengan rotasi `--keep`), `db:backups`, dan `db:restore`, plus jadwal harian `02:00` di scheduler.
- `modules/monitoring/` & `Monitoring/Errors.svelte`: pelacakan error server & panic (`error_logs` dengan deduplikasi fingerprint dan stack trace) via `web.Errors.Report`, panel admin `/monitoring/errors`, tail file log harian `storage/logs/laravel-*.log`, serta pengaktifan `LOG_CHANNEL=stderr,daily` (`LOG_DAILY_DAYS=14`).
- `modules/shared/cache.go` & caching domain: integrasi `go.laravel.com/cache` (`RememberJSON`) untuk `dashboard.Service.Overview` (TTL 60 detik) dan `catalog.Service.LookupBarcode` (TTL 5 menit) dengan invalidasi otomatis pasca-mutasi di luar transaksi, tombol flush cache admin, dan auto-start Redis opsional di `start.sh`.

## [0.0.1] - 2026-12-08

### Added
- `buildinfo`: paket metadata build (`Version`, `Commit`, `BuildTime`) yang disuntikkan saat compile via `-ldflags` di `start.sh`, `scripts/ci.sh`, dan `scripts/release.sh`, serta diekspos oleh `GET /api/version`.
- `scripts/ci.sh`: runner Local CI 6 tahap untuk Termux (`gofmt`, `go vet`, unit test, feature test dengan auto-start MariaDB sementara, `npm run build`, dan `go build`), mendukung mode `--fast` dan `--no-build`.
- `scripts/release.sh`: otomasi pembuatan annotated Git tag SemVer (`vX.Y.Z` atau bump `patch`/`minor`/`major`) dengan guardrail working tree bersih, verifikasi CI lokal, ekstraksi catatan rilis dari `CHANGELOG.md`, dan rebuild binary `./app`.
- `.githooks/pre-push` & `scripts/install-hooks.sh`: hook Git terversi yang otomatis menjalankan `./scripts/ci.sh --fast` sebelum push.

## [1.0.0] - 2026-12-08 (Fase 6 Auth, RBAC & Defense-in-Depth Security Hardening)

### Added
- `modules/auth` & `policies/rbac.go`: Session Authentication Laravel for Go, bcrypt password hashing, active-account enforcement (`models.Users`), 5-role RBAC (`admin`, `inbound`, `picker`, `packer`, `shipping`) via `policies.RequireRoles` & `auth.Authorize`, rate limiting login (5 percobaan/menit), dan manajemen staf `/users` (beserta proteksi hapus/nonaktif diri sendiri dan admin terakhir).
- Audit pelaku mutasi (`performed_by`): migrasi & pencatatan otomatis user ID pada `stock_movements`, `inbound_receipts`, `outbound_orders`, dan `shipments`, ditampilkan pada `Inventory/Movements.svelte` dan timeline `Dashboard.svelte`.
- `modules/security`: Defense-in-Depth **Security Hardening**:
  - **WAF (`IPBlockAndWAF`)**: deteksi pola SQL Injection, XSS, Path Traversal, null byte, & scanner probes (`/.env`, `/.git`, `/wp-admin`, `/phpmyadmin`) dengan proteksi **Auto-Ban** otomatis setelah 3 pelanggaran WAF atau 8 login gagal dalam 10 menit.
  - **IP Blocking (`blocked_ips`) & Incident Ledger (`security_events`)**: blokir IP manual (durasi atau permanen) dan otomatis melalui pusat keamanan admin `/security` (`Security/Index.svelte`).
  - **Strict Browser Security Headers (`HardenedHeaders`)**: `X-Frame-Options: DENY`, `X-Content-Type-Options: nosniff`, `Referrer-Policy`, `Permissions-Policy`, `Cross-Origin-Opener-Policy`, `Cross-Origin-Resource-Policy`, `Cache-Control: no-store`, dan `Content-Security-Policy` ketat (`script-src 'self'` tanpa `unsafe-eval`/`unsafe-inline`).
  - **Anti-DDoS & Payload Hardening**: tiered `ThrottlePerMinute` (`guest-auth` 30/mnt, `web-global` 180/mnt, `api-scan` 120/mnt, `api-public` 60/mnt) dan pembatasan ukuran body `BodyLimit` (`1 MB` -> `413`).
- Seeder idempoten 5 akun role (`admin@wms.test`, `inbound@wms.test`, `picker@wms.test`, `packer@wms.test`, `shipping@wms.test` dengan password `"password"`).
- Halaman `Auth/Login.svelte`, `Users/Index.svelte`, `Users/Form.svelte`, dan `Security/Index.svelte`.
- Unit test `modules/auth/service_test.go`, `modules/security/waf_test.go`, feature test RBAC & audit `tests/feature/auth_rbac_test.go`, serta feature test WAF/CSP/IP-block/auto-ban/body-limit `tests/feature/security_hardening_test.go`.

### Changed
- Endpoint internal scanner `/api/*` dipindahkan ke dalam grup session & CSRF web terautentikasi, dilengkapi meta tag `csrf-token` dan header `X-CSRF-TOKEN` (`resources/js/lib/http.js`).
- `Pagination.svelte`: menghapus seluruh penggunaan `{@html}` (0 risiko template HTML injection).
- `Layout.svelte`: menampilkan menu navigasi sesuai hak akses role (`auth.can`), profil user aktif, dan tombol `Keluar`.

## [0.6.0] - 2026-12-08 (Fase 5 WMS)

### Added
- `modules/shipping`: vertical slice lengkap untuk Kurir Ekspedisi (`couriers`) dengan soft delete & proteksi hapus, serta Pengiriman / Resi (`shipments`), terhubung ke `outbound` dan `inventory` lewat port interface `OrderPort` dan `StockFulfiller`.
- `inventory.Service.FulfillReserved`: pemotongan stok final atomik (`reserved -= qty` dan `on_hand -= qty`, sinkronisasi `products.stock`, dan ledger `OUT`).
- `outbound.Service.MarkShipped`: transisi status `READY_TO_SHIP -> SHIPPED` yang dipanggil saat serah-terima kurir.
- Migrasi `2026_12_08_000012_create_couriers_table` dan `2026_12_08_000013_create_shipments_table`.
- Halaman Svelte 5 baru: `Couriers/Index.svelte`, `Couriers/Form.svelte`, `Shipping/Index.svelte`, `Shipping/Create.svelte`, `Shipping/Show.svelte`, serta modal cetak `ShippingPrintModal.svelte` untuk **Label Paket** (barcode resi JsBarcode) dan **Surat Jalan** (tanda tangan gudang/kurir/penerima).
- Seeder idempoten `database/seeders/shipping.go` (4 kurir demo: `JNE`, `JNT`, `SICEPAT`, `ARMADA`) dan factory `database/factories/shipping.go`.
- Unit test `modules/shipping/service_test.go` + `TestFulfillReservedReducesOnHandAndReservedAndGuardsErrors`, feature test end-to-end `tests/feature/shipping_test.go`, dan uji stres 10 goroutine concurrent `DispatchShipment` (`TestConcurrentDispatchSameShipmentDeductsStockExactlyOnce`).

### Changed
- `Layout.svelte`: menambahkan menu navigasi `Shipping & Resi` dan `Kurir` pada kelompok `Operations`.
- `Outbound/Index.svelte` & `Outbound/Show.svelte`: menambahkan status `SHIPPED` dan tombol `Buat Pengiriman / Resi` saat order berstatus `READY_TO_SHIP`.

## [0.5.0] - 2026-12-08 (Fase 4 WMS)

### Added
- `modules/outbound`: vertical slice lengkap untuk Order Keluar (`outbound_orders`, `outbound_items`, `outbound_scans`), terhubung ke `catalog` dan `inventory` lewat port interface `BarcodeLookup` dan `StockAllocator`.
- Migrasi `2026_12_08_000009_create_outbound_orders_table`, `2026_12_08_000010_create_outbound_items_table`, dan `2026_12_08_000011_create_outbound_scans_table`.
- Siklus status penuh dengan optimistic locking (`version`): `DRAFT` -> `RESERVED` -> `PICKING` -> `PACKING` -> `READY_TO_SHIP` (serta `CANCELLED` dengan pelepasan otomatis stok ter-reservasi).
- Reservasi & pembatalan stok **anti-deadlock**: item order selalu diurutkan deterministik `(product_id ASC, location_id ASC, id ASC)` sebelum mengunci `inventory_balances` di MariaDB, disertai perbaikan `modules/shared/tx.go` agar retry deadlock/lock-timeout berpusat di transaksi terluar (`!db.InTransaction(ctx)`).
- Rapid Barcode Scan API: `POST /api/outbound/{order}/scan-pick` dan `POST /api/outbound/{order}/scan-pack` dengan `scan_id` idempotency serta proteksi over-pick dan over-pack (`422`).
- Halaman Svelte 5 (`Outbound/Index.svelte`, `Outbound/Create.svelte`, `Outbound/Show.svelte`) lengkap dengan 5-step progress stepper, pemilih cepat saldo rak tersedia, panel rapid scanner audio/getar, dan log riwayat scan `PICK`/`PACK`.
- Seeder idempoten `database/seeders/outbound.go` (`OUT-DEMO-001`), factory `database/factories/outbound.go`, unit test `modules/outbound/service_test.go`, feature test `tests/feature/outbound_test.go`, serta uji stres concurrency MariaDB 20 goroutine berlawanan (`TestOutbound20ConcurrentOppositeReservesNoDeadlock`).

### Changed
- `Layout.svelte`: menambahkan menu navigasi `Outbound (Order)` pada kelompok `Operations`.

## [0.4.1] - 2026-12-08 (Ventorie Dashboard & UI Overhaul)

### Added
- `modules/dashboard`: vertical slice agregasi operasional gudang (`Overview`: KPI real-time, stok per zona, aktivitas 7 hari, segmentasi level stok, ringkasan GRN terbaru, kepadatan rak, timeline mutasi terakhir, & produk terbaru) pada rute `GET /dashboard` (`dashboard.index`).
- `resources/js/pages/Dashboard.svelte`: halaman Dashboard bergaya Ventorie lengkap dengan grafik Donut SVG distribusi zona, grafik Area Spline 7 hari interaktif, progress kesehatan stok, dan timeline aktivitas stok.
- Feature test `tests/feature/dashboard_test.go` untuk verifikasi kondisi DB kosong dan agregasi metrik penuh.

### Changed
- Rombak shell UI (`Layout.svelte`, `app.css`, `app.html`, `StockBadge.svelte`, `Pagination.svelte`, serta halaman indeks modul) mengadopsi sidebar gelap obsidian `#0B0D0E` (plus mobile drawer), aksen lime `#C8EE44`, font `Plus Jakarta Sans`, topbar sticky dengan quick search & tombol Scan Barcode global, dan kartu `16px`.
- Rute akar `/` sekarang mengarahkan ke `/dashboard` (`TestRootRedirectsToDashboard`).

## [0.4.0] - 2026-12-08 (Fase 3 WMS)

### Added
- `modules/inbound`: vertical slice lengkap untuk Supplier (`suppliers`) dan Penerimaan Barang / GRN (`inbound_receipts`, `inbound_items`, `inbound_scans`), terhubung ke `catalog` dan `inventory` lewat port interface `BarcodeLookup` dan `StockReceiver`.
- Migrasi `2026_12_08_000005_create_suppliers_table` s/d `2026_12_08_000008_create_inbound_scans_table`.
- API Rapid Barcode Scan `POST /api/inbound/{receipt}/scan` dengan `scan_id` idempotency anti double-scan dan kalkulasi otomatis `pack_qty × multiplier`.
- Halaman Svelte 5 baru: `Suppliers/Index.svelte` & `Suppliers/Form.svelte` (termasuk tab Sampah + proteksi hapus supplier bertransaksi), `Inbound/Index.svelte`, `Inbound/Create.svelte`, serta `Inbound/Show.svelte` (panel Rapid Barcode Scan + Web Audio beep/vibrate + log scan terbaru).
- Seeder idempoten `database/seeders/inbound.go` (3 supplier demo) & factory `database/factories/inbound.go`.
- Unit test `modules/inbound/service_test.go` dan HTTP/Inertia feature test `tests/feature/inbound_test.go`.

### Changed
- `Layout.svelte`: menambahkan menu navigasi `Inbound` dan `Supplier`.

## [0.3.0] - 2026-12-08 (Fase 2 WMS)

### Added
- `modules/inventory`: vertical slice lengkap untuk manajemen lokasi rak (`locations`), saldo stok O(1) (`inventory_balances`), dan riwayat mutasi append-only (`stock_movements`).
- Migrasi `2026_12_08_000002_create_locations_table`, `2026_12_08_000003_create_inventory_balances_table`, dan `2026_12_08_000004_create_stock_movements_table`.
- Operasi stok concurrency-safe (`Receive`, `Deduct`, `Reserve`, `Release`, `Adjust`, `Transfer`) dengan `LockForUpdate`, anti-deadlock lock ordering (`min(from, to)` -> `max(from, to)`), `idempotency_key` deduplication, dan sinkronisasi otomatis ke `products.stock`.
- Halaman Svelte 5 baru: `Inventory/Index.svelte` (4 KPI summary + modal Stock Opname & Transfer Antar Rak), `Inventory/Movements.svelte` (ledger mutasi), serta `Locations/Index.svelte` & `Locations/Form.svelte` (termasuk tab Sampah + proteksi hapus rak berisi stok).
- Seeder idempoten `database/seeders/inventory.go` (5 zona/rak gudang + saldo awal 12 produk) dan factory `database/factories/inventory.go`.
- Unit test `modules/inventory/service_test.go`, feature test `tests/feature/inventory_test.go`, dan 20-goroutine MariaDB concurrency stress test `tests/feature/inventory_concurrency_test.go`.

### Changed
- `Layout.svelte`: navigasi atas sekarang menampilkan `Produk`, `Inventori`, `Mutasi Stok`, dan `Lokasi Rak` beserta banner flash `error`.

## [0.2.1] - 2026-12-08

### Added
- Soft delete reusable di `modules/shared/soft_delete.go` (`SoftDeletableRepository`, `SoftDeleteBase[T]`, scope `NotDeleted` & `OnlyDeleted`).
- Migrasi `2026_12_08_000001_add_soft_deletes_to_products_table` (`deleted_at` + index).
- Endpoint `POST /products/{product}/restore` dan `DELETE /products/{product}/force`, serta tab **Sampah** (`?trashed=1`) dengan tombol **Pulihkan** dan modal konfirmasi **Hapus Permanen** di `Products/Index.svelte`.

### Changed
- `DELETE /products/{product}` kini melakukan soft delete (data & barcode tetap aman sampai dihapus permanen); `LookupBarcode` mengabaikan produk yang berada di sampah.
- Copy modal `DeleteButton.svelte` diperjelas menjadi "Pindahkan ke sampah?".

## [0.2.0] - 2026-12-08 (Fase 1 WMS)

### Added
- `modules/shared`: fondasi Modular Monolith dengan generic `Repository[T]`/`Base[T]` dan `Transactor` (`DBTransactor` memakai `db.TransactionWithAttempts` untuk retry Deadlock/LockTimeout + `NoopTransactor` untuk unit test).
- `modules/catalog`: vertical slice lengkap untuk Product + Multiple Barcode (`model.go`, `repository.go`, `service.go`, `form.go`, `handler.go`, `routes.go`).
- Migrasi `2026_12_08_000000_create_product_barcodes_table` (`product_id`, `code` unique, `label`, `pack_qty`, `is_primary`).
- Endpoint manajemen barcode (`POST /products/{product}/barcodes`, `PATCH /products/{product}/barcodes/{barcode}/primary`, `DELETE /products/{product}/barcodes/{barcode}`) dan API lookup cepat (`GET /api/barcodes/lookup?code=...`).
- Komponen Svelte barcode: `BarcodeSvg.svelte` (`jsbarcode`), `BarcodePrintModal.svelte` (preview & cetak label `1x/2x/4x/8x`), dan `BarcodeLookupModal.svelte` (scan cepat).
- Seeder idempoten mengisi barcode satuan (`899...`, `pack_qty=1`) dan dus (`CTN-...`, `pack_qty=12`) untuk data demo.
- Unit test untuk `modules/shared` & `modules/catalog` serta feature test untuk multiple barcode, primary switching/promotion, pencarian via barcode, dan API lookup.

### Changed
- Struktur aplikasi direfactor dari layered (`models/product.go`, `repositories/`, `services/product/`, `handlers/products/`) menjadi Modular Monolith (`modules/shared`, `modules/catalog`).
- Pencarian produk di `Products/Index` kini mencocokkan nama, SKU, atau salah satu kode barcode produk.
- `docs/PRD.md`, `docs/MILESTONES.md`, `README.md`, dan `AGENTS.md` diperbarui mengikuti roadmap 6 fase WMS (1 gudang, concurrency-safe).

## [0.1.2] - 2026-12-08

### Added
- Reusable `ConfirmModal.svelte` component (`resources/js/components/ConfirmModal.svelte`) with Bootstrap 5.3 + Font Awesome 7 styling, backdrop blur, keyboard Escape handling, and focus management.
- One-command Termux startup script `start.sh` (auto-starts MariaDB if needed, runs migrations, and starts the server).

### Changed
- `DeleteButton.svelte` now opens `ConfirmModal` instead of the browser-native `confirm()` dialog.

## [0.1.1] - 2026-12-08

### Added
- Unit tests for `services/product.Service` using an in-memory fake repository (`services/product/service_test.go`).
- Idempotent demo seeder (`database/seeders/products.go`) seeding 12 products across all stock badge states and 2 pages, plus idempotent `database` user seeder.
- Expanded feature tests covering `/` redirect, success flash messages on Store/Update/Destroy, and duplicate SKU rejection on Update.
- `svelte.config.js` so `vite-plugin-svelte` runs without missing-config notices.

### Fixed
- `Service.Create` now checks `repo.Create` error before returning the populated `models.Product`.
- Eliminated Svelte 5 `state_referenced_locally` compiler warnings in `Products/Index.svelte` and `Products/Form.svelte`, and made `aria-describedby` conditional on field errors.

### Changed
- Updated `README.md` and `AGENTS.md` to document the Svelte 5 + Bootstrap 5.3 + Font Awesome 7 + MariaDB setup.

## [0.1.0] - 2026-12-07

### Added
- Project scaffolded from the official Laravel for Go starter (`go.laravel.com` v0.2.0).
- MariaDB connection through `db/mysql` with the `mariadb://` scheme.
- `products` table: name, unique SKU, price (Rupiah), stock, description.
- Svelte 5 pages via Inertia v3: list (search + pagination), create/edit form, detail, error.
- Bootstrap 5.3 UI and Font Awesome 7 icons, plus `Pagination`, `StockBadge`, and `DeleteButton` components.
- Feature test for the product CRUD flow.
- Docs: PRD, milestones, changelog.
