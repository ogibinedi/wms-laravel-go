# Security Hardening & Checklist Production

Dokumen ini menjelaskan lapisan pertahanan berlapis (*Defense-in-Depth*) yang diterapkan di `wms-laravel-go` serta batas tanggung jawab antara keamanan level aplikasi dan infrastruktur server sebelum aplikasi dipublikasikan ke internet.

---

## 1. Urutan Pipeline Middleware

Setiap request HTTP masuk melewati pipeline berurutan yang dirangkai di [`bootstrap/app.go`](../bootstrap/app.go) dan [`routes/web.go`](../routes/web.go):

```mermaid
flowchart TD
    REQ["HTTP Request Masuk"] --> H["1. HardenedHeaders (CSP, X-Frame-Options, nosniff, HSTS, Cache-Control)"]
    H --> BL["2. BodyLimit (1 MB JSON/Form, 5 MB Multipart Upload -> 413)"]
    BL --> WAF["3. IPBlockAndWAF (Cek blocked_ips + Deteksi SQLi, XSS, Traversal, Probe)"]
    WAF --> TH["4. ThrottlePerMinute Bertingkat (guest-auth, web-global, api-scan, api-public)"]
    TH --> AUTH["5. auth.Session & auth.Authenticate (Akun is_active = true, EncryptHistory)"]
    AUTH --> CSRF["6. CSRF Token Verification (Form Inertia & Header X-CSRF-TOKEN)"]
    CSRF --> RBAC["7. policies.RequireRoles (5 Peran + Log RBAC_DENIED)"]
    RBAC --> CTRL["Handler Modul"]
```

---

## 2. Autentikasi, RBAC 5 Peran & Audit Trail

### Autentikasi & Session
- Implementasi di [`models/user.go`](../models/user.go) dan [`modules/auth/`](../modules/auth/), dengan `models.User` mengimplementasikan `auth.Authenticatable` dan `auth.MustVerifyEmail` (Laravel for Go `v0.3.0`).
- Password di-hash menggunakan **bcrypt** (`BCRYPT_ROUNDS=12`).
- Provider `models.Users` memaksa syarat `is_active = true` baik saat login (`FindForLogin`) maupun saat membaca session aktif (`Find`), sehingga staf yang dinonaktifkan otomatis kehilangan akses pada request berikutnya.
- Inertia memakai `EncryptHistory: true` dan `inertia.ClearHistory` saat logout agar riwayat halaman sensitif tidak dapat dilihat lewat tombol *Back* browser setelah keluar.
- Login dibatasi `rate.PerMinute(5)` per kombinasi `email + IP`. Setiap kegagalan atau throttle tercatat sebagai strike keamanan.
- Manajemen staf (`/users`) hanya dapat diakses `admin` dan memiliki guard agar admin **tidak bisa menghapus/menonaktifkan dirinya sendiri** maupun **menurunkan/menonaktifkan admin aktif terakhir**.

### 5 Peran RBAC ([`policies/rbac.go`](../policies/rbac.go))
- `admin`: seluruh kemampuan aktif (`HasRole` selalu `true`).
- `inbound`: Katalog Produk & Barcode, Supplier, Inbound GRN, serta Inventori & Lokasi Rak.
- `picker`: Inventori & Lokasi Rak, pembuatan/reservasi/pembatalan Outbound Order, serta **Scan Picking**.
- `packer`: Inventori & Lokasi Rak, pengelolaan/reservasi/pembatalan Outbound Order, serta **Scan Packing**.
- `shipping`: Kurir Ekspedisi, pembuatan Resi, Dispatch (`FulfillReserved`), Deliver, dan cetak dokumen pengiriman.

### Audit Trail (`performed_by`)
Setiap dokumen maupun mutasi penting mencatat ID user aktif melalui `models.ActorID(ctx)` pada kolom `performed_by` di tabel `stock_movements`, `inbound_receipts`, `outbound_orders`, dan `shipments`. Nama pelaku ditampilkan di halaman Mutasi Stok dan timeline Dashboard.

---

## 3. Web Application Firewall (WAF), IP Block & Auto-Ban

Engine WAF berada di [`modules/security/waf.go`](../modules/security/waf.go) dan middleware [`modules/security/middleware.go`](../modules/security/middleware.go):

