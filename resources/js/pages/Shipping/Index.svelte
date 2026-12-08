<script>
    import { Link, router } from '@inertiajs/svelte';
    import Layout from '../../components/Layout.svelte';
    import Pagination from '../../components/Pagination.svelte';
    import { dateTime } from '../../lib/format.js';

    let { shipments, statuses = [], readyOrdersCount = 0, filters } = $props();

    let search = $derived(filters?.search ?? '');
    let status = $derived(filters?.status ?? '');

    const statusMeta = {
        PENDING: { cls: 'v-pill-warning', label: 'Siap Serah-Terima' },
        DISPATCHED: { cls: 'v-pill-info', label: 'Dalam Pengiriman' },
        DELIVERED: { cls: 'v-pill-success', label: 'Diterima' },
        CANCELLED: { cls: 'v-pill-danger', label: 'Dibatalkan' },
    };

    function applyFilters(event) {
        event?.preventDefault();
        const params = {};
        if (search) params.search = search;
        if (status) params.status = status;
        router.get('/shipping', params, { preserveState: true, replace: true });
    }

    function resetFilters() {
        search = '';
        status = '';
        router.get('/shipping', {}, { preserveState: true, replace: true });
    }
</script>

<Layout title="Shipping &amp; Resi" subtitle="Penyerahan paket ke kurir, nomor resi, surat jalan &amp; potong stok final">
    <div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
        <div class="d-flex flex-wrap align-items-center gap-2">
            <Link href="/couriers" class="btn btn-ghost btn-sm px-3">
                <i class="fa-solid fa-shipping-fast me-1" aria-hidden="true"></i>Master Kurir
            </Link>
            {#if readyOrdersCount > 0}
                <span class="v-pill v-pill-lime">
                    <i class="fa-solid fa-box-open" aria-hidden="true"></i>{readyOrdersCount} order menunggu dikirim
                </span>
            {/if}
        </div>
        <Link href="/shipping/create" class="btn btn-obsidian btn-sm px-3">
            <i class="fa-solid fa-plus me-1" aria-hidden="true"></i>Buat Pengiriman / Resi
        </Link>
    </div>

    <div class="v-card overflow-hidden">
        <div class="p-3 border-bottom" style="border-color: var(--v-border) !important;">
            <form class="row g-2 align-items-center" role="search" onsubmit={applyFilters}>
                <div class="col-12 col-md">
                    <label for="shp-search" class="visually-hidden">Cari pengiriman</label>
                    <div class="input-group">
                        <span class="input-group-text"><i class="fa-solid fa-magnifying-glass" aria-hidden="true"></i></span>
                        <input
                            id="shp-search"
                            type="search"
                            class="form-control"
                            placeholder="Cari No. Shipment, No. Resi, No. Order, atau pelanggan"
                            bind:value={search}
                        />
                    </div>
                </div>
                <div class="col-auto">
                    <label for="shp-status" class="visually-hidden">Filter status</label>
                    <select id="shp-status" class="form-select" bind:value={status} onchange={applyFilters}>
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

        {#if shipments.data.length === 0}
            <div class="p-5 text-center text-secondary">
                <i class="fa-solid fa-truck-fast fa-2x mb-3" aria-hidden="true"></i>
                <p class="mb-3">Belum ada dokumen pengiriman.</p>
                <Link href="/shipping/create" class="btn btn-obsidian btn-sm px-3">Buat pengiriman pertama</Link>
            </div>
        {:else}
            <div class="table-responsive">
                <table class="table table-hover mb-0">
                    <thead>
                        <tr>
                            <th scope="col" class="ps-3">No. Shipment / Resi</th>
                            <th scope="col">Order &amp; Penerima</th>
                            <th scope="col">Kurir</th>
                            <th scope="col" class="text-end">Berat / Koli</th>
                            <th scope="col">Status</th>
                            <th scope="col">Waktu</th>
                            <th scope="col" class="text-end pe-3">Aksi</th>
                        </tr>
                    </thead>
                    <tbody>
                        {#each shipments.data as sh (sh.id)}
                            {@const meta = statusMeta[sh.status] ?? { cls: 'v-pill-neutral', label: sh.status }}
                            <tr>
                                <td class="ps-3">
                                    <Link href="/shipping/{sh.id}" class="fw-semibold font-monospace text-dark text-decoration-none">
                                        {sh.shipment_number}
                                    </Link>
                                    <div class="small font-monospace text-secondary">
                                        {sh.tracking_number ? `Resi: ${sh.tracking_number}` : 'Resi belum diisi'}
                                    </div>
                                </td>
                                <td>
                                    <div class="fw-medium text-dark">{sh.order?.customer_name ?? '-'}</div>
                                    <div class="small font-monospace text-secondary">{sh.order?.order_number ?? `#${sh.outbound_order_id}`}</div>
                                </td>
                                <td>
                                    <span class="badge font-monospace" style="background: #EFF1F5; color: #111315;">
                                        {sh.courier?.code ?? '-'}
                                    </span>
                                    <div class="small text-secondary">{sh.courier?.name ?? ''}</div>
                                </td>
                                <td class="text-end tabular-nums small">
                                    <div>{(sh.weight_grams ?? 0).toLocaleString('id-ID')} gr</div>
                                    <div class="text-secondary">{sh.colli_count ?? 1} koli</div>
                                </td>
                                <td>
                                    <span class="v-pill {meta.cls}">{meta.label}</span>
                                </td>
                                <td class="small text-secondary">{dateTime(sh.dispatched_at || sh.created_at)}</td>
                                <td class="text-end pe-3">
                                    <Link href="/shipping/{sh.id}" class="btn btn-ghost btn-sm">
                                        <i class="fa-solid fa-eye me-1" aria-hidden="true"></i>Detail
                                    </Link>
                                </td>
                            </tr>
                        {/each}
                    </tbody>
                </table>
            </div>

            {#if shipments.links?.length > 3}
                <div class="p-3 border-top d-flex flex-wrap align-items-center justify-content-between gap-2" style="border-color: var(--v-border) !important;">
                    <small class="text-secondary">Menampilkan {shipments.from}–{shipments.to} dari {shipments.total} pengiriman</small>
                    <Pagination links={shipments.links} />
                </div>
            {/if}
        {/if}
    </div>
</Layout>
