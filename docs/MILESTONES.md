# Milestones & Progress

Last updated: 2026-12-08

| Fase | Modul / Fokus | Status | Progress |
| --- | --- | --- | --- |
| Fase 0 | Setup Go 1.27, MariaDB, Svelte 5, Bootstrap 5, CRUD awal | Done | 100% |
| Fase 1 | Modular Monolith (`modules/shared`, `modules/catalog`) + Multiple Barcode | Done | 100% |
| Fase 2 | Warehouse (1 Gudang + Rak) & Inventory Ledger + Concurrency Test | Done | 100% |
| Fase 3 | Inbound (Supplier, GRN, Rapid Barcode Scan + Idempotency) | Done | 100% |
| UI v2 | Ventorie Dashboard (`modules/dashboard` + Sidebar Obsidian UI Overhaul) | Done | 100% |
| Fase 4 | Outbound (Order, Reserve Anti-Deadlock, Picking, Packing) | Done | 100% |
| Fase 5 | Shipping (Kurir, Resi, Surat Jalan, Potong Stok Final) | Done | 100% |
| Fase 6 | Auth, RBAC & Defense-in-Depth Security Hardening | Done | 100% |

## Fase 1: Modular Monolith + Multiple Barcode (Done)
- [x] `modules/shared`: generic `Repository[T]`/`Base[T]`, `SoftDeleteBase[T]`, dan `Transactor` (`db.TransactionWithAttempts` + `NoopTransactor`)
- [x] `modules/catalog`: vertical slice (`model.go`, `repository.go`, `service.go`, `form.go`, `handler.go`, `routes.go`)
- [x] Migrasi `product_barcodes` (`code` unique, `label`, `pack_qty`, `is_primary`, FK cascade)
- [x] Pencarian produk berdasarkan nama, SKU, maupun kode barcode (`WhereHas`)
- [x] API lookup cepat `GET /api/barcodes/lookup?code=...`
- [x] UI Svelte: kelola multiple barcode di detail produk, modal Cek/Scan Barcode, render SVG (`JsBarcode`), cetak label (`1x/2x/4x/8x`)
- [x] Seeder demo idempoten untuk produk + barcode satuan/dus
- [x] Soft delete (`deleted_at`), tab Sampah (`/products?trashed=1`), Pulihkan, & Hapus Permanen
- [x] Unit test (`modules/shared`, `modules/catalog`) & HTTP/Inertia feature test

## Fase 2: Warehouse Rak & Inventory Ledger (Done)
- [x] `modules/inventory`: vertical slice lengkap (`model.go`, `repository.go`, `service.go`, `form.go`, `handler.go`, `routes.go`) tanpa circular import ke `modules/catalog`
- [x] Migrasi `locations` (soft delete + zona), `inventory_balances` (`on_hand`, `reserved`), & `stock_movements` (append-only ledger + `idempotency_key` unique)
- [x] InnoDB row-level lock (`LockForUpdate`) + anti-deadlock `Transfer` (ascending `location_id` lock order) + sinkronisasi `products.stock`
- [x] Lokasi rak tidak bisa dihapus jika masih menyimpan stok (`ErrLocationHasStock`)
- [x] UI Svelte: `/inventory` (4 KPI summary, filter rak/low-stock, modal Stock Opname & Transfer Rak), `/inventory/movements`, dan `/locations` (CRUD + Sampah)
- [x] Seeder idempoten 5 lokasi rak + saldo awal 12 produk (`SEED-OPENING-<SKU>`)
- [x] Unit test (`modules/inventory/service_test.go`), HTTP/Inertia feature test (`inventory_test.go`), & **20-goroutine MariaDB concurrency stress test** (`inventory_concurrency_test.go`)

## Fase 3: Inbound (Supplier, GRN & Rapid Barcode Scan) (Done)
- [x] `modules/inbound`: vertical slice terpisah dengan port interface `BarcodeLookup` & `StockReceiver` (di-wire lewat adapter di `services/services.go`)
- [x] Migrasi `suppliers`, `inbound_receipts` (status + optimistic `version`), `inbound_items`, & `inbound_scans` (`scan_id` unique)
- [x] Rapid Barcode Scan (`POST /api/inbound/{receipt}/scan`): auto-kali `pack_qty`, `scan_id` idempotency, Web Audio beep + `navigator.vibrate`, & 300ms guard
- [x] Selesaikan GRN secara atomic (`CompleteOptimistic`) & otomatis tambah saldo di `modules/inventory` + sinkronkan `products.stock`
- [x] UI Svelte: `/suppliers` (CRUD + Sampah), `/inbound`, `/inbound/create`, `/inbound/{id}` (Rapid Scan + Item Manual + Log Scan)
- [x] Seeder demo idempoten 3 supplier + unit test (`modules/inbound/service_test.go`) & feature test (`tests/feature/inbound_test.go`)

