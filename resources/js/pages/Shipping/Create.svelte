<script>
    import { Link, useForm } from '@inertiajs/svelte';
    import Layout from '../../components/Layout.svelte';

    let { readyOrders = [], couriers = [], selectedOrderId = '' } = $props();

    const form = useForm(() => {
        const matched = readyOrders.find((o) => String(o.id) === String(selectedOrderId));
        const defaultOrder = matched ?? readyOrders[0];
        return {
            shipment_number: '',
            outbound_order_id: defaultOrder ? String(defaultOrder.id) : '',
            courier_id: couriers[0] ? String(couriers[0].id) : '',
            tracking_number: '',
            weight_grams: 1000,
            colli_count: 1,
            note: '',
        };
    });

    function submit(event) {
        event.preventDefault();
        form
            .transform((data) => ({
                ...data,
                outbound_order_id: Number(data.outbound_order_id),
                courier_id: Number(data.courier_id),
                weight_grams: Number(data.weight_grams) || 0,
                colli_count: Math.max(1, Number(data.colli_count) || 1),
            }))
            .post('/shipping');
    }
</script>

<Layout title="Buat Pengiriman" subtitle="Pilih order siap kirim, kurir, nomor resi &amp; berat paket">
    <nav aria-label="breadcrumb" class="mb-3">
        <ol class="breadcrumb small mb-0">
            <li class="breadcrumb-item"><Link href="/shipping" class="text-decoration-none">Shipping</Link></li>
            <li class="breadcrumb-item active" aria-current="page">Buat Pengiriman</li>
        </ol>
    </nav>

    <div class="row justify-content-center">
        <div class="col-lg-7">
            <div class="v-card p-4">
                <h1 class="h5 fw-bold mb-1">Buat Dokumen Pengiriman Baru</h1>
                <p class="text-secondary small mb-4">
                    Hanya order dengan status <code>READY_TO_SHIP</code> yang tersedia untuk dibuatkan surat jalan &amp; resi.
                </p>

                {#if readyOrders.length === 0}
                    <div class="v-card-muted p-4 text-center">
                        <i class="fa-solid fa-dolly fa-2x text-secondary mb-2" aria-hidden="true"></i>
                        <div class="fw-semibold mb-1">Belum ada order siap kirim</div>
                        <p class="small text-secondary mb-3">Selesaikan proses picking &amp; packing di menu Outbound terlebih dahulu.</p>
                        <Link href="/outbound" class="btn btn-obsidian btn-sm px-3">Buka Menu Outbound</Link>
                    </div>
                {:else}
                    <form onsubmit={submit} novalidate>
                        <div class="row g-3">
                            <div class="col-12">
                                <label for="shp-order" class="form-label small fw-semibold">Order Siap Kirim</label>
                                <select
                                    id="shp-order"
                                    class="form-select"
                                    class:is-invalid={form.errors.outbound_order_id}
                                    bind:value={form.outbound_order_id}
                                    required
                                >
                                    {#each readyOrders as ord (ord.id)}
                                        <option value={String(ord.id)}>
                                            {ord.order_number} — {ord.customer_name} ({ord.total_units} unit)
                                        </option>
                                    {/each}
                                </select>
                                {#if form.errors.outbound_order_id}<div class="invalid-feedback">{form.errors.outbound_order_id}</div>{/if}
                            </div>

                            <div class="col-md-6">
                                <label for="shp-courier" class="form-label small fw-semibold">Kurir Ekspedisi</label>
                                <select
                                    id="shp-courier"
                                    class="form-select"
                                    class:is-invalid={form.errors.courier_id}
                                    bind:value={form.courier_id}
                                    required
                                >
                                    {#each couriers as cur (cur.id)}
                                        <option value={String(cur.id)}>
                                            {cur.code} — {cur.name}
                                        </option>
                                    {/each}
                                </select>
                                {#if form.errors.courier_id}<div class="invalid-feedback">{form.errors.courier_id}</div>{/if}
                            </div>

                            <div class="col-md-6">
                                <label for="shp-tracking" class="form-label small fw-semibold">
                                    No. Resi / AWB <span class="text-secondary fw-normal">(opsional, bisa diisi saat dispatch)</span>
                                </label>
                                <input
                                    id="shp-tracking"
                                    type="text"
                                    class="form-control font-monospace"
                                    class:is-invalid={form.errors.tracking_number}
                                    placeholder="Otomatis AWB-... saat dispatch jika kosong"
                                    bind:value={form.tracking_number}
                                />
                                {#if form.errors.tracking_number}<div class="invalid-feedback">{form.errors.tracking_number}</div>{/if}
                            </div>

                            <div class="col-md-6">
                                <label for="shp-weight" class="form-label small fw-semibold">Berat Total (gram)</label>
                                <input
                                    id="shp-weight"
                                    type="number"
                                    min="0"
                                    class="form-control tabular-nums"
                                    class:is-invalid={form.errors.weight_grams}
                                    bind:value={form.weight_grams}
                                />
                                {#if form.errors.weight_grams}<div class="invalid-feedback">{form.errors.weight_grams}</div>{/if}
                            </div>

                            <div class="col-md-6">
                                <label for="shp-colli" class="form-label small fw-semibold">Jumlah Koli / Paket</label>
                                <input
                                    id="shp-colli"
                                    type="number"
                                    min="1"
                                    class="form-control tabular-nums"
                                    class:is-invalid={form.errors.colli_count}
                                    bind:value={form.colli_count}
                                />
                                {#if form.errors.colli_count}<div class="invalid-feedback">{form.errors.colli_count}</div>{/if}
                            </div>

                            <div class="col-12">
                                <label for="shp-note" class="form-label small fw-semibold">Catatan Pengiriman <span class="text-secondary fw-normal">(opsional)</span></label>
                                <input
                                    id="shp-note"
                                    type="text"
                                    class="form-control"
                                    class:is-invalid={form.errors.note}
                                    placeholder="mis. Packing kayu / fragile"
                                    bind:value={form.note}
                                    maxlength="255"
                                />
                                {#if form.errors.note}<div class="invalid-feedback">{form.errors.note}</div>{/if}
                            </div>
                        </div>

                        <div class="d-flex justify-content-end gap-2 mt-4 pt-3 border-top" style="border-color: var(--v-border) !important;">
                            <Link href="/shipping" class="btn btn-ghost">Batal</Link>
                            <button type="submit" class="btn btn-obsidian px-4" disabled={form.processing}>
                                <i class="fa-solid {form.processing ? 'fa-spinner fa-spin' : 'fa-arrow-right'} me-1" aria-hidden="true"></i>
                                Buat Pengiriman
                            </button>
                        </div>
                    </form>
                {/if}
            </div>
        </div>
    </div>
</Layout>
