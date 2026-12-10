# Arsitektur & Pola Desain — WMS Laravel Go

Dokumen ini menjelaskan bagaimana kodebase `wms-laravel-go` disusun agar tetap rapi, mudah diuji tanpa database pada level unit test, serta bebas circular dependency antar domain.

---

## 1. Mengapa Modular Monolith?

Untuk sistem gudang (*Warehouse Management System*) yang membutuhkan **transaksi stok atomik lintas proses** (misalnya memotong stok ter-reservasi sekaligus memindahkan status order outbound menjadi `SHIPPED`), *microservices* sejak hari pertama menambah biaya jaringan, distributed transaction, dan kerumitan deployment yang tidak diperlukan.

Pendekatan **Modular Monolith** memisahkan domain ke dalam paket Go terisolasi di [`modules/`](../modules/), tetapi tetap berjalan dalam satu binary dan satu transaksi database MariaDB.

### Aturan Batas Modul (*Module Boundaries*)

1. Setiap modul bisnis (`catalog`, `inventory`, `inbound`, `outbound`, `shipping`, `auth`, `security`, `monitoring`, `dashboard`) **tidak boleh** mengimpor `app/services`, `app/routes`, atau modul bisnis lain secara langsung.
2. Kebutuhan data baca lintas-modul dilayani dengan *read-only projection struct* (misalnya `ProductRef` dan `LocationRef` di `inbound`, `outbound`, dan `shipping`) yang hanya memetakan kolom yang dibutuhkan ke tabel yang sama (`func (ProductRef) TableName() string`).
3. Aksi atau validasi lintas-modul harus melalui **Port Interface** yang didefinisikan oleh modul pemanggil dan diimplementasikan lewat **Adapter** di [`services/services.go`](../services/services.go).
4. Utilitas generik yang dipakai bersama berada di [`modules/shared/`](../modules/shared/).

---

## 2. Anatomi Satu Vertical Slice

Setiap domain di `modules/<nama>/` mengikuti struktur file yang seragam agar developer mudah berpindah antar modul:

| File | Tanggung Jawab |
| :--- | :--- |
| `model.go` | Struct domain, konstanta status, read-only projection (`*Ref`), dan definisi **port interface** untuk dependensi ke modul lain |
| `repository.go` | Interface repository + implementasi MariaDB/SQL, query paginasi, `LockForUpdate`, & scope filter |
| `service.go` | Logika bisnis murni, validasi aturan status, koordinasi transaksi (`shared.Transactor`), dan domain errors |
| `form.go` | Struct request HTTP/JSON (`validation.For`, `rule.*`) agar validasi input terpisah dari handler |
| `handler.go` | HTTP handler tipis (ekstrak parameter, panggil `r.ValidateInto`, panggil service, kembalikan `inertia.Render`, `web.RedirectRoute`, atau `web.JSON`) |
| `routes.go` | Registrasi route Web (`RegisterWeb`) & internal JSON API (`RegisterAPI`) lengkap dengan middleware RBAC |
| `service_test.go` | Unit test service memakai **in-memory fake repository** dan `shared.NoopTransactor` |

---

## 3. Composition Root & Port/Adapter (`services/services.go`)

[`services/services.go`](../services/services.go) berperan sebagai **Composition Root**. Saat aplikasi menyala, `services.New` menginstansiasi seluruh repository, membungkus `shared.NewTransactor(...)`, menyambungkan adapter antar modul, dan menyimpannya ke dalam container request (`services.From(ctx)`).

Berikut seluruh adapter lintas-modul yang ada di `services/services.go`:

| Adapter | Modul Pemanggil | Modul Tujuan | Peran |
| :--- | :--- | :--- | :--- |
| `catalogBarcodeAdapter` | `inbound` | `catalog` | Mencari barcode & `pack_qty` saat rapid scan GRN |
| `inventoryReceiverAdapter` | `inbound` | `inventory` | Memanggil `inventory.Service.Receive` untuk menambah `on_hand` & mencatat mutasi `IN` |
| `outboundBarcodeAdapter` | `outbound` | `catalog` | Mencari barcode saat scan *picking* dan *packing* |
| `inventoryAllocatorAdapter` | `outbound` | `inventory` | Memanggil `Reserve` saat order di-reserve dan `Release` saat order dibatalkan |
| `outboundOrderAdapter` | `shipping` | `outbound` | Mengubah status order `READY_TO_SHIP -> SHIPPED` via `MarkShipped` |
| `inventoryFulfillerAdapter` | `shipping` | `inventory` | Memanggil `FulfillReserved` saat kurir menerima paket (`reserved -= qty`, `on_hand -= qty`) |
| `securityRecorderAdapter` | `auth` | `security` | Meneruskan strike login gagal / throttled ke engine auto-ban `RecordStrikeAndMaybeBan` |

```mermaid
flowchart LR
    INB["modules/inbound"] -->|"BarcodeLookup / StockReceiver"| SVC["services/services.go"]
    OUT["modules/outbound"] -->|"BarcodeLookup / StockAllocator"| SVC
    SHP["modules/shipping"] -->|"OrderPort / StockFulfiller"| SVC
    AUTH["modules/auth"] -->|"SecurityRecorder"| SVC
    SVC --> CAT["modules/catalog"]
    SVC --> INV["modules/inventory"]
    SVC --> SEC["modules/security"]
```

