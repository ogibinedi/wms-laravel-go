# PRD: Laravel Go Warehouse & Shipping (WMS)

| | |
| --- | --- |
| Status | v1.0.0 — Seluruh Fase 0–6 WMS selesai (termasuk Auth/RBAC & Security Hardening) |
| Scope | 1 Gudang dulu, fokus fitur dulu (RBAC di Fase 6) |
| Stack | Laravel for Go v0.2 (Go 1.27), MariaDB, Inertia v3 + Svelte 5, Bootstrap 5.3, Font Awesome 7, JsBarcode |
| Architecture | Modular Monolith (`modules/`), Clean Architecture, Repository Pattern, DRY |

## 1. Latar Belakang & Tujuan

Membangun aplikasi **Inventory Gudang (WMS) sampai Shipping** untuk 1 gudang yang mampu menangani operasional harian 20+ staf gudang yang melakukan scan barcode secara bersamaan tanpa race condition, lost update, atau bottleneck database.

## 2. Arsitektur Modular Monolith

Setiap domain disusun sebagai *vertical slice* di `modules/<domain>/`:

```
modules/
  shared/      # Base[T] generic repository, Transactor (retry Deadlock/LockTimeout)
  catalog/     # [Fase 1] Master Produk + Multiple Barcode (satuan/dus/supplier) + Lookup & Print
  inventory/   # [Fase 2] Rak/bin, Saldo (on_hand/reserved/available), Ledger mutasi, Opname
  inbound/     # [Fase 3] Supplier, Receiving (GRN), Rapid Barcode Scan
  outbound/    # [Fase 4] Order keluar, Reserve anti-deadlock, Picking & Packing scan
  shipping/    # [Fase 5] Kurir, No. Resi, Surat Jalan & Label Paket, Serah-terima
  auth/        # [Fase 6] Login & RBAC (admin, inbound, picker, packer, shipping)
```

Aturan batas modul:
- Modul hanya mengakses tabel miliknya sendiri lewat repository internalnya.
- Modul lain berkomunikasi lewat `Service` publik (di-wire di `services/services.go`).
- `modules/*` tidak mengimpor `app/services` atau `app/routes` agar bebas *circular import*.

## 3. Desain Concurrency & Anti-Bottleneck (20+ Staf Scan Bersamaan)

1. **InnoDB Row-Level Lock (`SELECT ... FOR UPDATE`) + Index:**
   - Mutasi stok mengunci baris produk/lokasi yang bersangkutan saja, sehingga scan pada produk berbeda tetap berjalan paralel.
2. **Urutan Lock Konsisten (`ORDER BY product_id ASC`):**
   - Mencegah deadlock saat satu dokumen mengunci banyak SKU sekaligus.
3. **Retry Otomatis Deadlock & Lock Timeout (`modules/shared.DBTransactor`):**
   - Memakai `db.TransactionWithAttempts(ctx, 3, fn)` untuk retry otomatis pada MariaDB error `1213` (Deadlock) dan `1205` (Lock Timeout).
4. **Transaksi Singkat:**
   - Validasi, formatting, dan render halaman selalu berada di luar transaksi database.
5. **Saldo vs Ledger (`inventory_balances` vs `stock_movements`):**
   - Saldo dibaca O(1) dari tabel balance (tidak pernah `SUM()` dari ledger saat transaksi berjalan).
6. **Optimistic Locking (`version`) & Idempotency Key (`scan_id`):**
   - Mencegah double-claim dokumen dan double-scan saat koneksi Wi-Fi gudang tersendat.

## 4. Fitur Fase 1: Catalog & Multiple Barcode (Selesai)

### Data Model
- **`products`**: `id`, `name`, `sku` (unique), `price`, `stock`, `description`, `deleted_at` (soft delete), timestamps.
- **`product_barcodes`**: `id`, `product_id` (FK cascade), `code` (unique, max 128), `label` (default `"Satuan"`), `pack_qty` (default `1`), `is_primary` (default `false`), timestamps.

### Soft Delete & Sampah
- Menghapus produk di list/detail memindahkan data ke **Sampah** (`deleted_at` diisi, tidak dihapus fisik), sehingga riwayat stok, order, maupun barcode tetap aman.
- Produk di Sampah disembunyikan dari daftar aktif, detail, dan scan lookup (`/api/barcodes/lookup`), serta dapat **Dipulihkan** atau **Hapus Permanen** lewat tab **Sampah** (`/products?trashed=1`).

