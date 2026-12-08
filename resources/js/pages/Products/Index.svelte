<script>
    import { Link, router } from '@inertiajs/svelte';
    import BarcodeLookupModal from '../../components/BarcodeLookupModal.svelte';
    import ConfirmModal from '../../components/ConfirmModal.svelte';
    import DeleteButton from '../../components/DeleteButton.svelte';
    import Layout from '../../components/Layout.svelte';
    import Pagination from '../../components/Pagination.svelte';
    import StockBadge from '../../components/StockBadge.svelte';
    import { dateTime, rupiah } from '../../lib/format.js';

    let { products, filters, trashedCount = 0 } = $props();

    let search = $derived(filters.search ?? '');
    const isTrashed = $derived(!!filters.trashed);

    let lookupOpen = $state(false);
    let restoringId = $state(null);
    let forceDeleteTarget = $state(null);
    let forceDeleting = $state(false);

    function submit(event) {
        event.preventDefault();
        const params = {};
        if (search) params.search = search;
        if (isTrashed) params.trashed = '1';
        router.get('/products', params, { preserveState: true, replace: true });
    }

    function clear() {
        search = '';
        router.get('/products', isTrashed ? { trashed: '1' } : {}, { preserveState: true, replace: true });
    }

    function restore(product) {
        restoringId = product.id;
        router.post(
            `/products/${product.id}/restore`,
            {},
            {
                onFinish: () => (restoringId = null),
            },
        );
    }

    function confirmForceDelete() {
        if (!forceDeleteTarget) return;
        forceDeleting = true;
        router.delete(`/products/${forceDeleteTarget.id}/force`, {
            onFinish: () => {
                forceDeleting = false;
                forceDeleteTarget = null;
            },
        });
    }
</script>

