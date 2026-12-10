# Referensi Route, Scanner API & State Machine

Dokumen ini merangkum seluruh endpoint Web & API yang terdaftar di [`routes/web.go`](../routes/web.go) dan [`routes/api.go`](../routes/api.go), lengkap dengan role yang diizinkan serta siklus status dokumen WMS.

---

## 1. Daftar Route Web & API

### A. Publik, Health Check & Autentikasi

| Method | Path | Name | Akses / Middleware |
| :--- | :--- | :--- | :--- |
| `GET` | `/up` | `health check` | Publik (dilewati WAF untuk liveness probe) |
| `GET` | `/api/version` | — | Publik, throttle `60/menit` (`api-public`) |
| `GET` | `/login` | `login` | Tamu (`RedirectIfAuthenticated`), throttle `30/menit` |
| `POST` | `/login` | `login.store` | Tamu, throttle `30/menit` + `5/menit` per email+IP |
| `POST` | `/logout` | `logout` | Semua user login |
| `GET` | `/` | — | Redirect ke `/dashboard` |
| `GET` | `/dashboard` | `dashboard` | Semua user login |
| `GET` / `HEAD` / `PUT` | `/storage/{path...}` | `storage.public` | Mounted public local disk (`go.laravel.com/storage`) |
| `GET` / `HEAD` / `PUT` | `/storage/private/local/{path...}` | `storage.local` | Mounted private local disk (`go.laravel.com/storage`) |

> **Catatan Fallback (`v0.3.0`):** Route fallback `/{fallback...}` dan `/api/{fallback...}` hanya menangani `GET` dan `HEAD`. Method selain itu ke path tak dikenal langsung mendapat `404` tanpa melewati `ValidateCSRFToken`.

### B. Administrasi & Keamanan (`admin` saja)

| Method | Path | Name | Keterangan |
| :--- | :--- | :--- | :--- |
| `GET` | `/users` | `users.index` | Daftar akun staf & filter role |
| `GET` | `/users/create` | `users.create` | Form tambah staf |
| `POST` | `/users` | `users.store` | Simpan akun staf baru |
| `GET` | `/users/{user}/edit` | `users.edit` | Form edit nama, role, & reset password |
| `PUT` / `PATCH` | `/users/{user}` | `users.update` | Perbarui staf (guard anti-turunkan admin terakhir) |
| `POST` | `/users/{user}/toggle-active` | `users.toggle_active` | Aktif/nonaktifkan staf (guard anti-nonaktifkan diri sendiri & admin terakhir) |
| `GET` | `/security` | `security.index` | Security Center: daftar IP diblokir & log `security_events` |
| `POST` | `/security/block-ip` | `security.block_ip` | Blokir IP manual (durasi menit atau permanen) |
| `DELETE` | `/security/block-ip/{block}` | `security.unblock_ip` | Lepas blokir IP |
| `GET` | `/monitoring/errors` | `monitoring.errors.index` | Panel error logs & tail log harian (`storage/logs/laravel-*.log`) |
| `POST` | `/monitoring/errors/{errorLog}/resolve` | `monitoring.errors.resolve` | Tandai error log sudah ditangani |
| `DELETE` | `/monitoring/errors/resolved` | `monitoring.errors.clear_resolved` | Bersihkan error log yang sudah resolved |
| `POST` | `/monitoring/cache/flush` | `monitoring.cache.flush` | Flush application cache (dashboard & barcode lookup) |

### C. Katalog Produk & Barcode

- **Baca:** Semua user login (`GET /products`, `GET /products/{product}`).
- **Tulis (`admin`, `inbound`):**

| Method | Path | Name | Keterangan |
| :--- | :--- | :--- | :--- |
| `GET` | `/products/create` | `products.create` | Form tambah produk |
| `POST` | `/products` | `products.store` | Buat produk (+ barcode utama opsional) |
| `GET` | `/products/{product}/edit` | `products.edit` | Form edit produk |
| `PUT` / `PATCH` | `/products/{product}` | `products.update` | Simpan perubahan produk |
| `DELETE` | `/products/{product}` | `products.destroy` | Soft delete (pindah ke tab Sampah) |
| `POST` | `/products/{product}/restore` | `products.restore` | Pulihkan dari Sampah |
| `DELETE` | `/products/{product}/force` | `products.force_destroy` | Hapus permanen (hanya jika tidak bertransaksi) |
| `POST` | `/products/{product}/barcodes` | `products.barcodes.store` | Tambah barcode kemasan (`pack_qty`) |
| `PATCH` | `/products/{product}/barcodes/{barcode}/primary` | `products.barcodes.primary` | Jadikan barcode utama |
| `DELETE` | `/products/{product}/barcodes/{barcode}` | `products.barcodes.destroy` | Hapus barcode produk |
| `POST` | `/products/{product}/image` | `products.image.store` | Upload/ganti foto produk (multipart maks 5 MB) |
| `DELETE` | `/products/{product}/image` | `products.image.destroy` | Hapus foto produk |