### Aturan Multiple Barcode
- 1 produk dapat memiliki banyak barcode (mis. EAN satuan `pack_qty=1`, barcode dus `pack_qty=12`, barcode supplier).
- Barcode pertama yang ditambahkan untuk sebuah produk otomatis menjadi barcode utama (`is_primary=true`).
- Menandai barcode baru sebagai utama otomatis menonaktifkan flag `is_primary` barcode sebelumnya dalam satu transaksi.
- Menghapus barcode utama otomatis mempromosikan barcode berikutnya menjadi utama.
- Pencarian `/products?search=...` mencocokkan nama, SKU, atau salah satu kode barcode produk.
- Endpoint cepat `GET /api/barcodes/lookup?code=...` mengembalikan detail barcode (termasuk `pack_qty`) dan produknya dalam JSON.
- Preview SVG `CODE128` (`JsBarcode`) dan modal cetak label (`1x/2x/4x/8x` via `window.print()`).

## 5. Fitur Fase 2: Warehouse Rak & Inventory Ledger (Selesai)

### Data Model
- **`locations`**: `id`, `code` (unique, max 32), `name`, `zone` (`RECEIVING` / `STORAGE` / `PACKING` / `SHIPPING`), `is_active`, `deleted_at` (soft delete), timestamps.
- **`inventory_balances`**: `id`, `product_id` (FK cascade), `location_id` (FK restrict), `on_hand`, `reserved`, `UNIQUE(product_id, location_id)`. Saldo tersedia = `on_hand - reserved`.
- **`stock_movements`**: append-only ledger (`IN`, `OUT`, `RESERVE`, `RELEASE`, `ADJUSTMENT`, `TRANSFER_OUT`, `TRANSFER_IN`), `qty_delta`, `balance_after`, `reserved_after`, `reference_type`, `reference_id`, `idempotency_key` (unique nullable), `note`.

### Mekanisme Concurrency & Anti-Deadlock
- Semua mutasi stok (`Receive`, `Deduct`, `Reserve`, `Release`, `Adjust`, `Transfer`) mengunci baris `inventory_balances` via `LockForUpdate()` sebelum mengecek `idempotency_key` dan mengubah saldo.
- `Transfer` antar rak selalu mengunci `min(FromLocationID, ToLocationID)` lebih dulu lalu `max(...)` untuk mencegah deadlock dua arah.
- Setiap perubahan `on_hand` langsung menyinkronkan total `products.stock`.
- Lokasi rak yang masih menyimpan stok (`on_hand > 0` atau `reserved > 0`) ditolak saat akan dihapus.

## 6. Fitur Fase 3: Inbound (Supplier, GRN & Rapid Barcode Scan) (Selesai)

### Data Model
- **`suppliers`**: `id`, `code` (unique), `name`, `phone`, `email`, `address`, `deleted_at` (soft delete), timestamps.
- **`inbound_receipts`**: `id`, `receipt_number` (unique `GRN-YYYYMMDD-XXXXXX`), `supplier_id`, `location_id`, `status` (`DRAFT`/`COMPLETED`/`CANCELLED`), `version` (optimistic lock), `note`, `received_at`.
- **`inbound_items`**: `id`, `inbound_receipt_id`, `product_id`, `expected_qty`, `received_qty`, `last_scanned_code`, `UNIQUE(inbound_receipt_id, product_id)`.
- **`inbound_scans`**: log audit tiap scan (`scan_id` unique untuk idempotency, `barcode_code`, `product_id`, `pack_qty`, `qty_added`).

### Alur & Keamanan Concurrency
- `modules/inbound` terpisah penuh dari `catalog` & `inventory` lewat port interface `BarcodeLookup` & `StockReceiver` (di-wire lewat adapter di `services/services.go`).
- Mode **Rapid Barcode Scan** (`POST /api/inbound/{receipt}/scan`) menerima barcode satuan maupun dus (`pack_qty × multiplier`), memakai `scan_id` UUID anti double-scan, bunyi beep Web Audio + getar HP, serta jeda 300ms rapid-duplicate guard.
- **Selesaikan & Masuk Stok** memverifikasi `status = DRAFT` dan `version` secara atomic (`CompleteOptimistic`), lalu memanggil `inventory.Service.Receive` per item secara berurutan (`product_id ASC`) di dalam satu transaksi database.

## 7. Fitur Fase 4: Outbound (Order, Reserve Anti-Deadlock, Picking, Packing) (Selesai)