<Layout title={isTrashed ? 'Sampah Produk' : 'Produk & Katalog'} subtitle="Kelola SKU, harga, stok, dan barcode multi-kemasan">
    <div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
        <ul class="nav nav-pills nav-sm bg-white p-1 border" style="border-radius: 12px; border-color: var(--v-border) !important;">
            <li class="nav-item">
                <Link
                    href="/products"
                    class="nav-link py-1 px-3 {!isTrashed ? 'active bg-dark text-white' : 'text-body-secondary'}"
                    style="border-radius: 9px;"
                    aria-current={!isTrashed ? 'page' : undefined}
                >
                    Aktif
                </Link>
            </li>
            <li class="nav-item">
                <Link
                    href="/products?trashed=1"
                    class="nav-link py-1 px-3 {isTrashed ? 'active bg-dark text-white' : 'text-body-secondary'}"
                    style="border-radius: 9px;"
                    aria-current={isTrashed ? 'page' : undefined}
                >
                    <i class="fa-solid fa-trash-can me-1" aria-hidden="true"></i>Sampah
                    {#if trashedCount > 0}
                        <span class="badge rounded-pill text-bg-danger ms-1">{trashedCount}</span>
                    {/if}
                </Link>
            </li>
        </ul>
        <div class="d-flex flex-wrap gap-2">
            <button type="button" class="btn btn-ghost btn-sm px-3" onclick={() => (lookupOpen = true)}>
                <i class="fa-solid fa-barcode me-1" aria-hidden="true"></i>Cek Barcode
            </button>
            <Link href="/products/create" class="btn btn-obsidian btn-sm px-3">
                <i class="fa-solid fa-plus me-1" aria-hidden="true"></i>Tambah Produk
            </Link>
        </div>
    </div>

    <div class="card shadow-sm">
        <div class="card-header bg-body">
            <form class="row g-2" role="search" onsubmit={submit}>
                <div class="col">
                    <label for="search" class="visually-hidden">Cari produk</label>
                    <div class="input-group">
                        <span class="input-group-text"><i class="fa-solid fa-magnifying-glass" aria-hidden="true"></i></span>
                        <input id="search" type="search" class="form-control" placeholder="Cari nama, SKU, atau barcode" bind:value={search} />
                    </div>
                </div>
                <div class="col-auto d-flex gap-2">
                    <button type="submit" class="btn btn-outline-primary">Cari</button>
                    {#if filters.search}
                        <button type="button" class="btn btn-outline-secondary" onclick={clear}>Reset</button>
                    {/if}
                </div>
            </form>
        </div>

        {#if products.data.length === 0}
            <div class="card-body text-center py-5 text-body-secondary">
                <i class="fa-solid {isTrashed ? 'fa-trash-can' : 'fa-box-open'} fa-2x mb-3" aria-hidden="true"></i>
                {#if filters.search}
                    <p class="mb-0">Tidak ada produk yang cocok dengan "{filters.search}".</p>
                {:else if isTrashed}
                    <p class="mb-0">Sampah kosong.</p>
                {:else}
                    <p class="mb-3">Belum ada produk.</p>
                    <Link href="/products/create" class="btn btn-primary btn-sm">Tambah produk pertama</Link>
                {/if}
            </div>
        {:else}
            <div class="table-responsive">
                <table class="table table-hover mb-0">
                    <thead class="table-light">
                        <tr>
                            <th scope="col">Nama</th>
                            <th scope="col">SKU</th>
                            <th scope="col">Barcode</th>
                            {#if isTrashed}
                                <th scope="col">Dihapus</th>
                            {:else}
                                <th scope="col" class="text-end">Harga</th>
                                <th scope="col">Stok</th>
                            {/if}
                            <th scope="col" class="text-end">Aksi</th>
                        </tr>
                    </thead>
                    <tbody>
                        {#each products.data as product (product.id)}
                            {@const barcodes = product.barcodes ?? []}
                            {@const primary = barcodes.find((b) => b.is_primary) ?? barcodes[0]}
                            <tr>
                                <td>
                                    {#if isTrashed}
                                        <span class="fw-medium">{product.name}</span>
                                    {:else}
                                        <Link href="/products/{product.id}" class="fw-medium text-decoration-none">{product.name}</Link>
                                    {/if}
                                </td>
                                <td><code>{product.sku}</code></td>
                                <td class="text-nowrap">
                                    {#if primary}
                                        <code class="small">{primary.code}</code>
                                        {#if barcodes.length > 1}
                                            <span class="badge text-bg-light border text-dark ms-1">+{barcodes.length - 1}</span>
                                        {/if}
                                    {:else}
                                        <span class="text-body-secondary small">-</span>
                                    {/if}
                                </td>
                                {#if isTrashed}
                                    <td class="text-nowrap small text-body-secondary">{dateTime(product.deleted_at)}</td>
                                    <td class="text-end text-nowrap">
                                        <button
                                            type="button"
                                            class="btn btn-sm btn-outline-success"
                                            disabled={restoringId === product.id}
                                            onclick={() => restore(product)}
                                        >
                                            <i class="fa-solid {restoringId === product.id ? 'fa-spinner fa-spin' : 'fa-rotate-left'} me-1" aria-hidden="true"></i>Pulihkan
                                        </button>
                                        <button
                                            type="button"
                                            class="btn btn-sm btn-outline-danger btn-icon"
                                            aria-label="Hapus permanen {product.name}"
                                            onclick={() => (forceDeleteTarget = product)}
                                        >
                                            <i class="fa-solid fa-trash" aria-hidden="true"></i>
                                        </button>
                                    </td>
                                {:else}
                                    <td class="text-end text-nowrap">{rupiah(product.price)}</td>
                                    <td><StockBadge stock={product.stock} /></td>
                                    <td class="text-end text-nowrap">
                                        <Link href="/products/{product.id}/edit" class="btn btn-sm btn-outline-secondary btn-icon" aria-label="Ubah {product.name}">
                                            <i class="fa-solid fa-pen" aria-hidden="true"></i>
                                        </Link>
                                        <DeleteButton {product} class="btn btn-sm btn-outline-danger btn-icon" />
                                    </td>
                                {/if}
                            </tr>
                        {/each}
                    </tbody>
                </table>
            </div>
            <div class="card-footer bg-body d-flex flex-wrap align-items-center justify-content-between gap-2">
                <small class="text-body-secondary">Menampilkan {products.from}–{products.to} dari {products.total} produk</small>
                <Pagination links={products.links} />
            </div>
        {/if}
    </div>
</Layout>

<BarcodeLookupModal open={lookupOpen} onclose={() => (lookupOpen = false)} />

<ConfirmModal
    open={!!forceDeleteTarget}
    loading={forceDeleting}
    title="Hapus permanen?"
    confirmLabel="Ya, hapus permanen"
    loadingLabel="Menghapus..."
    oncancel={() => (forceDeleteTarget = null)}
    onconfirm={confirmForceDelete}
>
    {#if forceDeleteTarget}
        Produk <strong>{forceDeleteTarget.name}</strong> (<code>{forceDeleteTarget.sku}</code>) dan seluruh barcodenya akan dihapus permanen dan tidak dapat dipulihkan.
    {/if}
</ConfirmModal>