### D. Inventori & Lokasi Rak

- **Baca:** Semua user login (`GET /inventory`, `GET /inventory/movements`, `GET /locations`).
- **Tulis (`admin`, `inbound`, `picker`, `packer`):**

| Method | Path | Name | Keterangan |
| :--- | :--- | :--- | :--- |
| `POST` | `/inventory/adjust` | `inventory.adjust` | Stock Opname (ubah `on_hand` + ledger `ADJUSTMENT`) |
| `POST` | `/inventory/transfer` | `inventory.transfer` | Pindah stok antar rak (anti-deadlock lock ordering) |
| `GET` / `POST` | `/locations/create`, `/locations` | `locations.create`, `locations.store` | Tambah lokasi rak baru |
| `GET` / `PUT` / `PATCH` | `/locations/{location}/edit`, `/locations/{location}` | `locations.edit`, `locations.update` | Ubah lokasi rak |
| `DELETE` / `POST` / `DELETE` | `/locations/{location}`, `.../restore`, `.../force` | `locations.destroy`, `locations.restore`, `locations.force_destroy` | Soft delete, restore, & hapus permanen rak kosong |

### E. Supplier & Inbound GRN (`admin`, `inbound`)

| Method | Path | Name | Keterangan |
| :--- | :--- | :--- | :--- |
| Resource | `/suppliers*` (+ `restore`, `force`) | `suppliers.*` | CRUD & Soft Delete Supplier |
| `GET` | `/inbound` | `inbound.index` | Daftar dokumen penerimaan barang (GRN) |
| `GET` / `POST` | `/inbound/create`, `/inbound` | `inbound.create`, `inbound.store` | Buat dokumen GRN baru (`DRAFT`) |
| `GET` | `/inbound/{receipt}` | `inbound.show` | Detail GRN & layar Rapid Barcode Scan |
| `POST` / `DELETE` | `/inbound/{receipt}/items`, `.../items/{item}` | `inbound.items.store`, `inbound.items.destroy` | Tambah/ubah/hapus item GRN saat `DRAFT` |
| `POST` | `/inbound/{receipt}/complete` | `inbound.complete` | Selesaikan GRN & masukkan stok ke `inventory_balances` |
| `POST` | `/inbound/{receipt}/cancel` | `inbound.cancel` | Batalkan GRN `DRAFT` |

### F. Outbound Order (`admin`, `picker`, `packer`)

| Method | Path | Name | Role Wajib |
| :--- | :--- | :--- | :--- |
| `GET` / `POST` | `/outbound`, `/outbound/create`, `/outbound` | `outbound.index`, `create`, `store` | `admin`, `picker`, `packer` |
| `GET` | `/outbound/{order}` | `outbound.show` | `admin`, `picker`, `packer` |
| `POST` / `DELETE` | `/outbound/{order}/items`, `.../items/{item}` | `outbound.items.store`, `destroy` | `admin`, `picker`, `packer` |
| `POST` | `/outbound/{order}/reserve` | `outbound.reserve` | `admin`, `picker`, `packer` |
| `POST` | `/outbound/{order}/cancel` | `outbound.cancel` | `admin`, `picker`, `packer` |
| `POST` | `/outbound/{order}/start-picking` | `outbound.start_picking` | `admin`, `picker` |
| `POST` | `/outbound/{order}/complete-picking` | `outbound.complete_picking` | `admin`, `picker` |
| `POST` | `/outbound/{order}/complete-packing` | `outbound.complete_packing` | `admin`, `packer` |

### G. Kurir & Shipping (`admin`, `shipping`)

| Method | Path | Name | Keterangan |
| :--- | :--- | :--- | :--- |
| Resource | `/couriers*` (+ `restore`, `force`) | `couriers.*` | CRUD & Soft Delete Kurir Ekspedisi |
| `GET` / `POST` | `/shipping`, `/shipping/create`, `/shipping` | `shipping.index`, `create`, `store` | Daftar & buat pengiriman dari order `READY_TO_SHIP` |
| `GET` / `PUT` | `/shipping/{shipment}`, `/shipping/{shipment}` | `shipping.show`, `shipping.update` | Detail resi, modal cetak Label/Surat Jalan, & edit penerima/tracking |
| `POST` | `/shipping/{shipment}/dispatch` | `shipping.dispatch` | Serah-terima kurir atomik (`FulfillReserved` + `MarkShipped`) |
| `POST` | `/shipping/{shipment}/deliver` | `shipping.deliver` | Konfirmasi paket sampai ke penerima (`DELIVERED`) |
| `POST` | `/shipping/{shipment}/cancel` | `shipping.cancel` | Batalkan resi yang masih `PENDING` |
| `GET` | `/shipping/{shipment}/pod` | `shipping.pod.show` | Preview bukti kirim (Proof of Delivery / POD) |
| `POST` | `/shipping/{shipment}/pod` | `shipping.pod.store` | Upload bukti kirim POD (multipart maks 5 MB) |
| `DELETE` | `/shipping/{shipment}/pod` | `shipping.pod.destroy` | Hapus bukti kirim POD |

