# Concurrency, Anti-Deadlock & Ledger Stok

Salah satu tantangan tersulit di sistem gudang adalah **race condition**: dua pekerja memindai barang yang sama di rak yang sama pada milidetik yang sama, atau dua order memesan stok yang bersinggungan secara berlawanan. Dokumen ini membedah teknik yang dipakai `wms-laravel-go` untuk menjaga stok tetap akurat dan bebas deadlock.

---

## 1. Masalah Klasik: Lost Update (`SELECT` lalu `UPDATE`)

Jika kode membaca saldo terlebih dahulu lalu memperbaruinya tanpa kunci baris:

```text
Goroutine A: SELECT on_hand -> 10
Goroutine B: SELECT on_hand -> 10
Goroutine A: UPDATE on_hand = 10 + 5  (hasil: 15)
Goroutine B: UPDATE on_hand = 10 + 3  (hasil: 13 -> +5 dari A hilang!)
```

Di `wms-laravel-go`, seluruh mutasi stok berjalan di dalam **transaksi InnoDB + `SELECT ... FOR UPDATE`** pada baris `inventory_balances`.

---

## 2. Pola O(1) Balance + Append-Only Ledger

Stok dipisahkan menjadi dua tabel di [`modules/inventory/`](../modules/inventory/):

1. **`inventory_balances`** — Menyimpan saldo terkini per pasangan `(product_id, location_id)`:
   - `on_hand`: total fisik barang yang ada di rak.
   - `reserved`: stok yang sedang dikunci oleh order outbound aktif (`RESERVED`, `PICKING`, `PACKING`, `READY_TO_SHIP`).
   - `available = on_hand - reserved`: stok bebas yang masih boleh di-reserve order baru atau ditransfer.
   - Membaca stok di UI maupun dashboard cukup 1 query `O(1)` tanpa harus menjumlahkan jutaan baris riwayat.
2. **`stock_movements`** — Buku besar (*ledger*) **append-only** yang mencatat setiap mutasi (`IN`, `OUT`, `RESERVE`, `RELEASE`, `ADJUSTMENT`, `TRANSFER_OUT`, `TRANSFER_IN`) beserta `qty_delta`, `balance_after`, `reserved_after`, `reference_type`, `reference_id`, `idempotency_key`, dan `performed_by`.

> Setiap perubahan `inventory_balances` juga memperbarui kolom agregat `products.stock` (`SyncProductStock`) di dalam transaksi yang sama agar tampilan daftar produk selalu sinkron.

---

## 3. Row-Level Locking (`FOR UPDATE`)

Sebelum memodifikasi saldo pada pasangan `(product_id, location_id)`, service memastikan baris `inventory_balances` sudah ada (`EnsureRow`), lalu menguncinya dengan `LockOrCreate` (`LockForUpdate`):

- Transaksi lain yang menyentuh pasangan `(product_id, location_id)` yang sama **dipaksa menunggu** sampai transaksi pertama `COMMIT` atau `ROLLBACK`.
- Baris rak atau produk lain yang tidak bersinggungan tetap bisa diproses paralel tanpa saling memblokir.

---

## 4. Anti-Deadlock via Deterministic Lock Ordering

Deadlock terjadi ketika dua transaksi mengunci dua resource dalam **urutan terbalik**:

```text
Transaksi A: kunci Rak 1 -> tunggu Rak 2
Transaksi B: kunci Rak 2 -> tunggu Rak 1   ==> DEADLOCK!
```

Solusi yang diterapkan pada dua titik rawan deadlock di repo ini:

### A. Transfer Antar Rak (`inventory.Service.Transfer`)

Pada [`modules/inventory/service.go`](../modules/inventory/service.go), walaupun pengguna mengirim `FromLocationID = 9` dan `ToLocationID = 2`, service selalu mengurutkan kunci dari ID terkecil ke terbesar:

```go
firstID, secondID := in.FromLocationID, in.ToLocationID
if firstID > secondID {
    firstID, secondID = secondID, firstID
}
```

Semua transaksi transfer antara Rak 2 dan Rak 9 selalu mengunci `Rak 2` terlebih dahulu, baru `Rak 9`. Siklus tunggu (*circular wait*) tidak pernah terbentuk.

### B. Reservasi & Pembatalan Order (`outbound.Service.ReserveOrder` & `CancelOrder`)

Pada [`modules/outbound/service.go`](../modules/outbound/service.go), sebuah order bisa berisi banyak item di berbagai produk & rak. Sebelum memanggil `stock.Reserve` atau `stock.Release`, daftar item selalu diurutkan deterministik lewat `sortItemsDeterministic(items)` berdasarkan `(product_id ASC, location_id ASC, id ASC)`.

