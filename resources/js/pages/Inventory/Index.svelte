<script>
    import { Link, router, useForm } from '@inertiajs/svelte';
    import Layout from '../../components/Layout.svelte';
    import Pagination from '../../components/Pagination.svelte';
    import StockBadge from '../../components/StockBadge.svelte';

    const uid = $props.id();

    let { balances, summary, locations = [], products = [], filters } = $props();

    let search = $derived(filters.search ?? '');
    let locationId = $derived(filters.location_id ? String(filters.location_id) : '');
    let lowStock = $derived(!!filters.low_stock);

    let adjustOpen = $state(false);
    let transferOpen = $state(false);

    const adjustForm = useForm(() => ({
        product_id: '',
        location_id: '',
        new_on_hand: 0,
        idempotency_key: '',
        note: '',
    }));

    const transferForm = useForm(() => ({
        product_id: '',
        from_location_id: '',
        to_location_id: '',
        qty: 1,
        idempotency_key: '',
        note: '',
    }));

    function newKey() {
        return typeof crypto !== 'undefined' && crypto.randomUUID
            ? crypto.randomUUID()
            : `${Date.now()}-${Math.random().toString(36).slice(2)}`;
    }

    function portal(node) {
        document.body.appendChild(node);
        return {
            destroy() {
                node.remove();
            },
        };
    }

    function applyFilters(event) {
        event?.preventDefault();
        const params = {};
        if (search) params.search = search;
        if (locationId) params.location_id = locationId;
        if (lowStock) params.low_stock = '1';
        router.get('/inventory', params, { preserveState: true, replace: true });
    }

    function resetFilters() {
        search = '';
        locationId = '';
        lowStock = false;
        router.get('/inventory', {}, { preserveState: true, replace: true });
    }

    function openAdjust(bal = null) {
        adjustForm.clearErrors();
        adjustForm.product_id = bal ? String(bal.product_id) : (products[0] ? String(products[0].id) : '');
        adjustForm.location_id = bal ? String(bal.location_id) : (locations[0] ? String(locations[0].id) : '');
        adjustForm.new_on_hand = bal ? bal.on_hand : 0;
        adjustForm.idempotency_key = newKey();
        adjustForm.note = '';
        adjustOpen = true;
    }

    function submitAdjust(event) {
        event.preventDefault();
        adjustForm
            .transform((data) => ({
                ...data,
                product_id: Number(data.product_id),
                location_id: Number(data.location_id),
                new_on_hand: Number(data.new_on_hand),
            }))
            .post('/inventory/adjust', {
                preserveScroll: true,
                onSuccess: () => {
                    adjustOpen = false;
                    adjustForm.reset();
                },
            });
    }

    function openTransfer(bal = null) {
        transferForm.clearErrors();
        const fromId = bal ? String(bal.location_id) : (locations[0] ? String(locations[0].id) : '');
        const otherLoc = locations.find((l) => String(l.id) !== fromId);
        transferForm.product_id = bal ? String(bal.product_id) : (products[0] ? String(products[0].id) : '');
        transferForm.from_location_id = fromId;
        transferForm.to_location_id = otherLoc ? String(otherLoc.id) : '';
        transferForm.qty = 1;
        transferForm.idempotency_key = newKey();
        transferForm.note = '';
        transferOpen = true;
    }

    function submitTransfer(event) {
        event.preventDefault();
        transferForm
            .transform((data) => ({
                ...data,
                product_id: Number(data.product_id),
                from_location_id: Number(data.from_location_id),
                to_location_id: Number(data.to_location_id),
                qty: Number(data.qty),
            }))
            .post('/inventory/transfer', {
                preserveScroll: true,
                onSuccess: () => {
                    transferOpen = false;
                    transferForm.reset();
                },
            });
    }

    function handleKeydown(event) {
        if (event.key !== 'Escape') return;
        if (adjustOpen && !adjustForm.processing) adjustOpen = false;
        if (transferOpen && !transferForm.processing) transferOpen = false;
    }

    $effect(() => {
        if (!adjustOpen && !transferOpen) return;
        const previousOverflow = document.body.style.overflow;
        document.body.style.overflow = 'hidden';
        return () => {
            document.body.style.overflow = previousOverflow;
        };
    });
