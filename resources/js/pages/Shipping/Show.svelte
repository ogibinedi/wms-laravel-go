<script>
    import { Link, router, useForm } from '@inertiajs/svelte';
    import BarcodeSvg from '../../components/BarcodeSvg.svelte';
    import ConfirmModal from '../../components/ConfirmModal.svelte';
    import Layout from '../../components/Layout.svelte';
    import ShippingPrintModal from '../../components/ShippingPrintModal.svelte';
    import { dateTime } from '../../lib/format.js';

    let { shipment, couriers = [] } = $props();

    const isPending = $derived(shipment.status === 'PENDING');
    const isDispatched = $derived(shipment.status === 'DISPATCHED');
    const isDelivered = $derived(shipment.status === 'DELIVERED');
    const isCancelled = $derived(shipment.status === 'CANCELLED');

    const items = $derived(shipment.order?.items ?? []);
    const totalUnits = $derived(items.reduce((sum, it) => sum + (it.ordered_qty ?? 0), 0));
    const barcodeValue = $derived(shipment.tracking_number || shipment.shipment_number);

    let printMode = $state(null);
    let cancelOpen = $state(false);
    let cancelling = $state(false);
    let delivering = $state(false);
    let deletingPod = $state(false);
    let podInput = $state(null);

    const podForm = useForm(() => ({
        photo: null,
    }));

    function submitPod(event) {
        event.preventDefault();
        podForm.post(`/shipping/${shipment.id}/pod`, {
            forceFormData: true,
            preserveScroll: true,
            onSuccess: () => {
                podForm.reset();
                if (podInput) podInput.value = '';
            },
        });
    }

    function removePod() {
        deletingPod = true;
        router.delete(`/shipping/${shipment.id}/pod`, {
            preserveScroll: true,
            onFinish: () => (deletingPod = false),
        });
    }

    const statusMeta = {
        PENDING: { cls: 'v-pill-warning', label: 'Siap Serah-Terima' },
        DISPATCHED: { cls: 'v-pill-info', label: 'Dalam Pengiriman' },
        DELIVERED: { cls: 'v-pill-success', label: 'Diterima' },
        CANCELLED: { cls: 'v-pill-danger', label: 'Dibatalkan' },
    };

    const steps = [
        { key: 'PENDING', label: 'Pending / Siap Kurir' },
        { key: 'DISPATCHED', label: 'Dispatched & Potong Stok' },
        { key: 'DELIVERED', label: 'Diterima Pelanggan' },
    ];
    const currentStepIdx = $derived(steps.findIndex((s) => s.key === shipment.status));

    const editForm = useForm(() => ({
        version: shipment.version,
        courier_id: String(shipment.courier_id),
        tracking_number: shipment.tracking_number ?? '',
        weight_grams: shipment.weight_grams ?? 0,
        colli_count: shipment.colli_count ?? 1,
        note: shipment.note ?? '',
    }));

    const dispatchForm = useForm(() => ({
        version: shipment.version,
        tracking_number: shipment.tracking_number ?? '',
        handed_over_to: shipment.handed_over_to ?? '',
    }));

    function submitEdit(event) {
        event.preventDefault();
        editForm
            .transform((data) => ({
                ...data,
                version: shipment.version,
                courier_id: Number(data.courier_id),
                weight_grams: Number(data.weight_grams) || 0,
                colli_count: Math.max(1, Number(data.colli_count) || 1),
            }))
            .put(`/shipping/${shipment.id}`, { preserveScroll: true });
    }

    function submitDispatch(event) {
        event.preventDefault();
        dispatchForm
            .transform((data) => ({
                ...data,
                version: shipment.version,
            }))
            .post(`/shipping/${shipment.id}/dispatch`, { preserveScroll: true });
    }

    function markDelivered() {
        delivering = true;
        router.post(
            `/shipping/${shipment.id}/deliver`,
            { version: shipment.version },
            {
                preserveScroll: true,
                onFinish: () => (delivering = false),
            },
        );
    }

    function confirmCancel() {
        cancelling = true;
        router.post(
            `/shipping/${shipment.id}/cancel`,
            { version: shipment.version },
            {
                preserveScroll: true,
                onFinish: () => {
                    cancelling = false;
                    cancelOpen = false;
                },
            },
        );
    }