Hasilnya, walaupun Order A menambahkan SKU-2 lalu SKU-1, dan Order B menambahkan SKU-1 lalu SKU-2, keduanya tetap mengunci baris `inventory_balances` dengan urutan yang identik: `(SKU-1, ...)` lalu `(SKU-2, ...)`.

---

## 5. Retry Transaksi Terluar & Pentingnya `!db.InTransaction(ctx)`

Pada [`modules/shared/tx.go`](../modules/shared/tx.go), `DBTransactor.Transaction` menangani error konkurensi sementara MariaDB secara otomatis:

- `Error 1213`: InnoDB Deadlock found
- `Error 1205` / `3572`: Lock wait timeout
- `Error 1020`: Record has changed since last read (`innodb_snapshot_isolation=1` pada MariaDB 11.6+)

Perhatikan guard penting berikut di `DBTransactor`:

```go
if db.InTransaction(ctx) {
    return db.Transaction(ctx, fn)
}
```

**Mengapa harus cek `!db.InTransaction(ctx)`?**
Ketika modul `outbound` atau `shipping` sudah berada di dalam transaksi utama dan memanggil `inventory.Service.Reserve` atau `FulfillReserved`, panggilan `db.Transaction` di dalam transaksi aktif menggunakan **SQL `SAVEPOINT`**. Mengulang operasi hanya di level `SAVEPOINT` dapat membuat data parsial atau gagal membersihkan snapshot transaksi induk. Karena itu, loop retry dengan random jitter (`3–12 ms`) **hanya dijalankan pada transaksi terluar**, sehingga saat retry seluruh transaksi diulang bersih dari awal.

---

## 6. Optimistic Locking (`version`)

Untuk mencegah dua staf mengubah status dokumen yang sama secara bersamaan (misalnya Staf A klik *Complete GRN* saat Staf B klik *Cancel GRN* pada tampilan lama), tabel `inbound_receipts` dan `outbound_orders` menyimpan kolom `version`:

- Update status dilakukan dengan syarat `WHERE id = ? AND status = ? AND version = ?`.
- Jika baris yang terpengaruh `0` (`!ok`), service mengembalikan `ErrVersionConflict`, membatalkan transaksi, dan meminta pengguna memuat ulang halaman.

---

## 7. Idempotency (`idempotency_key` & `scan_id`)

Perangkat barcode scanner atau jaringan gudang yang tidak stabil sering mengirim request POST yang sama dua kali. Repo ini mencegah stok bertambah/berkurang ganda pada dua level:

1. **Level Scanner (`inbound_scans.scan_id` & `outbound_scans.scan_id`):**
   - Setiap klik/scan membawa UUID `scan_id`.
   - Jika `scan_id` sudah pernah tercatat, handler langsung mengembalikan hasil scan sebelumnya dengan penanda `duplicate: true` tanpa menambah qty atau menyentuh stok lagi.
2. **Level Ledger (`stock_movements.idempotency_key`):**
   - Mutasi inventori seperti reservasi item (`OUT-RES-<orderID>-ITEM-<itemID>`) atau pemotongan pengiriman (`SHP-OUT-<shipmentID>-ITEM-<itemID>`) memakai `idempotency_key` unik setelah mengunci baris `inventory_balances`.
   - Bila request yang sama datang bersamaan, goroutine kedua akan menemukan record `stock_movements` yang sudah dibuat goroutine pertama dan langsung mengembalikan hasil idempoten tanpa memotong stok dua kali.

---

## 8. Menjalankan 3 Stress Test Concurrency Nyata

Ketiga uji stres ini berjalan langsung ke **MariaDB** (bukan mock) untuk membuktikan desain di atas tahan uji di bawah beban tinggi:

```bash
# 1. 20 goroutine menjalankan Receive, Deduct, Adjust, Transfer, Reserve, Release, dan duplicate idempotency_key serentak
go test -v ./tests/feature -run TestInventory20ConcurrentGoroutinesOnMariaDB

# 2. 20 goroutine melakukan ReserveOrder saling berlawanan arah secara serentak tanpa deadlock
go test -v ./tests/feature -run TestOutbound20ConcurrentOppositeReservesNoDeadlock

# 3. 10 goroutine memanggil DispatchShipment pada shipment yang sama — stok hanya terpotong tepat 1 kali
go test -v ./tests/feature -run TestConcurrentDispatchSameShipmentDeductsStockExactlyOnce
```
