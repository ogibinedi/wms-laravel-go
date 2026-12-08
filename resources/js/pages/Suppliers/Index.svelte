<script>
    import { Link, router } from '@inertiajs/svelte';
    import ConfirmModal from '../../components/ConfirmModal.svelte';
    import Layout from '../../components/Layout.svelte';
    import Pagination from '../../components/Pagination.svelte';
    import { dateTime } from '../../lib/format.js';

    let { suppliers, filters, trashedCount = 0 } = $props();

    let search = $derived(filters.search ?? '');
    const isTrashed = $derived(!!filters.trashed);

    let deleteTarget = $state(null);
    let deleting = $state(false);
    let forceTarget = $state(null);
    let forceDeleting = $state(false);
    let restoringId = $state(null);

    function submit(event) {
        event.preventDefault();
        const params = {};
        if (search) params.search = search;
        if (isTrashed) params.trashed = '1';
        router.get('/suppliers', params, { preserveState: true, replace: true });
    }

    function clear() {
        search = '';
        router.get('/suppliers', isTrashed ? { trashed: '1' } : {}, { preserveState: true, replace: true });
    }

    function confirmSoftDelete() {
        if (!deleteTarget) return;
        deleting = true;
        router.delete(`/suppliers/${deleteTarget.id}`, {
            onFinish: () => {
                deleting = false;
                deleteTarget = null;
            },
        });
    }

    function restore(sup) {
        restoringId = sup.id;
        router.post(
            `/suppliers/${sup.id}/restore`,
            {},
            {
                onFinish: () => (restoringId = null),
            },
        );
    }

    function confirmForceDelete() {
        if (!forceTarget) return;
        forceDeleting = true;
        router.delete(`/suppliers/${forceTarget.id}/force`, {
            onFinish: () => {
                forceDeleting = false;
                forceTarget = null;
            },
        });
    }
</script>

