<script>
    import { Link, router } from '@inertiajs/svelte';
    import ConfirmModal from '../../components/ConfirmModal.svelte';
    import Layout from '../../components/Layout.svelte';
    import Pagination from '../../components/Pagination.svelte';
    import { dateTime } from '../../lib/format.js';

    let { couriers, trashedCount = 0, filters } = $props();

    let search = $derived(filters?.search ?? '');
    const isTrashed = $derived(Boolean(filters?.trashed));

    let deleteTarget = $state(null);
    let deleting = $state(false);
    let restoringId = $state(null);
    let forceTarget = $state(null);
    let forceDeleting = $state(false);

    function submit(event) {
        event.preventDefault();
        const params = {};
        if (search) params.search = search;
        if (isTrashed) params.trashed = '1';
        router.get('/couriers', params, { preserveState: true, replace: true });
    }

    function clear() {
        search = '';
        router.get('/couriers', isTrashed ? { trashed: '1' } : {}, { preserveState: true, replace: true });
    }

    function confirmSoftDelete() {
        if (!deleteTarget) return;
        deleting = true;
        router.delete(`/couriers/${deleteTarget.id}`, {
            onFinish: () => {
                deleting = false;
                deleteTarget = null;
            },
        });
    }

    function restore(courier) {
        restoringId = courier.id;
        router.post(`/couriers/${courier.id}/restore`, {}, {
            preserveScroll: true,
            onFinish: () => (restoringId = null),
        });
    }

    function confirmForceDelete() {
        if (!forceTarget) return;
        forceDeleting = true;
        router.delete(`/couriers/${forceTarget.id}/force`, {
            onFinish: () => {
                forceDeleting = false;
                forceTarget = null;
            },
        });
    }
</script>