---

## 2. Internal Authenticated Scanner APIs (`/api/*`)

Keempat endpoint JSON di bawah berada dalam grup session web terautentikasi + throttle `120/menit` (`api-scan`). Permintaan mutasi (`POST`) **wajib** menyertakan session cookie login, `Accept: application/json`, dan header `X-CSRF-TOKEN`.

| Method | Endpoint | Role | Kegunaan |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/barcodes/lookup?code=...` | Semua user login | Cari produk, barcode aktif, dan nilai `pack_qty` |
| `POST` | `/api/inbound/{receipt}/scan` | `admin`, `inbound` | Catat scan penerimaan (`received_qty += pack_qty × multiplier`) |
| `POST` | `/api/outbound/{order}/scan-pick` | `admin`, `picker` | Catat scan picking (auto-transisi `RESERVED -> PICKING`) |
| `POST` | `/api/outbound/{order}/scan-pack` | `admin`, `packer` | Catat scan packing (validasi tidak melebihi `picked_qty`) |

### Contoh Request & Response Scanner

**Request `POST /api/outbound/{order}/scan-pick`:**

```json
{
  "code": "8991001001001",
  "multiplier": 1,
  "scan_id": "a6f7f1a4-7b1b-42de-9c31-91f8c30a1e11"
}
```

> Catatan: Field `code` otomatis di-uppercase oleh tag `transform:"uppercase"`, `multiplier` minimal `1` (jika tidak dikirim/`0` dianggap `1`), dan `scan_id` dipakai sebagai kunci idempotensi anti double-scan.

**Kemungkinan Kode Status HTTP:**
- `200 OK` — Mengembalikan object `ScanResult` (detail `scan`, `match` barcode, dan flag `duplicate: true/false`).
- `403 Forbidden` — Role tidak sesuai RBAC atau diblokir WAF.
- `404 Not Found` — Barcode tidak terdaftar pada produk aktif atau dokumen tidak ditemukan.
- `409 Conflict` — Status dokumen tidak valid untuk tahap scan ini atau terjadi `version` conflict.
- `422 Unprocessable Entity` — Validasi input gagal, produk tidak ada dalam daftar item order, atau jumlah scan melebihi batas (`over-pick` / `over-pack`).

---

## 3. Siklus Status Dokumen (State Machine)

### A. Inbound GRN (`modules/inbound`)

```mermaid
stateDiagram-v2
    [*] --> DRAFT: Buat GRN
    DRAFT --> COMPLETED: CompleteReceipt (+on_hand & ledger IN)
    DRAFT --> CANCELLED: CancelReceipt
    COMPLETED --> [*]
    CANCELLED --> [*]
```

### B. Outbound Order (`modules/outbound`)

```mermaid
stateDiagram-v2
    [*] --> DRAFT: Buat Order & Isi Item
    DRAFT --> RESERVED: ReserveOrder (+reserved)
    RESERVED --> PICKING: StartPicking / ScanPick pertama
    PICKING --> PACKING: CompletePicking
    PACKING --> READY_TO_SHIP: CompletePacking
    READY_TO_SHIP --> SHIPPED: Shipping Dispatch (-on_hand, -reserved)
    DRAFT --> CANCELLED: CancelOrder
    RESERVED --> CANCELLED: CancelOrder (Release reserved)
    PICKING --> CANCELLED: CancelOrder (Release reserved)
    PACKING --> CANCELLED: CancelOrder (Release reserved)
    SHIPPED --> [*]
    CANCELLED --> [*]
```

### C. Shipment (`modules/shipping`)

```mermaid
stateDiagram-v2
    [*] --> PENDING: Buat Resi (Order READY_TO_SHIP)
    PENDING --> DISPATCHED: DispatchShipment (FulfillReserved + MarkShipped)
    DISPATCHED --> DELIVERED: MarkDelivered
    PENDING --> CANCELLED: CancelShipment
    DELIVERED --> [*]
    CANCELLED --> [*]
```