<Layout title={isTrashed ? 'Sampah Supplier' : 'Supplier'} subtitle="Kelola vendor &amp; pemasok barang inbound gudang">
    <div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
        <ul class="nav nav-pills nav-sm bg-white p-1 border" style="border-radius: 12px; border-color: var(--v-border) !important;">
            <li class="nav-item">
                <Link
                    href="/suppliers"
                    class="nav-link py-1 px-3 {!isTrashed ? 'active bg-dark text-white' : 'text-body-secondary'}"
                    style="border-radius: 9px;"
                    aria-current={!isTrashed ? 'page' : undefined}
                >
                    Aktif
                </Link>
            </li>
            <li class="nav-item">
                <Link
                    href="/suppliers?trashed=1"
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
        <Link href="/suppliers/create" class="btn btn-obsidian btn-sm px-3">
            <i class="fa-solid fa-plus me-1" aria-hidden="true"></i>Tambah Supplier
        </Link>
    </div>

    <div class="card shadow-sm">
        <div class="card-header bg-body">
            <form class="row g-2" role="search" onsubmit={submit}>
                <div class="col">
                    <label for="sup-search" class="visually-hidden">Cari supplier</label>
                    <div class="input-group">
                        <span class="input-group-text"><i class="fa-solid fa-magnifying-glass" aria-hidden="true"></i></span>
                        <input id="sup-search" type="search" class="form-control" placeholder="Cari kode, nama, atau telepon" bind:value={search} />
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

        {#if suppliers.data.length === 0}
            <div class="card-body text-center py-5 text-body-secondary">
                <i class="fa-solid {isTrashed ? 'fa-trash-can' : 'fa-building'} fa-2x mb-3" aria-hidden="true"></i>
                {#if filters.search}
                    <p class="mb-0">Tidak ada supplier yang cocok dengan "{filters.search}".</p>
                {:else if isTrashed}
                    <p class="mb-0">Sampah kosong.</p>
                {:else}
                    <p class="mb-3">Belum ada supplier.</p>
                    <Link href="/suppliers/create" class="btn btn-primary btn-sm">Tambah supplier pertama</Link>
                {/if}
            </div>
        {:else}
            <div class="table-responsive">
                <table class="table table-hover mb-0">
                    <thead class="table-light">
                        <tr>
                            <th scope="col">Kode</th>
                            <th scope="col">Nama</th>
                            <th scope="col">Kontak</th>
                            {#if isTrashed}
                                <th scope="col">Dihapus</th>
                            {:else}
                                <th scope="col">Alamat</th>
                            {/if}
                            <th scope="col" class="text-end">Aksi</th>
                        </tr>
                    </thead>
                    <tbody>
                        {#each suppliers.data as sup (sup.id)}
                            <tr>
                                <td><code>{sup.code}</code></td>
                                <td class="fw-medium">{sup.name}</td>
                                <td class="small">
                                    {#if sup.phone}<div><i class="fa-solid fa-phone me-1 text-body-secondary" aria-hidden="true"></i>{sup.phone}</div>{/if}
                                    {#if sup.email}<div class="text-body-secondary">{sup.email}</div>{/if}
                                    {#if !sup.phone && !sup.email}<span class="text-body-secondary">-</span>{/if}
                                </td>
                                {#if isTrashed}
                                    <td class="text-nowrap small text-body-secondary">{dateTime(sup.deleted_at)}</td>
                                    <td class="text-end text-nowrap">
                                        <button
                                            type="button"
                                            class="btn btn-sm btn-outline-success"
                                            disabled={restoringId === sup.id}
                                            onclick={() => restore(sup)}
                                        >
                                            <i class="fa-solid {restoringId === sup.id ? 'fa-spinner fa-spin' : 'fa-rotate-left'} me-1" aria-hidden="true"></i>Pulihkan
                                        </button>
                                        <button
                                            type="button"
                                            class="btn btn-sm btn-outline-danger btn-icon"
                                            aria-label="Hapus permanen {sup.name}"
                                            onclick={() => (forceTarget = sup)}
                                        >
                                            <i class="fa-solid fa-trash" aria-hidden="true"></i>
                                        </button>
                                    </td>
                                {:else}
                                    <td class="small text-body-secondary">{sup.address || '-'}</td>
                                    <td class="text-end text-nowrap">
                                        <Link href="/suppliers/{sup.id}/edit" class="btn btn-sm btn-outline-secondary btn-icon" aria-label="Ubah {sup.name}">
                                            <i class="fa-solid fa-pen" aria-hidden="true"></i>
                                        </Link>
                                        <button
                                            type="button"
                                            class="btn btn-sm btn-outline-danger btn-icon"
                                            aria-label="Hapus {sup.name}"
                                            onclick={() => (deleteTarget = sup)}
                                        >
                                            <i class="fa-solid fa-trash" aria-hidden="true"></i>
                                        </button>
                                    </td>
                                {/if}
                            </tr>
                        {/each}
                    </tbody>
                </table>
            </div>
            <div class="card-footer bg-body d-flex flex-wrap align-items-center justify-content-between gap-2">
                <small class="text-body-secondary">Menampilkan {suppliers.from}–{suppliers.to} dari {suppliers.total} supplier</small>
                <Pagination links={suppliers.links} />
            </div>
        {/if}
    </div>
</Layout>

<ConfirmModal
    open={!!deleteTarget}
    loading={deleting}
    title="Pindahkan supplier ke sampah?"
    confirmLabel="Ya, pindahkan"
    loadingLabel="Memindahkan..."
    oncancel={() => (deleteTarget = null)}
    onconfirm={confirmSoftDelete}
>
    {#if deleteTarget}
        Supplier <strong>{deleteTarget.name}</strong> (<code>{deleteTarget.code}</code>) akan dipindahkan ke sampah.
    {/if}
</ConfirmModal>

<ConfirmModal
    open={!!forceTarget}
    loading={forceDeleting}
    title="Hapus supplier permanen?"
    confirmLabel="Ya, hapus permanen"
    loadingLabel="Menghapus..."
    oncancel={() => (forceTarget = null)}
    onconfirm={confirmForceDelete}
>
    {#if forceTarget}
        Supplier <strong>{forceTarget.name}</strong> (<code>{forceTarget.code}</code>) akan dihapus permanen.
    {/if}
</ConfirmModal>