| Kategori Deteksi | Kode Event | Contoh Pola yang Diblokir (`403 Forbidden`) |
| :--- | :--- | :--- |
| **SQL Injection** | `WAF_SQLI` | `UNION SELECT`, `OR 1=1`, `; DROP TABLE`, `SLEEP()`, `BENCHMARK()`, `INFORMATION_SCHEMA`, `LOAD_FILE` |
| **Cross-Site Scripting** | `WAF_XSS` | `<script>`, `javascript:`, `onerror=`, `onload=`, `document.cookie`, `<iframe`, `<svg ... on*=` |
| **Path Traversal & Null Byte** | `WAF_TRAVERSAL` | `../`, `..\`, `%2e%2e/`, `..%2f`, `%00` / `\x00` |
| **Vulnerability Probe** | `WAF_PROBE` | `/.env`, `/.git`, `/.svn`, `/wp-admin`, `/wp-login`, `/phpmyadmin`, `/etc/passwd`, `/cgi-bin/` |

### Mekanisme Auto-Ban & Security Center (`/security`)
- **WAF Strikes:** **3 kali** pelanggaran WAF (`WAF_SQLI`, `WAF_XSS`, `WAF_TRAVERSAL`, `WAF_PROBE`) dari IP yang sama dalam jendela **10 menit** memicu auto-ban (`AUTO_BAN`) selama **30 menit** di tabel `blocked_ips`.
- **Login Brute-Force Strikes:** **8 kali** percobaan login gagal / throttled (`LOGIN_FAILED`, `LOGIN_THROTTLED`) dalam **10 menit** dari IP yang sama juga memicu auto-ban selama **30 menit**.
- Seluruh pelanggaran tersimpan di `security_events` dan dapat dipantau atau di-unblock secara manual oleh `admin` melalui halaman **Security Center** (`/security`).

---

## 4. Rate Limiting, Body Limit, XSS, CSRF & Headers

### Rate Limiting Bertingkat ([`routes/web.go`](../routes/web.go) & [`routes/api.go`](../routes/api.go))
- `guest-auth` (`/login`): `30` request/menit (+ limit khusus `5` percobaan/menit di `Handler.Login`).
- `web-global` (halaman web terautentikasi): `180` request/menit.
- `api-scan` (endpoint rapid scanner `/api/barcodes/lookup`, `/api/inbound/.../scan`, `/api/outbound/.../scan-pick`, `/api/outbound/.../scan-pack`): `120` request/menit.
- `api-public` (`/api/version`): `60` request/menit.

### Payload DoS (`BodyLimit`)
- Middleware global `security.BodyLimit{MaxBytes: 1 << 20, UploadMaxBytes: 5 << 20}` membatasi body request maksimal **1 MB** untuk payload biasa dan **5 MB** untuk multipart upload gambar (`http.MaxBytesReader` + cek `Content-Length`), mengembalikan `413 Payload Too Large` jika melebihi batas.

### Browser Security Headers (`HardenedHeaders`)
- `X-Frame-Options: DENY` & CSP `frame-ancestors 'none'` (anti-clickjacking).
- `X-Content-Type-Options: nosniff` (anti MIME-sniffing).
- `Content-Security-Policy`: pada mode non-local memakai `default-src 'self'; script-src 'self'; object-src 'none'; base-uri 'self'; form-action 'self'` (tanpa `unsafe-inline`/`unsafe-eval` pada script).
- `Cross-Origin-Opener-Policy: same-origin` & `Cross-Origin-Resource-Policy: same-origin`.
- `Referrer-Policy: strict-origin-when-cross-origin` & `Permissions-Policy: camera=(), microphone=(), geolocation=(), payment=(), usb=()`.
- `Cache-Control: no-store, no-cache, must-revalidate, private` untuk respons dinamis (selain `/build/*` dan `/favicon.ico`).
- `Strict-Transport-Security: max-age=31536000; includeSubDomains` aktif otomatis saat request melalui HTTPS / `X-Forwarded-Proto: https`.

### Zero `{@html}` & CSRF Terintegrasi
- Seluruh komponen Svelte 5 di `resources/js/` (termasuk `Pagination.svelte`) bebas dari `{@html}` untuk menghilangkan risiko DOM XSS dari data dinamis.
- Endpoint internal scanner `/api/*` diletakkan di dalam grup session `web` agar terlindungi autentikasi + CSRF token (`resources/js/lib/http.js` mengirim header `X-CSRF-TOKEN`).
- Pada Laravel for Go `v0.3.0`, mismatch/kedaluwarsa token CSRF mengembalikan `403 Forbidden` (`middleware.ErrCSRFTokenMismatch`) + header `X-CSRF-Error: token-mismatch`. Untuk request Inertia (`X-Inertia`), `Errors.Render` di [`bootstrap/app.go`](../bootstrap/app.go) me-redirect balik (`303`) dengan pesan flash `status`.

---

## 5. Checklist Deployment Production

Tidak ada aplikasi web yang aman hanya dari kode aplikasi tanpa konfigurasi infrastruktur yang tepat. Sebelum menayangkan ke internet publik, pastikan hal berikut:

- [ ] **HTTPS / TLS Wajib:** Jalankan di balik reverse proxy (Nginx atau Caddy) dengan sertifikat TLS aktif agar cookie session, CSRF token, password login, dan header HSTS terenkripsi.
- [ ] **Mitigasi DDoS Lapisan L3/L4:** Gunakan WAF/CDN di tepi jaringan (misalnya Cloudflare) serta firewall OS (`ufw`/`nftables`) karena serangan banjir paket UDP/SYN harus dijatuhkan sebelum mencapai proses Go.
- [ ] **Konfigurasi Trusted Proxy:** Jika berada di balik Cloudflare/Nginx, atur proxy tepercaya sesuai dokumentasi `go.laravel.com` agar `r.IP()` membaca IP asli klien dari header yang sah dan auto-ban tidak salah memblokir IP reverse proxy.
- [ ] **Environment Production:** Set `APP_ENV=production` dan `APP_DEBUG=false` pada `.env`, gunakan `APP_KEY` acak baru, serta password database MariaDB yang kuat.
- [ ] **Privilege & Backup Database:** Berikan hak SQL seminimal mungkin untuk user aplikasi MariaDB, aktifkan firewall agar port `3306` tidak terbuka ke publik, dan jadwalkan backup rutin.

---

## 6. Menjalankan Pengujian Keamanan

```bash
# Unit test auth & regex signature WAF
go test -v ./modules/auth/... ./modules/security/...

# Feature test RBAC, login rate-limit, audit trail, CSP, WAF, auto-ban, & body limit 413
go test -v ./tests/feature -run 'Auth|RBAC|Security|WAF|BodyLimit|Guests'
```
