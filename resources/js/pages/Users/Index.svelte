<script>
    import { Link, page, router } from '@inertiajs/svelte';
    import Layout from '../../components/Layout.svelte';
    import Pagination from '../../components/Pagination.svelte';
    import { dateTime } from '../../lib/format.js';

    let { users, roles = [], filters } = $props();

    let search = $derived(filters?.search ?? '');
    let roleFilter = $derived(filters?.role ?? '');
    let togglingId = $state(null);

    const currentUserId = $derived(page.props.auth?.user?.id ?? 0);

    const rolePillMap = {
        admin: { cls: 'v-pill-lime', label: 'Admin' },
        inbound: { cls: 'v-pill-info', label: 'Inbound' },
        picker: { cls: 'v-pill-warning', label: 'Picker' },
        packer: { cls: 'v-pill-neutral', label: 'Packer' },
        shipping: { cls: 'v-pill-success', label: 'Shipping' },
    };

    function applyFilters(event) {
        event?.preventDefault();
        const params = {};
        if (search) params.search = search;
        if (roleFilter) params.role = roleFilter;
        router.get('/users', params, { preserveState: true, replace: true });
    }

    function resetFilters() {
        search = '';
        roleFilter = '';
        router.get('/users', {}, { preserveState: true, replace: true });
    }

    function toggleActive(u) {
        togglingId = u.id;
        router.post(`/users/${u.id}/toggle-active`, {}, {
            preserveScroll: true,
            onFinish: () => (togglingId = null),
        });
    }
</script>

<Layout title="Manajemen User" subtitle="Kelola akun staf gudang, pembagian role RBAC &amp; status aktif">
    <div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
        <div class="d-flex flex-wrap align-items-center gap-2">
            <span class="v-pill v-pill-neutral">
                <i class="fa-solid fa-shield-halved" aria-hidden="true"></i>{roles.length} Role RBAC
            </span>
        </div>
        <Link href="/users/create" class="btn btn-obsidian btn-sm px-3">
            <i class="fa-solid fa-user-plus me-1" aria-hidden="true"></i>Tambah Staf
        </Link>
    </div>

    <div class="v-card overflow-hidden">
        <div class="p-3 border-bottom" style="border-color: var(--v-border) !important;">
            <form class="row g-2 align-items-center" role="search" onsubmit={applyFilters}>
                <div class="col-12 col-md">
                    <label for="usr-search" class="visually-hidden">Cari staf</label>
                    <div class="input-group">
                        <span class="input-group-text"><i class="fa-solid fa-magnifying-glass" aria-hidden="true"></i></span>
                        <input id="usr-search" type="search" class="form-control" placeholder="Cari nama atau email staf" bind:value={search} />
                    </div>
                </div>
                <div class="col-auto">
                    <label for="usr-role" class="visually-hidden">Filter role</label>
                    <select id="usr-role" class="form-select" bind:value={roleFilter} onchange={applyFilters}>
                        <option value="">Semua role</option>
                        {#each roles as r (r)}
                            <option value={r}>{rolePillMap[r]?.label ?? r}</option>
                        {/each}
                    </select>
                </div>
                <div class="col-auto d-flex gap-2">
                    <button type="submit" class="btn btn-ghost">Filter</button>
                    {#if filters?.search || filters?.role}
                        <button type="button" class="btn btn-ghost" onclick={resetFilters}>Reset</button>
                    {/if}
                </div>
            </form>
        </div>

        {#if users.data.length === 0}
            <div class="p-5 text-center text-secondary">
                <i class="fa-solid fa-users fa-2x mb-3" aria-hidden="true"></i>
                <p class="mb-0">Tidak ada pengguna ditemukan.</p>
            </div>
        {:else}
            <div class="table-responsive">
                <table class="table table-hover mb-0">
                    <thead>
                        <tr>
                            <th scope="col" class="ps-3">Nama Staf</th>
                            <th scope="col">Email</th>
                            <th scope="col">Role</th>
                            <th scope="col">Status</th>
                            <th scope="col">Dibuat</th>
                            <th scope="col" class="text-end pe-3">Aksi</th>
                        </tr>
                    </thead>
                    <tbody>
                        {#each users.data as u (u.id)}
                            {@const pill = rolePillMap[u.role] ?? { cls: 'v-pill-neutral', label: u.role }}
                            {@const isSelf = u.id === currentUserId}
                            <tr>
                                <td class="ps-3">
                                    <div class="fw-semibold text-dark">
                                        {u.name}
                                        {#if isSelf}
                                            <span class="badge text-bg-dark ms-1" style="font-size: 0.65rem;">Anda</span>
                                        {/if}
                                    </div>
                                </td>
                                <td class="small text-secondary font-monospace">{u.email}</td>
                                <td><span class="v-pill {pill.cls}">{pill.label}</span></td>
                                <td>
                                    <span class="v-pill {u.is_active ? 'v-pill-success' : 'v-pill-danger'}">
                                        {u.is_active ? 'Aktif' : 'Nonaktif'}
                                    </span>
                                </td>
                                <td class="small text-secondary">{dateTime(u.created_at)}</td>
                                <td class="text-end text-nowrap pe-3">
                                    <Link href="/users/{u.id}/edit" class="btn btn-sm btn-ghost btn-icon me-1" aria-label="Ubah {u.name}">
                                        <i class="fa-solid fa-pen" aria-hidden="true"></i>
                                    </Link>
                                    <button
                                        type="button"
                                        class="btn btn-sm {u.is_active ? 'btn-outline-danger' : 'btn-outline-success'}"
                                        disabled={isSelf || togglingId === u.id}
                                        title={isSelf ? 'Tidak bisa menonaktifkan akun sendiri' : (u.is_active ? 'Nonaktifkan' : 'Aktifkan')}
                                        onclick={() => toggleActive(u)}
                                    >
                                        <i class="fa-solid {togglingId === u.id ? 'fa-spinner fa-spin' : (u.is_active ? 'fa-user-slash' : 'fa-user-check')} me-1" aria-hidden="true"></i>
                                        {u.is_active ? 'Nonaktifkan' : 'Aktifkan'}
                                    </button>
                                </td>
                            </tr>
                        {/each}
                    </tbody>
                </table>
            </div>

            {#if users.links?.length > 3}
                <div class="p-3 border-top d-flex flex-wrap align-items-center justify-content-between gap-2" style="border-color: var(--v-border) !important;">
                    <small class="text-secondary">Menampilkan {users.from}–{users.to} dari {users.total} akun</small>
                    <Pagination links={users.links} />
                </div>
            {/if}
        {/if}
    </div>
</Layout>
