<script>
    import { Link, router } from '@inertiajs/svelte';
    import Layout from '../../components/Layout.svelte';
    import Pagination from '../../components/Pagination.svelte';
    import { dateTime } from '../../lib/format.js';

    let { orders, statuses = [], filters } = $props();

    let search = $derived(filters?.search ?? '');
    let status = $derived(filters?.status ?? '');

    const statusMeta = {
        DRAFT: { cls: 'v-pill-neutral', label: 'Draft' },
        RESERVED: { cls: 'v-pill-info', label: 'Reserved' },
        PICKING: { cls: 'v-pill-warning', label: 'Picking' },
        PACKING: { cls: 'v-pill-warning', label: 'Packing' },
        READY_TO_SHIP: { cls: 'v-pill-lime', label: 'Siap Kirim' },
        SHIPPED: { cls: 'v-pill-success', label: 'Terkirim' },
        CANCELLED: { cls: 'v-pill-danger', label: 'Dibatalkan' },
    };

    function applyFilters(event) {
        event?.preventDefault();
        const params = {};
        if (search) params.search = search;
        if (status) params.status = status;
        router.get('/outbound', params, { preserveState: true, replace: true });
    }

    function resetFilters() {
        search = '';
        status = '';
        router.get('/outbound', {}, { preserveState: true, replace: true });
    }
</script>

<Layout title="Outbound (Order Keluar)" subtitle="Alokasi stok anti-deadlock, picking barcode, &amp; packing order">
    <div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
        <div class="d-flex flex-wrap align-items-center gap-2">
            <Link href="/inventory" class="btn btn-ghost btn-sm px-3">
                <i class="fa-solid fa-warehouse me-1" aria-hidden="true"></i>Cek Stok Rak
            </Link>
        </div>
        <Link href="/outbound/create" class="btn btn-obsidian btn-sm px-3">
            <i class="fa-solid fa-plus me-1" aria-hidden="true"></i>Buat Order Outbound
        </Link>
    </div>

    <div class="v-card overflow-hidden">
        <div class="p-3 border-bottom" style="border-color: var(--v-border) !important;">
            <form class="row g-2 align-items-center" role="search" onsubmit={applyFilters}>
                <div class="col-12 col-md">
                    <label for="out-search" class="visually-hidden">Cari order outbound</label>
                    <div class="input-group">
                        <span class="input-group-text"><i class="fa-solid fa-magnifying-glass" aria-hidden="true"></i></span>
                        <input
                            id="out-search"
                            type="search"
                            class="form-control"
                            placeholder="Cari No. Order, nama pelanggan, atau catatan"
                            bind:value={search}
                        />
                    </div>
                </div>
                <div class="col-auto">
                    <label for="out-status" class="visually-hidden">Filter status</label>
                    <select id="out-status" class="form-select" bind:value={status} onchange={applyFilters}>
                        <option value="">Semua status</option>
                        {#each statuses as s (s)}
                            <option value={s}>{statusMeta[s]?.label ?? s}</option>
                        {/each}
                    </select>
                </div>
                <div class="col-auto d-flex gap-2">
                    <button type="submit" class="btn btn-ghost">Filter</button>
                    {#if filters?.search || filters?.status}
                        <button type="button" class="btn btn-ghost" onclick={resetFilters}>Reset</button>
                    {/if}
                </div>
            </form>
        </div>

        {#if orders.data.length === 0}
            <div class="p-5 text-center text-secondary">
                <i class="fa-solid fa-dolly fa-2x mb-3" aria-hidden="true"></i>
                <p class="mb-3">Belum ada order pengeluaran barang.</p>
                <Link href="/outbound/create" class="btn btn-obsidian btn-sm px-3">Buat order pertama</Link>
            </div>
        {:else}
            <div class="table-responsive">
                <table class="table table-hover mb-0">
                    <thead>
                        <tr>
                            <th scope="col" class="ps-3">No. Order</th>
                            <th scope="col">Pelanggan</th>
                            <th scope="col" class="text-end">Item / Progress</th>
                            <th scope="col">Status</th>
                            <th scope="col">Dibuat</th>
                            <th scope="col" class="text-end pe-3">Aksi</th>
                        </tr>
                    </thead>
                    <tbody>
                        {#each orders.data as ord (ord.id)}
                            {@const items = ord.items ?? []}
                            {@const totalOrdered = items.reduce((s, it) => s + (it.ordered_qty ?? 0), 0)}
                            {@const totalPacked = items.reduce((s, it) => s + (it.packed_qty ?? 0), 0)}
                            {@const meta = statusMeta[ord.status] ?? { cls: 'v-pill-neutral', label: ord.status }}
                            <tr>
                                <td class="ps-3">
                                    <Link href="/outbound/{ord.id}" class="fw-semibold font-monospace text-dark text-decoration-none">
                                        {ord.order_number}
                                    </Link>
                                    {#if ord.note}
                                        <div class="small text-secondary text-truncate" style="max-width: 240px;">{ord.note}</div>
                                    {/if}
                                </td>
                                <td>
                                    <div class="fw-medium text-dark">{ord.customer_name}</div>
                                    {#if ord.customer_phone}
                                        <div class="small text-secondary">{ord.customer_phone}</div>
                                    {/if}
                                </td>
                                <td class="text-end tabular-nums">
                                    <span class="fw-semibold">{items.length} SKU</span>
                                    <div class="small text-secondary">{totalPacked}/{totalOrdered} packed</div>
                                </td>
                                <td>
                                    <span class="v-pill {meta.cls}">{meta.label}</span>
                                </td>
                                <td class="small text-secondary">{dateTime(ord.created_at)}</td>
                                <td class="text-end pe-3">
                                    <Link href="/outbound/{ord.id}" class="btn btn-ghost btn-sm">
                                        <i class="fa-solid fa-eye me-1" aria-hidden="true"></i>Detail
                                    </Link>
                                </td>
                            </tr>
                        {/each}
                    </tbody>
                </table>
            </div>

            {#if orders.links?.length > 3}
                <div class="p-3 border-top d-flex flex-wrap align-items-center justify-content-between gap-2" style="border-color: var(--v-border) !important;">
                    <small class="text-secondary">
                        Menampilkan {orders.from ?? 0}–{orders.to ?? 0} dari {orders.total} order
                    </small>
                    <Pagination links={orders.links} />
                </div>
            {/if}
        {/if}
    </div>
</Layout>
