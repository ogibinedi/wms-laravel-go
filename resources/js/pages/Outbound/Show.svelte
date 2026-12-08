<script>
    import { Link, router, useForm } from '@inertiajs/svelte';
    import ConfirmModal from '../../components/ConfirmModal.svelte';
    import Layout from '../../components/Layout.svelte';
    import { dateTime } from '../../lib/format.js';
    import { csrfToken } from '../../lib/http.js';

    let {
        order,
        scans = [],
        products = [],
        locations = [],
        availableBalances = [],
    } = $props();

    const items = $derived(order.items ?? []);
    const isDraft = $derived(order.status === 'DRAFT');
    const isReserved = $derived(order.status === 'RESERVED');
    const isPicking = $derived(order.status === 'PICKING');
    const isPacking = $derived(order.status === 'PACKING');
    const isReadyToShip = $derived(order.status === 'READY_TO_SHIP');
    const isShipped = $derived(order.status === 'SHIPPED');
    const isCancelled = $derived(order.status === 'CANCELLED');
    const canCancel = $derived(isDraft || isReserved || isPicking || isPacking);
    const scanMode = $derived(
        isReserved || isPicking ? 'pick' : isPacking ? 'pack' : null,
    );

    const totalOrdered = $derived(items.reduce((s, x) => s + (x.ordered_qty ?? 0), 0));
    const totalPicked = $derived(items.reduce((s, x) => s + (x.picked_qty ?? 0), 0));
    const totalPacked = $derived(items.reduce((s, x) => s + (x.packed_qty ?? 0), 0));
    const allPicked = $derived(items.length > 0 && items.every((x) => x.picked_qty === x.ordered_qty));
    const allPacked = $derived(items.length > 0 && items.every((x) => x.packed_qty === x.ordered_qty));

    let scanCode = $state('');
    let scanMultiplier = $state(1);
    let scanning = $state(false);
    let soundEnabled = $state(true);
    let scanFeedback = $state(null);
    let scanInputEl = $state(null);
    let lastScanAt = 0;
    let lastScanRaw = '';

    let transitionBusy = $state(false);
    let cancelOpen = $state(false);
    let cancelling = $state(false);
    let deleteItemTarget = $state(null);
    let deletingItem = $state(false);
    let selectedBalanceKey = $state('');

    const statusMeta = {
        DRAFT: { cls: 'v-pill-neutral', label: 'Draft' },
        RESERVED: { cls: 'v-pill-info', label: 'Reserved' },
        PICKING: { cls: 'v-pill-warning', label: 'Picking' },
        PACKING: { cls: 'v-pill-warning', label: 'Packing' },
        READY_TO_SHIP: { cls: 'v-pill-lime', label: 'Siap Kirim' },
        SHIPPED: { cls: 'v-pill-success', label: 'Terkirim' },
        CANCELLED: { cls: 'v-pill-danger', label: 'Dibatalkan' },
    };

    const steps = [
        { key: 'DRAFT', label: 'Draft' },
        { key: 'RESERVED', label: 'Reserved' },
        { key: 'PICKING', label: 'Picking' },
        { key: 'PACKING', label: 'Packing' },
        { key: 'READY_TO_SHIP', label: 'Siap Kirim' },
        { key: 'SHIPPED', label: 'Terkirim' },
    ];
    const currentStepIdx = $derived(steps.findIndex((s) => s.key === order.status));

    const itemForm = useForm(() => {
        const firstBal = availableBalances[0];
        return {
            product_id: firstBal
                ? String(firstBal.product_id)
                : products[0]
                  ? String(products[0].id)
                  : '',
            location_id: firstBal
                ? String(firstBal.location_id)
                : locations[0]
                  ? String(locations[0].id)
                  : '',
            ordered_qty: 1,
        };
    });

    function selectAvailableBalance(event) {
        const val = event.target.value;
        selectedBalanceKey = val;
        if (!val) return;
        const [pId, lId] = val.split(':');
        itemForm.product_id = pId;
        itemForm.location_id = lId;
    }

    function submitItem(event) {
        event.preventDefault();
        itemForm
            .transform((data) => ({
                product_id: Number(data.product_id),
                location_id: Number(data.location_id),
                ordered_qty: Number(data.ordered_qty),
            }))
            .post(`/outbound/${order.id}/items`, {
                preserveScroll: true,
                onSuccess: () => {
                    itemForm.ordered_qty = 1;
                },
            });
    }

    function runTransition(actionPath) {
        if (transitionBusy) return;
        transitionBusy = true;
        router.post(
            `/outbound/${order.id}/${actionPath}`,
            { version: order.version },
            {
                preserveScroll: true,
                onFinish: () => {
                    transitionBusy = false;
                },
            },
        );
    }

    function confirmDeleteItem() {
        if (!deleteItemTarget) return;
        deletingItem = true;
        router.delete(`/outbound/${order.id}/items/${deleteItemTarget.id}`, {
            preserveScroll: true,
            onFinish: () => {
                deletingItem = false;
                deleteItemTarget = null;
            },
        });
    }

    function confirmCancel() {
        cancelling = true;
        router.post(
            `/outbound/${order.id}/cancel`,
            { version: order.version },
            {
                preserveScroll: true,
                onFinish: () => {
                    cancelling = false;
                    cancelOpen = false;
                },
            },
        );
    }

    function newScanId() {
        return typeof crypto !== 'undefined' && crypto.randomUUID
            ? crypto.randomUUID()
            : `${Date.now()}-${Math.random().toString(36).slice(2)}`;
    }

    function beep(ok) {
        if (!soundEnabled) return;
        try {
            if (navigator.vibrate) {
                navigator.vibrate(ok ? 35 : [80, 40, 80]);
            }
            const AudioCtx = window.AudioContext || window.webkitAudioContext;
            if (!AudioCtx) return;
            const ctx = new AudioCtx();
            const osc = ctx.createOscillator();
            const gain = ctx.createGain();
            osc.type = ok ? 'sine' : 'sawtooth';
            osc.frequency.value = ok ? 960 : 220;
            gain.gain.value = 0.08;
            osc.connect(gain);
            gain.connect(ctx.destination);
            osc.start();
            osc.stop(ctx.currentTime + (ok ? 0.09 : 0.22));
        } catch {
            // Audio feedback is best-effort.
        }
    }

    async function handleScan(event) {
        event.preventDefault();
        if (!scanMode) return;
        const code = scanCode.trim().toUpperCase();
        if (!code || scanning) return;

        const now = Date.now();
        if (code === lastScanRaw && now - lastScanAt < 300) {
            return;
        }
        lastScanRaw = code;
        lastScanAt = now;

        const endpoint =
            scanMode === 'pick'
                ? `/api/outbound/${order.id}/scan-pick`
                : `/api/outbound/${order.id}/scan-pack`;

        scanning = true;
        try {
            const res = await fetch(endpoint, {
                method: 'POST',
                headers: {
                    Accept: 'application/json',
                    'Content-Type': 'application/json',
                    'X-CSRF-TOKEN': csrfToken(),
                },
                body: JSON.stringify({
                    code,
                    multiplier: Math.max(1, Number(scanMultiplier) || 1),
                    scan_id: newScanId(),
                }),
            });
            const data = await res.json();
            if (!res.ok) {
                beep(false);
                scanFeedback = {
                    ok: false,
                    text: data?.message ?? data?.errors?.code?.[0] ?? 'Scan gagal diproses.',
                };
            } else {
                beep(true);
                scanCode = '';
                scanMultiplier = 1;
                const phaseLabel = scanMode === 'pick' ? 'Picked' : 'Packed';
                scanFeedback = {
                    ok: true,
                    text: `${phaseLabel} +${data.scan.qty_added} pcs · ${data.match.product_name} (${data.match.code})`,
                };
                router.reload({ only: ['order', 'scans'], preserveScroll: true });
            }
        } catch {
            beep(false);
            scanFeedback = { ok: false, text: 'Gagal menghubungi server.' };
        } finally {
            scanning = false;
            scanInputEl?.focus();
        }
    }

    $effect(() => {
        if (scanMode) {
            scanInputEl?.focus();
        }
    });
