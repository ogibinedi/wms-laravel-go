# Panduan Kontribusi — WMS Laravel Go

Terima kasih telah mempelajari atau ingin berkontribusi pada **WMS Laravel Go** (`https://github.com/ogibinedi/wms-laravel-go`), proyek open-source dari **Igoy Creative Lab.**. Repo ini terbuka bagi siapa saja—baik untuk perbaikan bug, penambahan fitur, maupun penyempurnaan dokumentasi belajar.

---

## 1. Alur Kontribusi (Fork → PR)

1. **Fork** repositori `ogibinedi/wms-laravel-go` ke akun GitHub Anda, lalu clone secara lokal:
   ```bash
   git clone git@github.com:<username-anda>/wms-laravel-go.git
   cd wms-laravel-go
   ```
2. Buat **branch** baru yang deskriptif dari `main`:
   ```bash
   git checkout -b feat/nama-fitur-singkat
   # atau
   git checkout -b fix/perbaikan-bug
   ```
3. Lakukan perubahan, tulis/perbarui test yang relevan, dan pastikan seluruh verifikasi di bawah lolos.
4. Commit perubahan Anda dan buka **Pull Request** ke branch `main` dengan deskripsi singkat mengenai perubahan dan hasil pengujiannya.

---

## 2. Aturan Arsitektur & Standar Kode

Agar kualitas repo tetap terjaga sebagai referensi belajar:

- **Jaga Batas Modular Monolith:** Modul di [`modules/`](./modules/) tidak boleh mengimpor `app/services`, `app/routes`, atau modul domain lain secara langsung. Gunakan **Port Interface** di `model.go` dan hubungkan adapter di [`services/services.go`](./services/services.go).
- **Migrasi Forward-Only:** Jangan mengubah migrasi lama yang sudah ada; tambahkan file migrasi baru di [`database/migrations/`](./database/migrations/) dan daftarkan di [`database/migrations/migrations.go`](./database/migrations/migrations.go).
- **Mutasi Stok Aman Concurrency:** Setiap perubahan `inventory_balances` harus berada di dalam `shared.Transactor` + row lock `FOR UPDATE`, serta menjaga lock ordering deterministik untuk mencegah deadlock.
- **Keamanan Frontend & Backend:**
  - Gunakan query builder / parameterized query (`go.laravel.com/model` / `db`) — jangan pernah menyusun SQL mentah dengan konkatenasi string input user.
  - Halaman Svelte 5 di [`resources/js/`](./resources/js/) ditulis dalam **JavaScript murni** (tanpa TypeScript) dan **dilarang** menggunakan `{@html}` pada data dinamis.
  - Request mutasi JSON manual dari frontend wajib mengirim header `X-CSRF-TOKEN` (lihat [`resources/js/lib/http.js`](./resources/js/lib/http.js)).
- **Komentar Kode Seperlunya:** Tulis kode Go yang ekspresif dan jelas; tambahkan komentar hanya untuk menjelaskan *mengapa* (bukan menarasikan apa yang sudah jelas terlihat di kode).

---

## 3. Checklist Verifikasi Sebelum Pull Request

Pastikan seluruh perintah berikut berjalan bersih tanpa error maupun warning:

```bash
# Format kode Go
gofmt -w .

# Static analysis Go
go vet ./...

# Jalankan seluruh unit test & HTTP/Inertia/concurrency feature test
go test -v ./modules/... ./tests/...

# Build ulang aset frontend Svelte 5 + Vite
npm run build
```

---

## Lisensi Kontribusi

Dengan mengirimkan Pull Request ke repositori ini, Anda setuju bahwa kontribusi Anda dilisensikan di bawah **MIT License** sebagaimana tercantum pada [`LICENSE.md`](./LICENSE.md) (**Copyright © 2026 Igoy Creative Lab.**).