---

## 4. Fondasi DRY: `modules/shared/`

Paket [`modules/shared/`](../modules/shared/) menyediakan 4 komponen utama agar kode CRUD, Soft Delete, Transaksi, dan Caching tidak diulang di tiap modul:

1. **Generic Repository (`Base[T]`)** di [`modules/shared/repository.go`](../modules/shared/repository.go):
   Membungkus operasi dasar `Find`, `Create`, `Update`, dan `Delete` menggunakan Go generics (`go.laravel.com/model`).
2. **Reusable Soft Delete (`SoftDeleteBase[T]`)** di [`modules/shared/soft_delete.go`](../modules/shared/soft_delete.go):
   - Scope `NotDeleted[T]` (`deleted_at IS NULL`) dan `OnlyDeleted[T]` (`deleted_at IS NOT NULL`).
   - Method siap pakai `Find`, `FindTrashed`, `Delete` (mengisi `deleted_at`), `Restore` (`deleted_at = nil`), `ForceDelete`, dan `CountTrashed`.
   - Dipakai ulang pada `Product`, `Location`, `Supplier`, dan `Courier`.
3. **Transactor (`DBTransactor` & `NoopTransactor`)** di [`modules/shared/tx.go`](../modules/shared/tx.go):
   - Production memakai `DBTransactor` dengan retry otomatis saat konflik konkurensi.
   - Unit test memakai `NoopTransactor` sehingga seluruh aturan bisnis dapat diuji dalam hitungan milidetik tanpa menjalankan MariaDB.
4. **Application Cache (`RememberJSON`)** di [`modules/shared/cache.go`](../modules/shared/cache.go):
   - Membungkus `go.laravel.com/cache` untuk caching JSON bertipe aman (digunakan oleh `dashboard.Service.Overview` dan `catalog.Service.LookupBarcode`) dengan dukungan invalidasi otomatis pasca-mutasi.

---

## 5. Frontend: Inertia v3 + Svelte 5 (Pure JavaScript)

Alih-alih membangun REST API terpisah untuk setiap layar CRUD, server Go langsung merender komponen halaman Svelte melalui **Inertia.js v3**:

- **Shared Props Global** di [`bootstrap/app.go`](../bootstrap/app.go): setiap respons Inertia otomatis membawa `name`, `status` (flash session), dan `auth` (`user` + peta izin `can` dari [`models/user.go`](../models/user.go)).
- **Komponen Shell & UI** di [`resources/js/components/`](../resources/js/components/):
  - `Layout.svelte` — Sidebar obsidian `#0B0D0E` dengan aksen lime `#C8EE44`, navigasi dinamis berdasarkan `auth.can`, topbar sticky, dan banner flash message.
  - `Pagination.svelte` — Paginasi aman tanpa `{@html}` untuk mencegah HTML injection.
  - `StockBadge.svelte` — Indikator status stok & dokumen yang konsisten.
  - `ShippingPrintModal.svelte` — Cetak Label Paket (dengan `JsBarcode`) dan Surat Jalan.
- **Svelte 5 Runes Tanpa TypeScript:** Halaman di [`resources/js/pages/`](../resources/js/pages/) memakai sintaks Svelte 5 (`$props()`, `$state()`, `$derived()`) dalam file `.svelte` / `.js` murni.
- **CSRF pada Request `fetch` Manual:** Untuk halaman yang memanggil endpoint internal `/api/*` (seperti *rapid barcode scanner*), helper [`resources/js/lib/http.js`](../resources/js/lib/http.js) membaca token dari meta tag `<meta name="csrf-token">` atau cookie `XSRF-TOKEN` dan mengirimkannya via header `X-CSRF-TOKEN`.

---

## 6. Peta Skema Database (22 Migrasi)

Seluruh perubahan skema dikelola secara *forward-only* di [`database/migrations/`](../database/migrations/):

| Kelompok | Migrasi | Tabel Utama |
| :--- | :--- | :--- |
| **Core & Session** | `0001_01_01_000000` – `000002`, `2026_12_08_000014` – `000015` | `users` (dengan `role`, `is_active`), `sessions`, `cache`, `jobs`, + kolom `performed_by` pada tabel mutasi |
| **Catalog** | `2026_12_07_000000`, `2026_12_08_000000` – `000001` | `products` (`soft delete`, sinkronisasi kolom `stock`), `product_barcodes` (`pack_qty`, `is_primary`) |
| **Inventory** | `2026_12_08_000002` – `000004` | `locations` (`soft delete`), `inventory_balances` (`on_hand`, `reserved`), `stock_movements` (ledger + `idempotency_key`) |
| **Inbound (GRN)** | `2026_12_08_000005` – `000008` | `suppliers` (`soft delete`), `inbound_receipts` (`version`), `inbound_items`, `inbound_scans` (`scan_id`) |
| **Outbound** | `2026_12_08_000009` – `000011` | `outbound_orders` (`version`), `outbound_items`, `outbound_scans` (`phase`: `PICK`/`PACK`, `scan_id`) |
| **Shipping** | `2026_12_08_000012` – `000013` | `couriers` (`soft delete`), `shipments` (tracking number, status pengiriman) |
| **Security** | `2026_12_08_000016` – `000017` | `blocked_ips` (manual & auto-ban), `security_events` (audit serangan WAF, login strike, RBAC, body limit) |