</script>

<Layout title={shipment.shipment_number} subtitle="Detail pengiriman, cetak resi/surat jalan &amp; serah-terima kurir">
    <nav aria-label="breadcrumb" class="mb-3">
        <ol class="breadcrumb small mb-0">
            <li class="breadcrumb-item"><Link href="/shipping" class="text-decoration-none">Shipping</Link></li>
            <li class="breadcrumb-item active" aria-current="page">{shipment.shipment_number}</li>
        </ol>
    </nav>

    <!-- Header & Stepper -->
    <div class="v-card p-4 mb-3">
        <div class="d-flex flex-wrap align-items-start justify-content-between gap-3 mb-3">
            <div>
                <div class="d-flex flex-wrap align-items-center gap-2 mb-1">
                    <h1 class="h4 fw-bold font-monospace mb-0">{shipment.shipment_number}</h1>
                    <span class="v-pill {statusMeta[shipment.status]?.cls ?? 'v-pill-neutral'}">
                        {statusMeta[shipment.status]?.label ?? shipment.status}
                    </span>
                    <span class="v-pill v-pill-neutral tabular-nums">v{shipment.version}</span>
                </div>
                <div class="small text-secondary">
                    Order:
                    <Link href="/outbound/{shipment.outbound_order_id}" class="font-monospace fw-semibold text-dark text-decoration-none">
                        {shipment.order?.order_number ?? `#${shipment.outbound_order_id}`}
                    </Link>
                    · Penerima: <strong class="text-dark">{shipment.order?.customer_name ?? '-'}</strong>
                </div>
                {#if shipment.order?.shipping_address}
                    <div class="small text-secondary mt-1">
                        <i class="fa-solid fa-location-dot me-1" aria-hidden="true"></i>{shipment.order.shipping_address}
                    </div>
                {/if}
                <div class="d-flex flex-wrap gap-3 small text-secondary mt-2">
                    <span><i class="fa-solid fa-shipping-fast me-1" aria-hidden="true"></i>Kurir: <strong class="text-dark">{shipment.courier?.name ?? '-'}</strong></span>
                    <span><i class="fa-solid fa-weight-hanging me-1" aria-hidden="true"></i>{(shipment.weight_grams ?? 0).toLocaleString('id-ID')} gr · {shipment.colli_count ?? 1} koli</span>
                    {#if shipment.dispatched_at}
                        <span><i class="fa-solid fa-truck-fast me-1" aria-hidden="true"></i>Diserahkan: {dateTime(shipment.dispatched_at)}</span>
                    {/if}
                    {#if shipment.delivered_at}
                        <span><i class="fa-solid fa-circle-check text-success me-1" aria-hidden="true"></i>Diterima: {dateTime(shipment.delivered_at)}</span>
                    {/if}
                </div>
            </div>

            <div class="d-flex flex-wrap gap-2">
                <button type="button" class="btn btn-ghost btn-sm px-3" onclick={() => (printMode = 'label')}>
                    <i class="fa-solid fa-tag me-1" aria-hidden="true"></i>Cetak Label Paket
                </button>
                <button type="button" class="btn btn-ghost btn-sm px-3" onclick={() => (printMode = 'waybill')}>
                    <i class="fa-solid fa-file-invoice me-1" aria-hidden="true"></i>Cetak Surat Jalan
                </button>
                {#if isPending}
                    <button type="button" class="btn btn-outline-danger btn-sm px-3" onclick={() => (cancelOpen = true)}>
                        <i class="fa-solid fa-ban me-1" aria-hidden="true"></i>Batalkan
                    </button>
                {:else if isDispatched}
                    <button type="button" class="btn btn-lime btn-sm px-3" disabled={delivering} onclick={markDelivered}>
                        <i class="fa-solid {delivering ? 'fa-spinner fa-spin' : 'fa-check-double'} me-1" aria-hidden="true"></i>
                        Tandai Diterima (Delivered)
                    </button>
                {/if}
            </div>
        </div>

        {#if !isCancelled}
            <div class="d-flex flex-wrap align-items-center gap-2 pt-3 border-top" style="border-color: var(--v-border) !important;">
                {#each steps as step, i (step.key)}
                    {@const done = currentStepIdx > i || isDelivered}
                    {@const active = currentStepIdx === i}
                    <div class="d-flex align-items-center gap-2">
                        <span
                            class="v-pill"
                            style={active
                                ? 'background: #111315; color: #C8EE44;'
                                : done
                                  ? 'background: var(--v-emerald-soft); color: var(--v-emerald-ink);'
                                  : 'background: #EFF1F5; color: #6b7280;'}
                        >
                            {#if done && !active}
                                <i class="fa-solid fa-check" aria-hidden="true"></i>
                            {:else}
                                <span>{i + 1}.</span>
                            {/if}
                            {step.label}
                        </span>
                        {#if i < steps.length - 1}
                            <i class="fa-solid fa-chevron-right text-secondary" style="font-size: 0.65rem;" aria-hidden="true"></i>
                        {/if}
                    </div>
                {/each}
            </div>
        {/if}
    </div>

    <div class="row g-3">
        <!-- Left Column: Dispatch / Edit / Items -->
        <div class="col-12 col-xl-8">
            {#if isPending}
                <!-- Handover & Deduct Stock Card -->
                <div class="v-card overflow-hidden mb-3" style="border-color: #111315;">
                    <div class="p-3 d-flex align-items-center justify-content-between text-white" style="background: #111315;">
                        <div class="d-flex align-items-center gap-2">
                            <span class="badge rounded-pill" style="background: #C8EE44; color: #111315;">SERAH-TERIMA KURIR</span>
                            <span class="small fw-semibold">Proses ini akan menandai order SHIPPED dan memotong stok fisik gudang</span>
                        </div>
                    </div>
                    <div class="p-3">
                        <form class="row g-2 align-items-end" onsubmit={submitDispatch}>
                            <div class="col-12 col-md-5">
                                <label for="dsp-tracking" class="form-label small fw-semibold mb-1">
                                    No. Resi Final <span class="text-secondary fw-normal">(kosongkan = otomatis)</span>
                                </label>
                                <input
                                    id="dsp-tracking"
                                    type="text"
                                    class="form-control font-monospace"
                                    class:is-invalid={dispatchForm.errors.tracking_number}
                                    placeholder="AWB-... atau scan resi kurir"
                                    bind:value={dispatchForm.tracking_number}
                                />
                                {#if dispatchForm.errors.tracking_number}<div class="invalid-feedback">{dispatchForm.errors.tracking_number}</div>{/if}
                            </div>
                            <div class="col-12 col-md-4">
                                <label for="dsp-driver" class="form-label small fw-semibold mb-1">Nama Petugas / Supir Kurir</label>
                                <input
                                    id="dsp-driver"
                                    type="text"
                                    class="form-control"
                                    placeholder="mis. Budi (Kurir JNE)"
                                    bind:value={dispatchForm.handed_over_to}
                                />
                            </div>
                            <div class="col-12 col-md-3">
                                <button type="submit" class="btn btn-lime w-100 fw-bold" disabled={dispatchForm.processing}>
                                    <i class="fa-solid {dispatchForm.processing ? 'fa-spinner fa-spin' : 'fa-truck-fast'} me-1" aria-hidden="true"></i>
                                    Serahkan &amp; Potong Stok
                                </button>
                            </div>
                        </form>
                    </div>
                </div>

                <!-- Edit Pending Shipment Metadata -->
                <div class="v-card p-3 mb-3">
                    <h2 class="h6 fw-bold mb-3">Perbarui Detail Resi / Ekspedisi</h2>
                    <form class="row g-2 align-items-end" onsubmit={submitEdit}>
                        <div class="col-6 col-md-3">
                            <label for="edt-courier" class="form-label small fw-semibold mb-1">Kurir</label>
                            <select id="edt-courier" class="form-select form-select-sm" bind:value={editForm.courier_id}>
                                {#each couriers as cur (cur.id)}
                                    <option value={String(cur.id)}>{cur.code} — {cur.name}</option>
                                {/each}
                            </select>
                        </div>
                        <div class="col-6 col-md-3">
                            <label for="edt-tracking" class="form-label small fw-semibold mb-1">No. Resi</label>
                            <input
                                id="edt-tracking"
                                type="text"
                                class="form-control form-control-sm font-monospace"
                                class:is-invalid={editForm.errors.tracking_number}
                                bind:value={editForm.tracking_number}
                            />
                        </div>
                        <div class="col-4 col-md-2">
                            <label for="edt-weight" class="form-label small fw-semibold mb-1">Berat (gr)</label>
                            <input id="edt-weight" type="number" min="0" class="form-control form-control-sm tabular-nums" bind:value={editForm.weight_grams} />
                        </div>
                        <div class="col-4 col-md-2">
                            <label for="edt-colli" class="form-label small fw-semibold mb-1">Koli</label>
                            <input id="edt-colli" type="number" min="1" class="form-control form-control-sm tabular-nums" bind:value={editForm.colli_count} />
                        </div>
                        <div class="col-4 col-md-2">
                            <button type="submit" class="btn btn-obsidian btn-sm w-100" disabled={editForm.processing}>Simpan</button>
                        </div>
                    </form>
                </div>
            {/if}

            <!-- Order Items Included in Shipment -->
            <div class="v-card overflow-hidden">
                <div class="p-3 border-bottom d-flex justify-content-between align-items-center" style="border-color: var(--v-border) !important;">
                    <div>
                        <h2 class="h6 fw-bold mb-0">Isi Paket ({items.length} SKU · {totalUnits} unit)</h2>
                        <div class="text-secondary small">Item dari order {shipment.order?.order_number ?? '-'}</div>
                    </div>
                </div>
                <div class="table-responsive">
                    <table class="table table-hover mb-0">
                        <thead>
                            <tr>
                                <th class="ps-3">Produk</th>
                                <th>Rak Asal</th>
                                <th class="text-end pe-3">Qty Kirim</th>
                            </tr>
                        </thead>
                        <tbody>
                            {#each items as item (item.id)}
                                <tr>
                                    <td class="ps-3">
                                        <div class="fw-semibold text-dark">{item.product?.name ?? `Produk #${item.product_id}`}</div>
                                        <div class="small font-monospace text-secondary">{item.product?.sku ?? '-'}</div>
                                    </td>
                                    <td>
                                        <span class="badge font-monospace" style="background: #EFF1F5; color: #111315;">
                                            {item.location?.code ?? `#${item.location_id}`}
                                        </span>
                                    </td>
                                    <td class="text-end pe-3 fw-bold tabular-nums">{item.ordered_qty}</td>
                                </tr>
                            {/each}
                        </tbody>
                    </table>
                </div>
            </div>
        </div>

        <!-- Right Column: Resi Barcode Preview -->
        <div class="col-12 col-xl-4">
            <div class="v-card p-3">
                <h2 class="h6 fw-bold mb-2">Barcode Resi / Pengiriman</h2>
                <div class="v-card-muted p-3 text-center mb-3">
                    {#if barcodeValue}
                        <BarcodeSvg value={barcodeValue} height={54} fontSize={13} />
                    {/if}
                </div>
                <div class="small d-flex flex-column gap-1">
                    <div class="d-flex justify-content-between">
                        <span class="text-secondary">No. Shipment</span>
                        <span class="font-monospace fw-semibold">{shipment.shipment_number}</span>
                    </div>
                    <div class="d-flex justify-content-between">
                        <span class="text-secondary">No. Resi</span>
                        <span class="font-monospace fw-semibold">{shipment.tracking_number ?? '-'}</span>
                    </div>
                    <div class="d-flex justify-content-between">
                        <span class="text-secondary">Diserahkan Ke</span>
                        <span class="fw-semibold">{shipment.handed_over_to ?? '-'}</span>
                    </div>
                    {#if shipment.note}
                        <div class="pt-2 border-top mt-1 text-secondary" style="border-color: var(--v-border) !important;">
                            Catatan: {shipment.note}
                        </div>
                    {/if}
                </div>
            </div>

            <!-- Proof of Delivery (POD) Photo Card -->
            <div class="v-card p-3 mt-3">
                <div class="d-flex justify-content-between align-items-center mb-2">
                    <h2 class="h6 fw-bold mb-0">Bukti Pengiriman (POD)</h2>
                    {#if shipment.pod_image_path}
                        <span class="v-pill v-pill-success">Terlampir</span>
                    {:else}
                        <span class="v-pill v-pill-neutral">Kosong</span>
                    {/if}
                </div>

                {#if shipment.pod_image_path}
                    <a href={`/shipping/${shipment.id}/pod?v=${encodeURIComponent(shipment.updated_at || '')}`} target="_blank" rel="noopener" class="d-block mb-2">
                        <img
                            src={`/shipping/${shipment.id}/pod?v=${encodeURIComponent(shipment.updated_at || '')}`}
                            alt={`Bukti pengiriman ${shipment.shipment_number}`}
                            class="img-fluid rounded-2 w-100 border"
                            style="max-height: 220px; object-fit: cover;"
                        />
                    </a>
                {:else}
                    <div class="v-card-muted p-4 text-center text-secondary small mb-2">
                        <i class="fa-solid fa-camera fa-lg mb-1" aria-hidden="true"></i>
                        <div>Belum ada foto bukti serah-terima / POD.</div>
                    </div>
                {/if}

                {#if !isCancelled}
                    <form onsubmit={submitPod} class="d-flex flex-column gap-2 mt-2">
                        <input
                            bind:this={podInput}
                            type="file"
                            accept="image/png,image/jpeg,image/webp,image/gif"
                            class="form-control form-control-sm"
                            class:is-invalid={podForm.errors.photo}
                            onchange={(e) => {
                                podForm.photo = e.currentTarget.files?.[0] ?? null;
                                podForm.clearErrors('photo');
                            }}
                            aria-label="Pilih foto bukti pengiriman"
                        />
                        {#if podForm.errors.photo}
                            <div class="invalid-feedback d-block">{podForm.errors.photo}</div>
                        {/if}
                        <div class="d-flex gap-2">
                            <button type="submit" class="btn btn-obsidian btn-sm flex-grow-1" disabled={podForm.processing || !podForm.photo}>
                                <i class="fa-solid fa-upload me-1" aria-hidden="true"></i>
                                {podForm.processing ? 'Mengunggah...' : shipment.pod_image_path ? 'Ganti Foto POD' : 'Unggah Foto POD'}
                            </button>
                            {#if shipment.pod_image_path}
                                <button type="button" class="btn btn-outline-danger btn-sm" disabled={deletingPod} onclick={removePod} title="Hapus Foto POD">
                                    <i class="fa-solid fa-trash-can" aria-hidden="true"></i>
                                </button>
                            {/if}
                        </div>
                        <small class="text-secondary" style="font-size: 0.72rem;">JPG/PNG/WebP/GIF, maks 3 MB</small>
                    </form>
                {/if}
            </div>
        </div>
    </div>
</Layout>

<ShippingPrintModal open={Boolean(printMode)} mode={printMode || 'label'} {shipment} onclose={() => (printMode = null)} />

<ConfirmModal
    open={cancelOpen}
    title="Batalkan Dokumen Pengiriman?"
    confirmLabel="Ya, Batalkan"
    loadingLabel="Membatalkan..."
    loading={cancelling}
    onconfirm={confirmCancel}
    oncancel={() => (cancelOpen = false)}
>
    Pengiriman <strong>{shipment.shipment_number}</strong> akan dibatalkan. Order outbound akan tetap berstatus <strong>READY_TO_SHIP</strong>.
</ConfirmModal>