</script>

<svelte:window onkeydown={handleKeydown} />

<Layout title="Stok Inventori" subtitle="Saldo stok per produk &amp; lokasi rak ({summary?.location_count ?? 0} rak aktif)">
    <div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
        <div class="d-flex align-items-center gap-2">
            <Link href="/inventory/movements" class="btn btn-ghost btn-sm px-3">
                <i class="fa-solid fa-clock-rotate-left me-1" aria-hidden="true"></i>Mutasi Ledger
            </Link>
            <Link href="/locations" class="btn btn-ghost btn-sm px-3">
                <i class="fa-solid fa-location-dot me-1" aria-hidden="true"></i>Lokasi Rak
            </Link>
        </div>
        <div class="d-flex flex-wrap gap-2">
            <button type="button" class="btn btn-ghost btn-sm px-3" onclick={() => openAdjust()}>
                <i class="fa-solid fa-sliders me-1" aria-hidden="true"></i>Stock Opname
            </button>
            <button type="button" class="btn btn-obsidian btn-sm px-3" onclick={() => openTransfer()}>
                <i class="fa-solid fa-right-left me-1" aria-hidden="true"></i>Transfer Rak
            </button>
        </div>
    </div>

    <div class="row g-3 mb-3">
        <div class="col-6 col-lg-3">
            <div class="v-kpi-card h-100">
                <div class="d-flex align-items-center justify-content-between mb-1">
                    <span class="small fw-semibold text-secondary">Stok Fisik</span>
                    <span class="v-kpi-icon" style="background: var(--v-blue-soft); color: var(--v-blue-ink); width: 32px; height: 32px; font-size: 0.85rem;">
                        <i class="fa-solid fa-cubes" aria-hidden="true"></i>
                    </span>
                </div>
                <div class="h4 mb-0 fw-bold tabular-nums">{summary?.total_on_hand ?? 0}</div>
            </div>
        </div>
        <div class="col-6 col-lg-3">
            <div class="v-kpi-card h-100">
                <div class="d-flex align-items-center justify-content-between mb-1">
                    <span class="small fw-semibold text-secondary">Reserved</span>
                    <span class="v-kpi-icon" style="background: var(--v-amber-soft); color: var(--v-amber-ink); width: 32px; height: 32px; font-size: 0.85rem;">
                        <i class="fa-solid fa-lock" aria-hidden="true"></i>
                    </span>
                </div>
                <div class="h4 mb-0 fw-bold tabular-nums">{summary?.total_reserved ?? 0}</div>
            </div>
        </div>
        <div class="col-6 col-lg-3">
            <div class="v-kpi-card h-100">
                <div class="d-flex align-items-center justify-content-between mb-1">
                    <span class="small fw-semibold text-secondary">Tersedia</span>
                    <span class="v-kpi-icon" style="background: var(--v-emerald-soft); color: var(--v-emerald-ink); width: 32px; height: 32px; font-size: 0.85rem;">
                        <i class="fa-solid fa-circle-check" aria-hidden="true"></i>
                    </span>
                </div>
                <div class="h4 mb-0 fw-bold tabular-nums">{summary?.total_available ?? 0}</div>
            </div>
        </div>
        <div class="col-6 col-lg-3">
            <div class="v-kpi-card h-100">
                <div class="d-flex align-items-center justify-content-between mb-1">
                    <span class="small fw-semibold text-secondary">Stok Menipis</span>
                    <span class="v-kpi-icon" style="background: var(--v-red-soft); color: var(--v-red-ink); width: 32px; height: 32px; font-size: 0.85rem;">
                        <i class="fa-solid fa-triangle-exclamation" aria-hidden="true"></i>
                    </span>
                </div>
                <div class="h4 mb-0 fw-bold tabular-nums">{summary?.low_stock_count ?? 0}</div>
            </div>
        </div>
    </div>

    <div class="card shadow-sm">
        <div class="card-header bg-body">
            <form class="row g-2 align-items-center" role="search" onsubmit={applyFilters}>
                <div class="col-12 col-md">
                    <label for="inv-search" class="visually-hidden">Cari produk atau rak</label>
                    <div class="input-group">
                        <span class="input-group-text"><i class="fa-solid fa-magnifying-glass" aria-hidden="true"></i></span>
                        <input id="inv-search" type="search" class="form-control" placeholder="Cari produk, SKU, atau kode rak" bind:value={search} />
                    </div>
                </div>
                <div class="col-6 col-md-auto">
                    <label for="inv-loc" class="visually-hidden">Filter rak</label>
                    <select id="inv-loc" class="form-select" bind:value={locationId} onchange={applyFilters}>
                        <option value="">Semua lokasi rak</option>
                        {#each locations as loc (loc.id)}
                            <option value={String(loc.id)}>{loc.code} — {loc.name}</option>
                        {/each}
                    </select>
                </div>
                <div class="col-6 col-md-auto">
                    <div class="form-check">
                        <input id="inv-low" type="checkbox" class="form-check-input" bind:checked={lowStock} onchange={applyFilters} />
                        <label for="inv-low" class="form-check-label small">Stok &lt; 10</label>
                    </div>
                </div>
                <div class="col-auto d-flex gap-2">
                    <button type="submit" class="btn btn-outline-primary">Filter</button>
                    {#if filters.search || filters.location_id || filters.low_stock}
                        <button type="button" class="btn btn-outline-secondary" onclick={resetFilters}>Reset</button>
                    {/if}
                </div>
            </form>
        </div>

        {#if balances.data.length === 0}
            <div class="card-body text-center py-5 text-body-secondary">
                <i class="fa-solid fa-warehouse fa-2x mb-3" aria-hidden="true"></i>
                <p class="mb-0">Belum ada saldo stok yang cocok dengan filter.</p>
            </div>
        {:else}
            <div class="table-responsive">
                <table class="table table-hover mb-0">
                    <thead class="table-light">
                        <tr>
                            <th scope="col">Produk</th>
                            <th scope="col">Lokasi Rak</th>
                            <th scope="col" class="text-end">On Hand</th>
                            <th scope="col" class="text-end">Reserved</th>
                            <th scope="col">Tersedia</th>
                            <th scope="col" class="text-end">Aksi</th>
                        </tr>
                    </thead>
                    <tbody>
                        {#each balances.data as bal (bal.id)}
                            {@const available = bal.on_hand - bal.reserved}
                            <tr>
                                <td>
                                    {#if bal.product}
                                        <Link href="/products/{bal.product.id}" class="fw-medium text-decoration-none">{bal.product.name}</Link>
                                        <div><code class="small">{bal.product.sku}</code></div>
                                    {:else}
                                        <span class="text-body-secondary">-</span>
                                    {/if}
                                </td>
                                <td class="text-nowrap">
                                    {#if bal.location}
                                        <code>{bal.location.code}</code>
                                        <span class="badge text-bg-light border text-dark ms-1">{bal.location.zone}</span>
                                        <div class="small text-body-secondary">{bal.location.name}</div>
                                    {:else}
                                        <span class="text-body-secondary">-</span>
                                    {/if}
                                </td>
                                <td class="text-end fw-semibold">{bal.on_hand}</td>
                                <td class="text-end text-body-secondary">{bal.reserved}</td>
                                <td><StockBadge stock={available} /></td>
                                <td class="text-end text-nowrap">
                                    <button type="button" class="btn btn-sm btn-outline-secondary" onclick={() => openAdjust(bal)}>
                                        <i class="fa-solid fa-sliders me-1" aria-hidden="true"></i>Opname
                                    </button>
                                    <button type="button" class="btn btn-sm btn-outline-primary" onclick={() => openTransfer(bal)}>
                                        <i class="fa-solid fa-right-left me-1" aria-hidden="true"></i>Transfer
                                    </button>
                                </td>
                            </tr>
                        {/each}
                    </tbody>
                </table>
            </div>
            <div class="card-footer bg-body d-flex flex-wrap align-items-center justify-content-between gap-2">
                <small class="text-body-secondary">Menampilkan {balances.from}–{balances.to} dari {balances.total} baris saldo</small>
                <Pagination links={balances.links} />
            </div>
        {/if}
    </div>
</Layout>

{#if adjustOpen}
    <div use:portal class="confirm-overlay" role="dialog" aria-modal="true" aria-labelledby="{uid}-adj-title">
        <button type="button" class="confirm-backdrop" aria-label="Tutup dialog opname" tabindex="-1" onclick={() => !adjustForm.processing && (adjustOpen = false)}></button>
        <div class="confirm-dialog print-dialog card rounded-4 border-0 shadow-lg bg-body p-4 text-wrap position-relative">
            <div class="d-flex align-items-center justify-content-between mb-3">
                <h2 id="{uid}-adj-title" class="h5 fw-semibold mb-0">
                    <i class="fa-solid fa-sliders text-primary me-2" aria-hidden="true"></i>Stock Opname / Penyesuaian
                </h2>
                <button type="button" class="btn-close" aria-label="Tutup" disabled={adjustForm.processing} onclick={() => (adjustOpen = false)}></button>
            </div>

            <form onsubmit={submitAdjust} novalidate>
                <div class="mb-3">
                    <label for="{uid}-adj-prod" class="form-label">Produk</label>
                    <select id="{uid}-adj-prod" class="form-select" class:is-invalid={adjustForm.errors.product_id} bind:value={adjustForm.product_id} required>
                        {#each products as p (p.id)}
                            <option value={String(p.id)}>{p.name} ({p.sku})</option>
                        {/each}
                    </select>
                    {#if adjustForm.errors.product_id}
                        <div class="invalid-feedback">{adjustForm.errors.product_id}</div>
                    {/if}
                </div>

                <div class="row g-3 mb-3">
                    <div class="col-md-7">
                        <label for="{uid}-adj-loc" class="form-label">Lokasi Rak</label>
                        <select id="{uid}-adj-loc" class="form-select" class:is-invalid={adjustForm.errors.location_id} bind:value={adjustForm.location_id} required>
                            {#each locations as loc (loc.id)}
                                <option value={String(loc.id)}>{loc.code} — {loc.name}</option>
                            {/each}
                        </select>
                        {#if adjustForm.errors.location_id}
                            <div class="invalid-feedback">{adjustForm.errors.location_id}</div>
                        {/if}
                    </div>
                    <div class="col-md-5">
                        <label for="{uid}-adj-qty" class="form-label">Stok Fisik Baru</label>
                        <input
                            id="{uid}-adj-qty"
                            type="number"
                            min="0"
                            step="1"
                            class="form-control"
                            class:is-invalid={adjustForm.errors.new_on_hand}
                            bind:value={adjustForm.new_on_hand}
                            required
                        />
                        {#if adjustForm.errors.new_on_hand}
                            <div class="invalid-feedback">{adjustForm.errors.new_on_hand}</div>
                        {/if}
                    </div>
                </div>

                <div class="mb-4">
                    <label for="{uid}-adj-note" class="form-label">Catatan <span class="text-body-secondary">(opsional)</span></label>
                    <input id="{uid}-adj-note" type="text" class="form-control" maxlength="255" placeholder="mis. Hasil opname rak A1" bind:value={adjustForm.note} />
                </div>

                <div class="d-flex justify-content-end gap-2">
                    <button type="button" class="btn btn-light border" disabled={adjustForm.processing} onclick={() => (adjustOpen = false)}>Batal</button>
                    <button type="submit" class="btn btn-primary" disabled={adjustForm.processing}>
                        <i class="fa-solid {adjustForm.processing ? 'fa-spinner fa-spin' : 'fa-floppy-disk'} me-1" aria-hidden="true"></i>Simpan Opname
                    </button>
                </div>
            </form>
        </div>
    </div>
{/if}

{#if transferOpen}
    <div use:portal class="confirm-overlay" role="dialog" aria-modal="true" aria-labelledby="{uid}-tr-title">
        <button type="button" class="confirm-backdrop" aria-label="Tutup dialog transfer" tabindex="-1" onclick={() => !transferForm.processing && (transferOpen = false)}></button>
        <div class="confirm-dialog print-dialog card rounded-4 border-0 shadow-lg bg-body p-4 text-wrap position-relative">
            <div class="d-flex align-items-center justify-content-between mb-3">
                <h2 id="{uid}-tr-title" class="h5 fw-semibold mb-0">
                    <i class="fa-solid fa-right-left text-primary me-2" aria-hidden="true"></i>Transfer Stok Antar Rak
                </h2>
                <button type="button" class="btn-close" aria-label="Tutup" disabled={transferForm.processing} onclick={() => (transferOpen = false)}></button>
            </div>

            <form onsubmit={submitTransfer} novalidate>
                <div class="mb-3">
                    <label for="{uid}-tr-prod" class="form-label">Produk</label>
                    <select id="{uid}-tr-prod" class="form-select" class:is-invalid={transferForm.errors.product_id} bind:value={transferForm.product_id} required>
                        {#each products as p (p.id)}
                            <option value={String(p.id)}>{p.name} ({p.sku})</option>
                        {/each}
                    </select>
                    {#if transferForm.errors.product_id}
                        <div class="invalid-feedback">{transferForm.errors.product_id}</div>
                    {/if}
                </div>

                <div class="row g-3 mb-3">
                    <div class="col-md-6">
                        <label for="{uid}-tr-from" class="form-label">Dari Rak</label>
                        <select id="{uid}-tr-from" class="form-select" class:is-invalid={transferForm.errors.from_location_id} bind:value={transferForm.from_location_id} required>
                            {#each locations as loc (loc.id)}
                                <option value={String(loc.id)}>{loc.code} — {loc.name}</option>
                            {/each}
                        </select>
                        {#if transferForm.errors.from_location_id}
                            <div class="invalid-feedback">{transferForm.errors.from_location_id}</div>
                        {/if}
                    </div>
                    <div class="col-md-6">
                        <label for="{uid}-tr-to" class="form-label">Ke Rak</label>
                        <select id="{uid}-tr-to" class="form-select" class:is-invalid={transferForm.errors.to_location_id} bind:value={transferForm.to_location_id} required>
                            {#each locations as loc (loc.id)}
                                <option value={String(loc.id)}>{loc.code} — {loc.name}</option>
                            {/each}
                        </select>
                        {#if transferForm.errors.to_location_id}
                            <div class="invalid-feedback">{transferForm.errors.to_location_id}</div>
                        {/if}
                    </div>
                </div>

                <div class="row g-3 mb-4">
                    <div class="col-md-4">
                        <label for="{uid}-tr-qty" class="form-label">Jumlah</label>
                        <input
                            id="{uid}-tr-qty"
                            type="number"
                            min="1"
                            step="1"
                            class="form-control"
                            class:is-invalid={transferForm.errors.qty}
                            bind:value={transferForm.qty}
                            required
                        />
                        {#if transferForm.errors.qty}
                            <div class="invalid-feedback">{transferForm.errors.qty}</div>
                        {/if}
                    </div>
                    <div class="col-md-8">
                        <label for="{uid}-tr-note" class="form-label">Catatan <span class="text-body-secondary">(opsional)</span></label>
                        <input id="{uid}-tr-note" type="text" class="form-control" maxlength="255" placeholder="mis. Pindah ke rak depan" bind:value={transferForm.note} />
                    </div>
                </div>

                <div class="d-flex justify-content-end gap-2">
                    <button type="button" class="btn btn-light border" disabled={transferForm.processing} onclick={() => (transferOpen = false)}>Batal</button>
                    <button type="submit" class="btn btn-primary" disabled={transferForm.processing}>
                        <i class="fa-solid {transferForm.processing ? 'fa-spinner fa-spin' : 'fa-right-left'} me-1" aria-hidden="true"></i>Transfer Stok
                    </button>
                </div>
            </form>
        </div>
    </div>
{/if}