## Fase 4: Outbound (Order, Reserve Anti-Deadlock, Picking, Packing) (Done)
- [x] `modules/outbound`: vertical slice terpisah dengan port interface `BarcodeLookup` & `StockAllocator` (`Reserve` / `Release`), di-wire di `services/services.go`
- [x] Perbaikan `modules/shared/tx.go` agar retry deadlock/lock-timeout hanya dijalankan pada transaksi terluar (`!db.InTransaction`)
- [x] Migrasi `outbound_orders`, `outbound_items`, dan `outbound_scans`
- [x] State machine optimistic (`version`): `DRAFT -> RESERVED -> PICKING -> PACKING -> READY_TO_SHIP` serta `CANCELLED` (otomatis melepas stok ter-reservasi)
- [x] Anti-deadlock deterministic sorting `(product_id ASC, location_id ASC, id ASC)` saat reservasi & cancel
- [x] Rapid Barcode Scan untuk `POST /api/outbound/{order}/scan-pick` & `POST /api/outbound/{order}/scan-pack` dengan `scan_id` idempotency dan proteksi over-pick / over-pack
- [x] UI Svelte: `Outbound/Index.svelte`, `Outbound/Create.svelte`, `Outbound/Show.svelte` (5-step stepper + rapid scanner + progress bar per baris)
- [x] Seeder idempoten `OUT-DEMO-001`, unit test `service_test.go`, feature test `outbound_test.go`, & **20-goroutine opposite lock-order MariaDB concurrency test** (`outbound_concurrency_test.go`)

## Fase 5: Shipping (Kurir, Resi, Surat Jalan, Potong Stok Final) (Done)
- [x] `modules/shipping`: vertical slice terpisah dengan port interface `OrderPort` (`MarkShipped`) & `StockFulfiller` (`FulfillReserved`)
- [x] `inventory.Service.FulfillReserved`: memotong `reserved` + `on_hand` atomik, sinkron `products.stock`, dan menulis ledger `OUT`
- [x] `outbound.Service.MarkShipped`: transisi aman `READY_TO_SHIP -> SHIPPED`
- [x] Migrasi `couriers` (soft delete) dan `shipments` (optimistic `version`, `tracking_number` unique nullable)
- [x] UI Svelte: `Couriers/Index.svelte`, `Couriers/Form.svelte`, `Shipping/Index.svelte`, `Shipping/Create.svelte`, `Shipping/Show.svelte`, dan `ShippingPrintModal.svelte` (Cetak Label Paket + Surat Jalan)
- [x] Seeder 4 kurir demo (`JNE`, `JNT`, `SICEPAT`, `ARMADA`), unit test, feature test end-to-end, & 10-goroutine concurrent `DispatchShipment` test

## Fase 6: Auth, RBAC & Security Hardening (Done)
- [x] Session authentication Laravel for Go (`models.Users`), `EncryptHistory: true`, halaman Login modern (`Auth/Login.svelte`), dan manajemen user admin (`/users`)
- [x] 5-role RBAC (`admin`, `inbound`, `picker`, `packer`, `shipping`) via `policies/rbac.go` pada seluruh rute web & scanner API + sidebar filtering
- [x] Audit trail `performed_by` pada `stock_movements`, `inbound_receipts`, `outbound_orders`, dan `shipments`
- [x] `modules/security`: WAF (SQLi/XSS/Traversal/Probe), IP Blocklist & Auto-Ban (`blocked_ips` + `security_events`), `HardenedHeaders` (strict CSP, `X-Frame-Options: DENY`, `nosniff`, COOP/CORP, `no-store`), `BodyLimit` (1 MB -> `413`), tiered anti-DDoS rate limiting, & UI `/security`
- [x] Zero `{@html}` di Svelte (`Pagination.svelte`) + `X-CSRF-TOKEN` pada seluruh fetch scanner
- [x] Test lengkap (`modules/auth/service_test.go`, `modules/security/waf_test.go`, `tests/feature/auth_rbac_test.go`, `tests/feature/security_hardening_test.go`)
