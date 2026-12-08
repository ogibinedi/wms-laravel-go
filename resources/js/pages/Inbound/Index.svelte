<script>
    import { Link, router } from '@inertiajs/svelte';
    import Layout from '../../components/Layout.svelte';
    import Pagination from '../../components/Pagination.svelte';
    import { dateTime } from '../../lib/format.js';

    let { receipts, statuses = [], filters } = $props();

    let search = $derived(filters.search ?? '');
    let status = $derived(filters.status ?? '');

    const statusBadge = {
        DRAFT: 'warning',
        COMPLETED: 'success',
        CANCELLED: 'secondary',
    };

    function applyFilters(event) {
        event?.preventDefault();
        const params = {};
        if (search) params.search = search;
        if (status) params.status = status;
        router.get('/inbound', params, { preserveState: true, replace: true });
    }

    function resetFilters() {
        search = '';
        status = '';
        router.get('/inbound', {}, { preserveState: true, replace: true });
    }
</script>

<Layout title="Penerimaan (GRN)" subtitle="Dokumen GRN &amp; rapid barcode scan masuk ke gudang">
    <div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
        <Link href="/suppliers" class="btn btn-ghost btn-sm px-3">
            <i class="fa-solid fa-building me-1" aria-hidden="true"></i>Data Supplier
        </Link>
        <Link href="/inbound/create" class="btn btn-obsidian btn-sm px-3">
            <i class="fa-solid fa-plus me-1" aria-hidden="true"></i>Buat Penerimaan (GRN)
        </Link>
    </div>

    <div class="card shadow-sm">
        <div class="card-header bg-body">
            <form class="row g-2 align-items-center" role="search" onsubmit={applyFilters}>
                <div class="col-12 col-md">
                    <label for="inb-search" class="visually-hidden">Cari dokumen GRN</label>
                    <div class="input-group">
                        <span class="input-group-text"><i class="fa-solid fa-magnifying-glass" aria-hidden="true"></i></span>
                        <input id="inb-search" type="search" class="form-control" placeholder="Cari No. GRN, supplier, atau catatan" bind:value={search} />
                    </div>
                </div>
                <div class="col-auto">
                    <label for="inb-status" class="visually-hidden">Filter status</label>
                    <select id="inb-status" class="form-select" bind:value={status} onchange={applyFilters}>
                        <option value="">Semua status</option>
                        {#each statuses as s (s)}
                            <option value={s}>{s}</option>
                        {/each}
                    </select>
                </div>
                <div class="col-auto d-flex gap-2">
                    <button type="submit" class="btn btn-outline-primary">Filter</button>
                    {#if filters.search || filters.status}
                        <button type="button" class="btn btn-outline-secondary" onclick={resetFilters}>Reset</button>
                    {/if}
                </div>
            </form>
        </div>

        {#if receipts.data.length === 0}
            <div class="card-body text-center py-5 text-body-secondary">
                <i class="fa-solid fa-truck-ramp-box fa-2x mb-3" aria-hidden="true"></i>
                <p class="mb-3">Belum ada dokumen penerimaan barang.</p>
                <Link href="/inbound/create" class="btn btn-primary btn-sm">Buat GRN pertama</Link>
            </div>
        {:else}
            <div class="table-responsive">
                <table class="table table-hover mb-0">
                    <thead class="table-light">
                        <tr>
                            <th scope="col">No. GRN</th>
                            <th scope="col">Supplier</th>
                            <th scope="col">Lokasi Tujuan</th>
                            <th scope="col" class="text-end">Item / Qty</th>
                            <th scope="col">Status</th>
                            <th scope="col">Dibuat</th>
                            <th scope="col" class="text-end">Aksi</th>
                        </tr>
                    </thead>
                    <tbody>
                        {#each receipts.data as rec (rec.id)}
                            {@const items = rec.items ?? []}
                            {@const totalQty = items.reduce((sum, item) => sum + (item.received_qty ?? 0), 0)}
                            <tr>
                                <td>
                                    <Link href="/inbound/{rec.id}" class="fw-semibold text-decoration-none">
                                        <code>{rec.receipt_number}</code>
                                    </Link>
                                </td>
                                <td>{rec.supplier?.name ?? '-'}</td>
                                <td><code>{rec.location?.code ?? '-'}</code></td>
                                <td class="text-end text-nowrap">{items.length} SKU · <strong>{totalQty}</strong> pcs</td>
                                <td><span class="badge text-bg-{statusBadge[rec.status] ?? 'secondary'}">{rec.status}</span></td>
                                <td class="small text-body-secondary text-nowrap">{dateTime(rec.created_at)}</td>
                                <td class="text-end text-nowrap">
                                    <Link href="/inbound/{rec.id}" class="btn btn-sm btn-outline-primary">
                                        <i class="fa-solid {rec.status === 'DRAFT' ? 'fa-barcode' : 'fa-eye'} me-1" aria-hidden="true"></i>
                                        {rec.status === 'DRAFT' ? 'Scan / Proses' : 'Detail'}
                                    </Link>
                                </td>
                            </tr>
                        {/each}
                    </tbody>
                </table>
            </div>
            <div class="card-footer bg-body d-flex flex-wrap align-items-center justify-content-between gap-2">
                <small class="text-body-secondary">Menampilkan {receipts.from}–{receipts.to} dari {receipts.total} dokumen</small>
                <Pagination links={receipts.links} />
            </div>
        {/if}
    </div>
</Layout>
