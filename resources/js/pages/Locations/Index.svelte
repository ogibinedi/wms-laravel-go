<script>
    import { Link, router } from '@inertiajs/svelte';
    import ConfirmModal from '../../components/ConfirmModal.svelte';
    import Layout from '../../components/Layout.svelte';
    import Pagination from '../../components/Pagination.svelte';
    import { dateTime } from '../../lib/format.js';

    let { locations, filters, trashedCount = 0 } = $props();

    let search = $derived(filters.search ?? '');
    const isTrashed = $derived(!!filters.trashed);

    let deleteTarget = $state(null);
    let deleting = $state(false);
    let forceTarget = $state(null);
    let forceDeleting = $state(false);
    let restoringId = $state(null);

    const zoneColors = {
        RECEIVING: 'info',
        STORAGE: 'primary',
        PACKING: 'warning',
        SHIPPING: 'success',
    };

    function submit(event) {
        event.preventDefault();
        const params = {};
        if (search) params.search = search;
        if (isTrashed) params.trashed = '1';
        router.get('/locations', params, { preserveState: true, replace: true });
    }

    function clear() {
        search = '';
        router.get('/locations', isTrashed ? { trashed: '1' } : {}, { preserveState: true, replace: true });
    }

    function confirmSoftDelete() {
        if (!deleteTarget) return;
        deleting = true;
        router.delete(`/locations/${deleteTarget.id}`, {
            onFinish: () => {
                deleting = false;
                deleteTarget = null;
            },
        });
    }

    function restore(loc) {
        restoringId = loc.id;
        router.post(
            `/locations/${loc.id}/restore`,
            {},
            {
                onFinish: () => (restoringId = null),
            },
        );
    }

    function confirmForceDelete() {
        if (!forceTarget) return;
        forceDeleting = true;
        router.delete(`/locations/${forceTarget.id}/force`, {
            onFinish: () => {
                forceDeleting = false;
                forceTarget = null;
            },
        });
    }
</script>

