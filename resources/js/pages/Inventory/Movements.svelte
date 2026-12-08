<script>
    import { Link, router } from '@inertiajs/svelte';
    import Layout from '../../components/Layout.svelte';
    import Pagination from '../../components/Pagination.svelte';
    import { dateTime } from '../../lib/format.js';

    let { movements, locations = [], movementTypes = [], filters } = $props();

    let search = $derived(filters.search ?? '');
    let locationId = $derived(filters.location_id ? String(filters.location_id) : '');
    let movementType = $derived(filters.movement_type ?? '');

    const typeBadges = {
        IN: 'success',
        OUT: 'danger',
        RESERVE: 'warning',
        RELEASE: 'secondary',
        ADJUSTMENT: 'info',
        TRANSFER_OUT: 'dark',
        TRANSFER_IN: 'primary',
    };

    function applyFilters(event) {
        event?.preventDefault();
        const params = {};
        if (search) params.search = search;
        if (locationId) params.location_id = locationId;
        if (movementType) params.movement_type = movementType;
        router.get('/inventory/movements', params, { preserveState: true, replace: true });
    }

    function resetFilters() {
        search = '';
        locationId = '';
        movementType = '';
        router.get('/inventory/movements', {}, { preserveState: true, replace: true });
    }
</script>

<Layout title="Mutasi Stok" subtitle="Riwayat perubahan stok append-only untuk audit gudang">
    <div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
        <span class="v-pill v-pill-neutral">
            <i class="fa-solid fa-book" aria-hidden="true"></i>Append-only Audit Ledger
        </span>
        <Link href="/inventory" class="btn btn-ghost btn-sm px-3">
            <i class="fa-solid fa-warehouse me-1" aria-hidden="true"></i>Kembali ke Inventori
        </Link>
    </div>

    <div class="card shadow-sm">
        <div class="card-header bg-body">
            <form class="row g-2 align-items-center" role="search" onsubmit={applyFilters}>
                <div class="col-12 col-md">
                    <label for="mov-search" class="visually-hidden">Cari mutasi</label>
                    <div class="input-group">
                        <span class="input-group-text"><i class="fa-solid fa-magnifying-glass" aria-hidden="true"></i></span>
                        <input id="mov-search" type="search" class="form-control" placeholder="Cari produk, SKU, rak, atau catatan" bind:value={search} />
                    </div>
                </div>
                <div class="col-6 col-md-auto">
                    <label for="mov-loc" class="visually-hidden">Lokasi</label>
                    <select id="mov-loc" class="form-select" bind:value={locationId} onchange={applyFilters}>
                        <option value="">Semua rak</option>
                        {#each locations as loc (loc.id)}
                            <option value={String(loc.id)}>{loc.code}</option>
                        {/each}
                    </select>
                </div>
                <div class="col-6 col-md-auto">
                    <label for="mov-type" class="visually-hidden">Jenis mutasi</label>
                    <select id="mov-type" class="form-select" bind:value={movementType} onchange={applyFilters}>
                        <option value="">Semua jenis</option>
                        {#each movementTypes as t (t)}
                            <option value={t}>{t}</option>
                        {/each}
                    </select>
                </div>
                <div class="col-auto d-flex gap-2">
                    <button type="submit" class="btn btn-outline-primary">Filter</button>
                    {#if filters.search || filters.location_id || filters.movement_type}
                        <button type="button" class="btn btn-outline-secondary" onclick={resetFilters}>Reset</button>
                    {/if}
                </div>
            </form>
        </div>

        {#if movements.data.length === 0}
            <div class="card-body text-center py-5 text-body-secondary">
                <i class="fa-solid fa-clock-rotate-left fa-2x mb-3" aria-hidden="true"></i>
                <p class="mb-0">Belum ada riwayat mutasi stok.</p>
            </div>
        {:else}
            <div class="table-responsive">
                <table class="table table-hover mb-0">
                    <thead class="table-light">
                        <tr>
                            <th scope="col">Waktu</th>
                            <th scope="col">Produk</th>
                            <th scope="col">Rak</th>
                            <th scope="col">Jenis</th>
                            <th scope="col" class="text-end">Delta</th>
                            <th scope="col" class="text-end">Saldo Akhir</th>
                            <th scope="col">Pelaku</th>
                            <th scope="col">Catatan</th>
                        </tr>
                    </thead>
                    <tbody>
                        {#each movements.data as m (m.id)}
                            <tr>
                                <td class="text-nowrap small text-body-secondary">{dateTime(m.created_at)}</td>
                                <td>
                                    {#if m.product}
                                        <Link href="/products/{m.product.id}" class="fw-medium text-decoration-none">{m.product.name}</Link>
                                        <div><code class="small">{m.product.sku}</code></div>
                                    {:else}
                                        <span class="text-body-secondary">-</span>
                                    {/if}
                                </td>
                                <td><code>{m.location?.code ?? '-'}</code></td>
                                <td>
                                    <span class="badge text-bg-{typeBadges[m.movement_type] ?? 'secondary'}">{m.movement_type}</span>
                                </td>
                                <td class="text-end fw-semibold {m.qty_delta > 0 ? 'text-success' : m.qty_delta < 0 ? 'text-danger' : 'text-body-secondary'}">
                                    {m.qty_delta > 0 ? `+${m.qty_delta}` : m.qty_delta}
                                </td>
                                <td class="text-end">
                                    <span class="fw-medium">{m.balance_after}</span>
                                    {#if m.reserved_after > 0}
                                        <small class="text-body-secondary"> (res {m.reserved_after})</small>
                                    {/if}
                                </td>
                                <td class="small text-secondary text-nowrap">
                                    {#if m.performer}
                                        <span class="fw-medium text-dark">{m.performer.name}</span>
                                        <span class="badge text-bg-light border ms-1" style="font-size: 0.65rem;">{m.performer.role}</span>
                                    {:else}
                                        Sistem
                                    {/if}
                                </td>
                                <td class="small text-body-secondary">{m.note || '-'}</td>
                            </tr>
                        {/each}
                    </tbody>
                </table>
            </div>
            <div class="card-footer bg-body d-flex flex-wrap align-items-center justify-content-between gap-2">
                <small class="text-body-secondary">Menampilkan {movements.from}–{movements.to} dari {movements.total} mutasi</small>
                <Pagination links={movements.links} />
            </div>
        {/if}
    </div>
</Layout>
