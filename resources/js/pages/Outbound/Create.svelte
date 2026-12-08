<script>
    import { Link, useForm } from '@inertiajs/svelte';
    import Layout from '../../components/Layout.svelte';

    const form = useForm(() => ({
        order_number: '',
        customer_name: '',
        customer_phone: '',
        shipping_address: '',
        note: '',
    }));

    function submit(event) {
        event.preventDefault();
        form.post('/outbound');
    }
</script>

<Layout title="Buat Order Outbound" subtitle="Buat dokumen penjualan keluar sebelum alokasi &amp; picking">
    <nav aria-label="breadcrumb" class="mb-3">
        <ol class="breadcrumb small mb-0">
            <li class="breadcrumb-item"><Link href="/outbound" class="text-decoration-none">Outbound</Link></li>
            <li class="breadcrumb-item active" aria-current="page">Buat Order</li>
        </ol>
    </nav>

    <div class="row justify-content-center">
        <div class="col-lg-7">
            <div class="v-card p-4">
                <h1 class="h5 fw-bold mb-1">Order Pengeluaran Barang Baru</h1>
                <p class="text-secondary small mb-4">Order dibuat sebagai DRAFT, lalu tambahkan item &amp; lakukan reservasi stok.</p>

                <form onsubmit={submit} novalidate>
                    <div class="row g-3">
                        <div class="col-12">
                            <label for="order_number" class="form-label small fw-semibold">
                                No. Order <span class="text-secondary fw-normal">(kosongkan untuk otomatis)</span>
                            </label>
                            <input
                                id="order_number"
                                type="text"
                                class="form-control"
                                class:is-invalid={form.errors.order_number}
                                placeholder="Otomatis OUT-YYYYMMDD-XXXXXX"
                                bind:value={form.order_number}
                            />
                            {#if form.errors.order_number}<div class="invalid-feedback">{form.errors.order_number}</div>{/if}
                        </div>

                        <div class="col-md-7">
                            <label for="customer_name" class="form-label small fw-semibold">Nama Pelanggan / Penerima</label>
                            <input
                                id="customer_name"
                                type="text"
                                class="form-control"
                                class:is-invalid={form.errors.customer_name}
                                placeholder="mis. Toko Berkah Jaya"
                                bind:value={form.customer_name}
                                required
                                maxlength="160"
                            />
                            {#if form.errors.customer_name}<div class="invalid-feedback">{form.errors.customer_name}</div>{/if}
                        </div>

                        <div class="col-md-5">
                            <label for="customer_phone" class="form-label small fw-semibold">
                                No. Telepon <span class="text-secondary fw-normal">(opsional)</span>
                            </label>
                            <input
                                id="customer_phone"
                                type="text"
                                class="form-control"
                                class:is-invalid={form.errors.customer_phone}
                                placeholder="0812..."
                                bind:value={form.customer_phone}
                                maxlength="32"
                            />
                            {#if form.errors.customer_phone}<div class="invalid-feedback">{form.errors.customer_phone}</div>{/if}
                        </div>

                        <div class="col-12">
                            <label for="shipping_address" class="form-label small fw-semibold">
                                Alamat Pengiriman <span class="text-secondary fw-normal">(opsional)</span>
                            </label>
                            <textarea
                                id="shipping_address"
                                rows="2"
                                class="form-control"
                                class:is-invalid={form.errors.shipping_address}
                                placeholder="Alamat lengkap tujuan pengiriman..."
                                bind:value={form.shipping_address}
                                maxlength="500"
                            ></textarea>
                            {#if form.errors.shipping_address}<div class="invalid-feedback">{form.errors.shipping_address}</div>{/if}
                        </div>

                        <div class="col-12">
                            <label for="note" class="form-label small fw-semibold">
                                Catatan Order <span class="text-secondary fw-normal">(opsional)</span>
                            </label>
                            <input
                                id="note"
                                type="text"
                                class="form-control"
                                class:is-invalid={form.errors.note}
                                placeholder="mis. Prioritas kirim hari ini / packing bubble wrap"
                                bind:value={form.note}
                                maxlength="255"
                            />
                            {#if form.errors.note}<div class="invalid-feedback">{form.errors.note}</div>{/if}
                        </div>
                    </div>

                    <div class="d-flex justify-content-end gap-2 mt-4 pt-3 border-top" style="border-color: var(--v-border) !important;">
                        <Link href="/outbound" class="btn btn-ghost">Batal</Link>
                        <button type="submit" class="btn btn-obsidian px-4" disabled={form.processing}>
                            <i class="fa-solid {form.processing ? 'fa-spinner fa-spin' : 'fa-arrow-right'} me-1" aria-hidden="true"></i>
                            Buat Order &amp; Tambah Item
                        </button>
                    </div>
                </form>
            </div>
        </div>
    </div>
</Layout>