<Layout title={isTrashed ? 'Sampah Lokasi Rak' : 'Lokasi Rak'} subtitle="Kelola kode bin, zona penyimpanan, dan status aktif rak">
    <div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
        <ul class="nav nav-pills nav-sm bg-white p-1 border" style="border-radius: 12px; border-color: var(--v-border) !important;">
            <li class="nav-item">
                <Link
                    href="/locations"
                    class="nav-link py-1 px-3 {!isTrashed ? 'active bg-dark text-white' : 'text-body-secondary'}"
                    style="border-radius: 9px;"
                    aria-current={!isTrashed ? 'page' : undefined}
                >
                    Aktif
                </Link>
            </li>
            <li class="nav-item">
                <Link
                    href="/locations?trashed=1"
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
        <Link href="/locations/create" class="btn btn-obsidian btn-sm px-3">
            <i class="fa-solid fa-plus me-1" aria-hidden="true"></i>Tambah Lokasi
        </Link>
    </div>

    <div class="card shadow-sm">
        <div class="card-header bg-body">
            <form class="row g-2" role="search" onsubmit={submit}>
                <div class="col">
                    <label for="search" class="visually-hidden">Cari lokasi</label>
                    <div class="input-group">
                        <span class="input-group-text"><i class="fa-solid fa-magnifying-glass" aria-hidden="true"></i></span>
                        <input id="search" type="search" class="form-control" placeholder="Cari kode rak, nama, atau zona" bind:value={search} />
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

        {#if locations.data.length === 0}
            <div class="card-body text-center py-5 text-body-secondary">
                <i class="fa-solid {isTrashed ? 'fa-trash-can' : 'fa-location-dot'} fa-2x mb-3" aria-hidden="true"></i>
                {#if filters.search}
                    <p class="mb-0">Tidak ada lokasi yang cocok dengan "{filters.search}".</p>
                {:else if isTrashed}
                    <p class="mb-0">Sampah kosong.</p>
                {:else}
                    <p class="mb-3">Belum ada lokasi rak.</p>
                    <Link href="/locations/create" class="btn btn-primary btn-sm">Tambah lokasi pertama</Link>
                {/if}
            </div>
        {:else}
            <div class="table-responsive">
                <table class="table table-hover mb-0">
                    <thead class="table-light">
                        <tr>
                            <th scope="col">Kode Rak</th>
                            <th scope="col">Nama</th>
                            <th scope="col">Zona</th>
                            {#if isTrashed}
                                <th scope="col">Dihapus</th>
                            {:else}
                                <th scope="col">Status</th>
                            {/if}
                            <th scope="col" class="text-end">Aksi</th>
                        </tr>
                    </thead>
                    <tbody>
                        {#each locations.data as loc (loc.id)}
                            <tr>
                                <td><code>{loc.code}</code></td>
                                <td class="fw-medium">{loc.name}</td>
                                <td>
                                    <span class="badge text-bg-{zoneColors[loc.zone] ?? 'secondary'}">{loc.zone}</span>
                                </td>
                                {#if isTrashed}
                                    <td class="text-nowrap small text-body-secondary">{dateTime(loc.deleted_at)}</td>
                                    <td class="text-end text-nowrap">
                                        <button
                                            type="button"
                                            class="btn btn-sm btn-outline-success"
                                            disabled={restoringId === loc.id}
                                            onclick={() => restore(loc)}
                                        >
                                            <i class="fa-solid {restoringId === loc.id ? 'fa-spinner fa-spin' : 'fa-rotate-left'} me-1" aria-hidden="true"></i>Pulihkan
                                        </button>
                                        <button
                                            type="button"
                                            class="btn btn-sm btn-outline-danger btn-icon"
                                            aria-label="Hapus permanen {loc.code}"
                                            onclick={() => (forceTarget = loc)}
                                        >
                                            <i class="fa-solid fa-trash" aria-hidden="true"></i>
                                        </button>
                                    </td>
                                {:else}
                                    <td>
                                        <span class="badge text-bg-{loc.is_active ? 'success' : 'secondary'}">
                                            {loc.is_active ? 'Aktif' : 'Nonaktif'}
                                        </span>
                                    </td>
                                    <td class="text-end text-nowrap">
                                        <Link href="/locations/{loc.id}/edit" class="btn btn-sm btn-outline-secondary btn-icon" aria-label="Ubah {loc.code}">
                                            <i class="fa-solid fa-pen" aria-hidden="true"></i>
                                        </Link>
                                        <button
                                            type="button"
                                            class="btn btn-sm btn-outline-danger btn-icon"
                                            aria-label="Hapus {loc.code}"
                                            onclick={() => (deleteTarget = loc)}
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
                <small class="text-body-secondary">Menampilkan {locations.from}–{locations.to} dari {locations.total} lokasi</small>
                <Pagination links={locations.links} />
            </div>
        {/if}
    </div>
</Layout>

<ConfirmModal
    open={!!deleteTarget}
    loading={deleting}
    title="Pindahkan lokasi ke sampah?"
    confirmLabel="Ya, pindahkan"
    loadingLabel="Memindahkan..."
    oncancel={() => (deleteTarget = null)}
    onconfirm={confirmSoftDelete}
>
    {#if deleteTarget}
        Lokasi rak <strong>{deleteTarget.name}</strong> (<code>{deleteTarget.code}</code>) akan dipindahkan ke sampah.
    {/if}
</ConfirmModal>

<ConfirmModal
    open={!!forceTarget}
    loading={forceDeleting}
    title="Hapus lokasi permanen?"
    confirmLabel="Ya, hapus permanen"
    loadingLabel="Menghapus..."
    oncancel={() => (forceTarget = null)}
    onconfirm={confirmForceDelete}
>
    {#if forceTarget}
        Lokasi rak <strong>{forceTarget.name}</strong> (<code>{forceTarget.code}</code>) akan dihapus permanen.
    {/if}
</ConfirmModal>