</script>

<Layout title={order.order_number} subtitle="Detail order outbound, reservasi anti-deadlock, picking &amp; packing">
    <nav aria-label="breadcrumb" class="mb-3">
        <ol class="breadcrumb small mb-0">
            <li class="breadcrumb-item"><Link href="/outbound" class="text-decoration-none">Outbound</Link></li>
            <li class="breadcrumb-item active" aria-current="page">{order.order_number}</li>
        </ol>
    </nav>

    <!-- Header Card & Stepper -->
    <div class="v-card p-4 mb-3">
        <div class="d-flex flex-wrap align-items-start justify-content-between gap-3 mb-3">
            <div>
                <div class="d-flex flex-wrap align-items-center gap-2 mb-1">
                    <h1 class="h4 fw-bold font-monospace mb-0">{order.order_number}</h1>
                    <span class="v-pill {statusMeta[order.status]?.cls ?? 'v-pill-neutral'}">
                        {statusMeta[order.status]?.label ?? order.status}
                    </span>
                    <span class="v-pill v-pill-neutral tabular-nums">v{order.version}</span>
                </div>
                <div class="small text-secondary">
                    Pelanggan: <strong class="text-dark">{order.customer_name}</strong>
                    {#if order.customer_phone} · {order.customer_phone}{/if}
                </div>
                {#if order.shipping_address}
                    <div class="small text-secondary mt-1">
                        <i class="fa-solid fa-location-dot me-1" aria-hidden="true"></i>{order.shipping_address}
                    </div>
                {/if}
                {#if order.note}
                    <div class="small text-secondary mt-1">Catatan: {order.note}</div>
                {/if}
                <div class="d-flex flex-wrap gap-3 small text-secondary mt-2">
                    {#if order.reserved_at}
                        <span><i class="fa-solid fa-lock me-1" aria-hidden="true"></i>Reserved: {dateTime(order.reserved_at)}</span>
                    {/if}
                    {#if order.picked_at}
                        <span><i class="fa-solid fa-dolly me-1" aria-hidden="true"></i>Picked: {dateTime(order.picked_at)}</span>
                    {/if}
                    {#if order.packed_at}
                        <span><i class="fa-solid fa-box-open me-1" aria-hidden="true"></i>Packed: {dateTime(order.packed_at)}</span>
                    {/if}
                </div>
            </div>

            <div class="d-flex flex-wrap gap-2">
                {#if canCancel}
                    <button
                        type="button"
                        class="btn btn-outline-danger btn-sm px-3"
                        disabled={transitionBusy}
                        onclick={() => (cancelOpen = true)}
                    >
                        <i class="fa-solid fa-ban me-1" aria-hidden="true"></i>Batalkan Order
                    </button>
                {/if}

                {#if isDraft}
                    <button
                        type="button"
                        class="btn btn-obsidian btn-sm px-3"
                        disabled={transitionBusy || items.length === 0}
                        onclick={() => runTransition('reserve')}
                    >
                        <i class="fa-solid fa-lock me-1" aria-hidden="true"></i>Reservasi Stok
                    </button>
                {:else if isReserved}
                    <button
                        type="button"
                        class="btn btn-lime btn-sm px-3"
                        disabled={transitionBusy}
                        onclick={() => runTransition('start-picking')}
                    >
                        <i class="fa-solid fa-play me-1" aria-hidden="true"></i>Mulai Picking
                    </button>
                {:else if isPicking}
                    <button
                        type="button"
                        class="btn btn-obsidian btn-sm px-3"
                        disabled={transitionBusy || !allPicked}
                        onclick={() => runTransition('complete-picking')}
                    >
                        <i class="fa-solid fa-check-double me-1" aria-hidden="true"></i>Selesaikan Picking
                    </button>
                {:else if isPacking}
                    <button
                        type="button"
                        class="btn btn-lime btn-sm px-3"
                        disabled={transitionBusy || !allPacked}
                        onclick={() => runTransition('complete-packing')}
                    >
                        <i class="fa-solid fa-box-check me-1" aria-hidden="true"></i>Selesaikan Packing
                    </button>
                {:else if isReadyToShip}
                    <Link href="/shipping/create?order_id={order.id}" class="btn btn-lime btn-sm px-3">
                        <i class="fa-solid fa-truck-fast me-1" aria-hidden="true"></i>Buat Pengiriman / Resi
                    </Link>
                {:else if isShipped}
                    <Link href="/shipping?search={order.order_number}" class="btn btn-ghost btn-sm px-3">
                        <i class="fa-solid fa-box-check me-1 text-success" aria-hidden="true"></i>Lihat Pengiriman
                    </Link>
                {/if}
            </div>
        </div>

        {#if !isCancelled}
            <div class="d-flex flex-wrap align-items-center gap-2 pt-3 border-top" style="border-color: var(--v-border) !important;">
                {#each steps as step, i (step.key)}
                    {@const done = currentStepIdx > i || isShipped}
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

    <!-- Rapid Barcode Scanner Panel for Picking or Packing -->
    {#if scanMode}
        <div class="v-card overflow-hidden mb-3" style="border-color: #111315;">
            <div class="p-3 d-flex flex-wrap align-items-center justify-content-between gap-2 text-white" style="background: #111315;">
                <div class="d-flex align-items-center gap-2">
                    <span class="badge rounded-pill" style="background: #C8EE44; color: #111315;">
                        {scanMode === 'pick' ? 'FASE PICKING' : 'FASE PACKING'}
                    </span>
                    <span class="fw-semibold small">
                        {scanMode === 'pick'
                            ? 'Scan barcode produk yang diambil dari rak penyimpanan'
                            : 'Scan ulang barcode untuk verifikasi isi paket sebelum siap kirim'}
                    </span>
                </div>
                <div class="form-check form-switch mb-0">
                    <input id="out-sound" type="checkbox" class="form-check-input" bind:checked={soundEnabled} />
                    <label for="out-sound" class="form-check-label small text-light">Beep</label>
                </div>
            </div>

            <div class="p-3">
                <form class="row g-2 align-items-end" onsubmit={handleScan}>
                    <div class="col-12 col-md">
                        <label for="out-scan-code" class="form-label small fw-semibold mb-1">Barcode (Satuan atau Dus)</label>
                        <input
                            id="out-scan-code"
                            type="text"
                            class="form-control form-control-lg font-monospace"
                            placeholder="Scan / ketik barcode lalu Enter..."
                            bind:this={scanInputEl}
                            bind:value={scanCode}
                            autocomplete="off"
                            disabled={scanning}
                        />
                    </div>
                    <div class="col-4 col-md-2">
                        <label for="out-scan-mult" class="form-label small fw-semibold mb-1">Multiplier</label>
                        <input
                            id="out-scan-mult"
                            type="number"
                            min="1"
                            class="form-control form-control-lg tabular-nums"
                            bind:value={scanMultiplier}
                            disabled={scanning}
                        />
                    </div>
                    <div class="col-8 col-md-auto">
                        <button type="submit" class="btn btn-lime btn-lg w-100 px-4" disabled={scanning || !scanCode.trim()}>
                            <i class="fa-solid {scanning ? 'fa-spinner fa-spin' : 'fa-barcode'} me-1" aria-hidden="true"></i>
                            {scanMode === 'pick' ? 'Scan Pick' : 'Scan Pack'}
                        </button>
                    </div>
                </form>

                {#if scanFeedback}
                    <div class="alert {scanFeedback.ok ? 'alert-success' : 'alert-danger'} py-2 px-3 mt-3 mb-0 small d-flex align-items-center" style="border-radius: 10px;">
                        <i class="fa-solid {scanFeedback.ok ? 'fa-circle-check' : 'fa-circle-exclamation'} me-2" aria-hidden="true"></i>
                        <span>{scanFeedback.text}</span>
                    </div>
                {/if}
            </div>
        </div>
    {/if}

    <!-- Add Item Form when DRAFT -->
    {#if isDraft}
        <div class="v-card p-3 mb-3">
            <h2 class="h6 fw-bold mb-3">Tambah / Ubah Item Pesanan</h2>

            {#if availableBalances.length > 0}
                <div class="mb-3">
                    <label for="quick-bal" class="form-label small fw-semibold text-secondary mb-1">
                        Pilih cepat dari stok tersedia di rak:
                    </label>
                    <select id="quick-bal" class="form-select form-select-sm" value={selectedBalanceKey} onchange={selectAvailableBalance}>
                        <option value="">-- Pilih stok rak tersedia --</option>
                        {#each availableBalances as bal (`${bal.product_id}:${bal.location_id}`)}
                            <option value={`${bal.product_id}:${bal.location_id}`}>
                                {bal.location_code} · {bal.sku} — {bal.product_name} (Tersedia: {bal.available} unit)
                            </option>
                        {/each}
                    </select>
                </div>
            {/if}

            <form class="row g-2 align-items-end" onsubmit={submitItem}>
                <div class="col-12 col-md-5">
                    <label for="out-item-product" class="form-label small fw-semibold mb-1">Produk</label>
                    <select id="out-item-product" class="form-select" class:is-invalid={itemForm.errors.product_id} bind:value={itemForm.product_id}>
                        {#each products as p (p.id)}
                            <option value={String(p.id)}>{p.sku} — {p.name}</option>
                        {/each}
                    </select>
                </div>
                <div class="col-6 col-md-4">
                    <label for="out-item-location" class="form-label small fw-semibold mb-1">Ambil dari Rak</label>
                    <select id="out-item-location" class="form-select" class:is-invalid={itemForm.errors.location_id} bind:value={itemForm.location_id}>
                        {#each locations as loc (loc.id)}
                            <option value={String(loc.id)}>{loc.code} — {loc.name}</option>
                        {/each}
                    </select>
                </div>
                <div class="col-6 col-md-2">
                    <label for="out-item-qty" class="form-label small fw-semibold mb-1">Qty Pesan</label>
                    <input
                        id="out-item-qty"
                        type="number"
                        min="1"
                        class="form-control tabular-nums"
                        class:is-invalid={itemForm.errors.ordered_qty}
                        bind:value={itemForm.ordered_qty}
                    />
                </div>
                <div class="col-12 col-md-1">
                    <button type="submit" class="btn btn-obsidian w-100" disabled={itemForm.processing} title="Simpan item">
                        <i class="fa-solid fa-plus" aria-hidden="true"></i>
                    </button>
                </div>
            </form>
        </div>
    {/if}

    <div class="row g-3">
        <!-- Items Table -->
        <div class="col-12 col-xl-8">
            <div class="v-card overflow-hidden">
                <div class="p-3 border-bottom d-flex flex-wrap align-items-center justify-content-between gap-2" style="border-color: var(--v-border) !important;">
                    <div>
                        <h2 class="h6 fw-bold mb-0">Daftar Item Order ({items.length} baris)</h2>
                        <div class="text-secondary small tabular-nums">
                            Dipesan: {totalOrdered} · Picked: {totalPicked} · Packed: {totalPacked}
                        </div>
                    </div>
                </div>

                {#if items.length === 0}
                    <div class="p-4 text-center text-secondary small">
                        Belum ada item pada order ini. Tambahkan produk dan lokasi rak di atas.
                    </div>
                {:else}
                    <div class="table-responsive">
                        <table class="table table-hover mb-0">
                            <thead>
                                <tr>
                                    <th class="ps-3">Produk</th>
                                    <th>Rak</th>
                                    <th class="text-end">Pesan</th>
                                    <th style="min-width: 120px;">Picking</th>
                                    <th style="min-width: 120px;">Packing</th>
                                    {#if isDraft}<th class="text-end pe-3">Aksi</th>{/if}
                                </tr>
                            </thead>
                            <tbody>
                                {#each items as item (item.id)}
                                    {@const pickPct = item.ordered_qty > 0 ? Math.min(100, Math.round((item.picked_qty / item.ordered_qty) * 100)) : 0}
                                    {@const packPct = item.ordered_qty > 0 ? Math.min(100, Math.round((item.packed_qty / item.ordered_qty) * 100)) : 0}
                                    <tr>
                                        <td class="ps-3">
                                            <div class="fw-semibold text-dark">{item.product?.name ?? `Produk #${item.product_id}`}</div>
                                            <div class="small text-secondary font-monospace">{item.product?.sku ?? '-'}</div>
                                        </td>
                                        <td>
                                            <span class="badge font-monospace" style="background: #EFF1F5; color: #111315;">
                                                {item.location?.code ?? `#${item.location_id}`}
                                            </span>
                                        </td>
                                        <td class="text-end fw-bold tabular-nums">{item.ordered_qty}</td>
                                        <td>
                                            <div class="d-flex justify-content-between small tabular-nums mb-1">
                                                <span>{item.picked_qty}/{item.ordered_qty}</span>
                                                <span class="text-secondary">{pickPct}%</span>
                                            </div>
                                            <div class="progress" style="height: 6px; background: #ECEEF2;">
                                                <div
                                                    class="progress-bar"
                                                    style="width: {pickPct}%; background: {pickPct === 100 ? '#15803d' : '#f59e0b'};"
                                                ></div>
                                            </div>
                                        </td>
                                        <td>
                                            <div class="d-flex justify-content-between small tabular-nums mb-1">
                                                <span>{item.packed_qty}/{item.ordered_qty}</span>
                                                <span class="text-secondary">{packPct}%</span>
                                            </div>
                                            <div class="progress" style="height: 6px; background: #ECEEF2;">
                                                <div
                                                    class="progress-bar"
                                                    style="width: {packPct}%; background: {packPct === 100 ? '#9CC914' : '#3B82F6'};"
                                                ></div>
                                            </div>
                                        </td>
                                        {#if isDraft}
                                            <td class="text-end pe-3">
                                                <button
                                                    type="button"
                                                    class="btn btn-outline-danger btn-sm btn-icon"
                                                    title="Hapus item"
                                                    aria-label="Hapus item"
                                                    onclick={() => (deleteItemTarget = item)}
                                                >
                                                    <i class="fa-solid fa-trash-can" aria-hidden="true"></i>
                                                </button>
                                            </td>
                                        {/if}
                                    </tr>
                                {/each}
                            </tbody>
                        </table>
                    </div>
                {/if}
            </div>
        </div>

        <!-- Recent Scans Timeline -->
        <div class="col-12 col-xl-4">
            <div class="v-card p-3">
                <div class="d-flex align-items-center justify-content-between mb-3">
                    <div>
                        <h2 class="h6 fw-bold mb-0">Log Scan Outbound</h2>
                        <div class="text-secondary" style="font-size: 0.76rem;">Riwayat scan picking &amp; packing</div>
                    </div>
                    <span class="v-pill v-pill-neutral tabular-nums">{scans.length}</span>
                </div>

                {#if scans.length === 0}
                    <div class="v-card-muted p-3 text-center text-secondary small">
                        Belum ada scan barcode pada order ini.
                    </div>
                {:else}
                    <div class="d-flex flex-column gap-2">
                        {#each scans as sc (sc.id)}
                            <div class="v-card-muted p-2 px-3 d-flex align-items-start justify-content-between gap-2">
                                <div class="overflow-hidden">
                                    <div class="d-flex align-items-center gap-1 mb-1">
                                        <span class="v-pill {sc.phase === 'PACK' ? 'v-pill-lime' : 'v-pill-info'}" style="font-size: 0.65rem; padding: 0.15rem 0.45rem;">
                                            {sc.phase}
                                        </span>
                                        <span class="font-monospace small fw-semibold text-dark text-truncate">{sc.barcode_code}</span>
                                    </div>
                                    <div class="small text-dark text-truncate">{sc.product?.name ?? '-'}</div>
                                    <div class="text-secondary" style="font-size: 0.7rem;">
                                        {#if sc.location}Rak {sc.location.code} · {/if}{dateTime(sc.created_at)}
                                    </div>
                                </div>
                                <span class="v-pill v-pill-success tabular-nums flex-shrink-0">+{sc.qty_added}</span>
                            </div>
                        {/each}
                    </div>
                {/if}
            </div>
        </div>
    </div>
</Layout>

<ConfirmModal
    open={Boolean(deleteItemTarget)}
    title="Hapus Item Order?"
    confirmLabel="Hapus Item"
    loading={deletingItem}
    onconfirm={confirmDeleteItem}
    oncancel={() => (deleteItemTarget = null)}
>
    Item <strong>{deleteItemTarget?.product?.name ?? ''}</strong> akan dihapus dari order ini.
</ConfirmModal>

<ConfirmModal
    open={cancelOpen}
    title="Batalkan Order Outbound?"
    confirmLabel="Ya, Batalkan"
    loadingLabel="Membatalkan..."
    loading={cancelling}
    onconfirm={confirmCancel}
    oncancel={() => (cancelOpen = false)}
>
    Order <strong>{order.order_number}</strong> akan dibatalkan dan semua stok yang ter-reservasi akan dilepas kembali.
</ConfirmModal>