### Data Model
- **`outbound_orders`**: `id`, `order_number` (unique `OUT-YYYYMMDD-XXXXXX`), `customer_name`, `customer_phone`, `shipping_address`, `status` (`DRAFT`/`RESERVED`/`PICKING`/`PACKING`/`READY_TO_SHIP`/`CANCELLED`), `version` (optimistic lock), `note`, `reserved_at`, `picked_at`, `packed_at`, timestamps.
- **`outbound_items`**: `id`, `outbound_order_id`, `product_id`, `location_id`, `ordered_qty`, `picked_qty`, `packed_qty`, `last_scanned_code`, `UNIQUE(outbound_order_id, product_id, location_id)`.
- **`outbound_scans`**: log audit scan picking & packing (`phase` `PICK`/`PACK`, `scan_id` unique, `barcode_code`, `product_id`, `location_id`, `pack_qty`, `qty_added`).

### Alur & Keamanan Concurrency
- `ReserveOrder` mengurutkan semua baris item menurut `(product_id ASC, location_id ASC, id ASC)` sebelum mengunci baris `inventory_balances` melalui `StockAllocator.Reserve`, mencegah deadlock walau 20 order masuk bersamaan dengan urutan produk saling berlawanan.
- `CancelOrder` melepas seluruh stok ter-reservasi secara atomik melalui `StockAllocator.Release` dengan idempotency key `OUT-REL-{orderID}-ITEM-{itemID}`.
- `ScanPick` dan `ScanPack` memvalidasi kesesuaian SKU dalam order serta menolak kelebihan qty pesan/pick (`422`), mendukung barcode satuan maupun dus, dan mencegah double-scan lewat `scan_id`.

## 8. Fitur Fase 5: Shipping (Kurir, Resi, Surat Jalan & Potong Stok Final) (Selesai)

### Data Model
- **`couriers`**: `id`, `code` (unique), `name`, `service_type`, `phone`, `is_active`, `deleted_at` (soft delete), timestamps.
- **`shipments`**: `id`, `shipment_number` (unique `SHP-YYYYMMDD-XXXXXX`), `outbound_order_id`, `courier_id`, `tracking_number` (unique nullable), `status` (`PENDING`/`DISPATCHED`/`DELIVERED`/`CANCELLED`), `version` (optimistic lock), `weight_grams`, `colli_count`, `handed_over_to`, `note`, `dispatched_at`, `delivered_at`.

### Alur & Keamanan Concurrency
- Saat **Serah-terima Kurir (`DispatchShipment`)** dijalankan di satu transaksi, optimistic locking `WHERE status='PENDING' AND version=?` menjamin hanya satu request yang bisa melakukan serah-terima meski ditekan serentak oleh 10 staf.
- Status `outbound_orders` diperbarui menjadi `SHIPPED`, lalu seluruh item diproses secara berurutan (`product_id ASC, location_id ASC`) via `inventory.Service.FulfillReserved` untuk memotong `reserved` dan `on_hand` sekaligus menulis ledger `OUT`.

## 9. Fitur Fase 6: Auth, RBAC & Defense-in-Depth Security Hardening (Selesai)

### Autentikasi, RBAC & Audit Trail
- Session-based authentication dengan `models.Users` (hanya akun `is_active = true` yang dapat login), password bcrypt, `EncryptHistory: true`, dan rate limit login (`5/menit` + auto-ban setelah 8 kali gagal dalam 10 menit).
- 5 role operasional: `admin`, `inbound`, `picker`, `packer`, `shipping`, ditegakkan oleh `policies.RequireRoles` & `auth.Authorize` baik pada rute Web maupun API scan JSON.
- Kolom audit `performed_by` mencatat ID staf yang melakukan mutasi stok, GRN, outbound, dan pengiriman.

### Security Hardening (Defense-in-Depth)
- **WAF & IP Auto-Ban (`modules/security`)**: memblokir SQLi, XSS, path traversal, & probe file sensitif (`403 Forbidden`), mencatat ke `security_events`, dan memblokir otomatis IP pelanggar (`blocked_ips`) selama 30 menit setelah 3 pelanggaran.
- **Anti-DDoS & Payload Hardening**: pembatasan ukuran body `1 MB` (`413`), rate limit bertingkat (`guest-auth`, `web-global`, `api-scan`, `api-public`), serta konsol manajemen blokir IP di `/security`.
- **Browser & CSRF Hardening**: CSP strict (`script-src 'self'`), `X-Frame-Options: DENY`, `nosniff`, `COOP/CORP`, zero `{@html}` di Svelte, dan header `X-CSRF-TOKEN` pada seluruh permintaan `fetch` scanner.

## 10. Keputusan Redis

Belum diperlukan di tahap awal (1 instance server + MariaDB). Semua operasi cache, session, dan queue menggunakan database driver. Ketika nanti berkembang ke multi-instance atau throughput queue/rate-limit tinggi, driver dapat diganti lewat `.env` tanpa mengubah logic domain.