<Layout title={isTrashed ? 'Sampah Kurir' : 'Kurir Ekspedisi'} subtitle="Kelola mitra ekspedisi, jenis layanan, &amp; armada kirim">
    <div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
        <ul class="nav nav-pills nav-sm bg-white p-1 border" style="border-radius: 12px; border-color: var(--v-border) !important;">
            <li class="nav-item">
                <Link
                    href="/couriers"
                    class="nav-link py-1 px-3 {!isTrashed ? 'active bg-dark text-white' : 'text-body-secondary'}"
                    style="border-radius: 9px;"
                    aria-current={!isTrashed ? 'page' : undefined}
                >
                    Aktif
                </Link>
            </li>
            <li class="nav-item">
                <Link
                    href="/couriers?trashed=1"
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
        <Link href="/couriers/create" class="btn btn-obsidian btn-sm px-3">
            <i class="fa-solid fa-plus me-1" aria-hidden="true"></i>Tambah Kurir
        </Link>
    </div>

    <div class="v-card overflow-hidden">
        <div class="p-3 border-bottom" style="border-color: var(--v-border) !important;">
            <form class="row g-2" role="search" onsubmit={submit}>
                <div class="col">
                    <label for="cur-search" class="visually-hidden">Cari kurir</label>
                    <div class="input-group">
                        <span class="input-group-text"><i class="fa-solid fa-magnifying-glass" aria-hidden="true"></i></span>
                        <input id="cur-search" type="search" class="form-control" placeholder="Cari kode, nama ekspedisi, atau layanan" bind:value={search} />
                    </div>
                </div>
                <div class="col-auto d-flex gap-2">
                    <button type="submit" class="btn btn-ghost">Cari</button>
                    {#if filters?.search}
                        <button type="button" class="btn btn-ghost" onclick={clear}>Reset</button>
                    {/if}
                </div>
            </form>
        </div>

        {#if couriers.data.length === 0}
            <div class="p-5 text-center text-secondary">
                <i class="fa-solid {isTrashed ? 'fa-trash-can' : 'fa-shipping-fast'} fa-2x mb-3" aria-hidden="true"></i>
                {#if filters?.search}
                    <p class="mb-0">Tidak ada kurir yang cocok dengan "{filters.search}".</p>
                {:else if isTrashed}
                    <p class="mb-0">Sampah kurir kosong.</p>
                {:else}
                    <p class="mb-3">Belum ada kurir ekspedisi.</p>
                    <Link href="/couriers/create" class="btn btn-obsidian btn-sm px-3">Tambah kurir pertama</Link>
                {/if}
            </div>
        {:else}
            <div class="table-responsive">
                <table class="table table-hover mb-0">
                    <thead>
                        <tr>
                            <th scope="col" class="ps-3">Kode</th>
                            <th scope="col">Nama Kurir</th>
                            <th scope="col">Layanan</th>
                            <th scope="col">Telepon</th>
                            <th scope="col">Status</th>
                            {#if isTrashed}<th scope="col">Dihapus</th>{/if}
                            <th scope="col" class="text-end pe-3">Aksi</th>
                        </tr>
                    </thead>
                    <tbody>
                        {#each couriers.data as cur (cur.id)}
                            <tr>
                                <td class="ps-3"><code>{cur.code}</code></td>
                                <td class="fw-semibold text-dark">{cur.name}</td>
                                <td class="small text-secondary">{cur.service_type || '-'}</td>
                                <td class="small text-secondary">{cur.phone || '-'}</td>
                                <td>
                                    <span class="v-pill {cur.is_active ? 'v-pill-success' : 'v-pill-neutral'}">
                                        {cur.is_active ? 'Aktif' : 'Nonaktif'}
                                    </span>
                                </td>
                                {#if isTrashed}
                                    <td class="text-nowrap small text-secondary">{dateTime(cur.deleted_at)}</td>
                                    <td class="text-end text-nowrap pe-3">
                                        <button
                                            type="button"
                                            class="btn btn-sm btn-outline-success"
                                            disabled={restoringId === cur.id}
                                            onclick={() => restore(cur)}
                                        >
                                            <i class="fa-solid {restoringId === cur.id ? 'fa-spinner fa-spin' : 'fa-rotate-left'} me-1" aria-hidden="true"></i>Pulihkan
                                        </button>
                                        <button
                                            type="button"
                                            class="btn btn-sm btn-outline-danger btn-icon"
                                            aria-label="Hapus permanen {cur.name}"
                                            onclick={() => (forceTarget = cur)}
                                        >
                                            <i class="fa-solid fa-trash" aria-hidden="true"></i>
                                        </button>
                                    </td>
                                {:else}
                                    <td class="text-end text-nowrap pe-3">
                                        <Link href="/couriers/{cur.id}/edit" class="btn btn-sm btn-ghost btn-icon" aria-label="Ubah {cur.name}">
                                            <i class="fa-solid fa-pen" aria-hidden="true"></i>
                                        </Link>
                                        <button
                                            type="button"
                                            class="btn btn-sm btn-outline-danger btn-icon"
                                            aria-label="Hapus {cur.name}"
                                            onclick={() => (deleteTarget = cur)}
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
            {#if couriers.links?.length > 3}
                <div class="p-3 border-top d-flex flex-wrap align-items-center justify-content-between gap-2" style="border-color: var(--v-border) !important;">
                    <small class="text-secondary">Menampilkan {couriers.from}–{couriers.to} dari {couriers.total} kurir</small>
                    <Pagination links={couriers.links} />
                </div>
            {/if}
        {/if}
    </div>
</Layout>

<ConfirmModal
    open={!!deleteTarget}
    loading={deleting}
    title="Pindahkan kurir ke sampah?"
    confirmLabel="Ya, pindahkan"
    loadingLabel="Memindahkan..."
    oncancel={() => (deleteTarget = null)}
    onconfirm={confirmSoftDelete}
>
    {#if deleteTarget}
        Kurir <strong>{deleteTarget.name}</strong> (<code>{deleteTarget.code}</code>) akan dipindahkan ke sampah.
    {/if}
</ConfirmModal>

<ConfirmModal
    open={!!forceTarget}
    loading={forceDeleting}
    title="Hapus kurir permanen?"
    confirmLabel="Ya, hapus permanen"
    loadingLabel="Menghapus..."
    oncancel={() => (forceTarget = null)}
    onconfirm={confirmForceDelete}
>
    {#if forceTarget}
        Kurir <strong>{forceTarget.name}</strong> akan dihapus permanen. Tindakan ini tidak bisa dibatalkan.
    {/if}
</ConfirmModal>
