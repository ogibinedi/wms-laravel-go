<script>
    import { Link, useForm } from '@inertiajs/svelte';
    import Layout from '../../components/Layout.svelte';

    let { user = null, roles = [] } = $props();

    const editing = $derived(!!user);

    const roleDescriptions = {
        admin: 'Admin — Akses penuh seluruh modul & manajemen staf',
        inbound: 'Inbound — Katalog produk, supplier, & penerimaan (GRN)',
        picker: 'Picker — Order keluar, reservasi stok & scan picking rak',
        packer: 'Packer — Order keluar & verifikasi scan packing paket',
        shipping: 'Shipping — Kurir ekspedisi, cetak resi & serah-terima',
    };

    const form = useForm(() => ({
        name: user?.name ?? '',
        email: user?.email ?? '',
        role: user?.role ?? 'picker',
        password: '',
        is_active: user ? Boolean(user.is_active) : true,
    }));

    function submit(event) {
        event.preventDefault();
        if (editing) {
            form.put(`/users/${user.id}`);
        } else {
            form.post('/users');
        }
    }
</script>

<Layout title={editing ? `Ubah ${user.name}` : 'Tambah Staf Gudang'} subtitle="Atur akun, password, role RBAC &amp; status login staf">
    <nav aria-label="breadcrumb" class="mb-3">
        <ol class="breadcrumb small mb-0">
            <li class="breadcrumb-item"><Link href="/users" class="text-decoration-none">Manajemen User</Link></li>
            <li class="breadcrumb-item active" aria-current="page">{editing ? 'Ubah' : 'Tambah'}</li>
        </ol>
    </nav>

    <div class="row justify-content-center">
        <div class="col-lg-7">
            <div class="v-card p-4">
                <h1 class="h5 fw-bold mb-4">{editing ? 'Ubah Akun Staf' : 'Buat Akun Staf Baru'}</h1>

                <form onsubmit={submit} novalidate>
                    <div class="row g-3">
                        <div class="col-md-6">
                            <label for="usr-name" class="form-label small fw-semibold">Nama Lengkap</label>
                            <input
                                id="usr-name"
                                type="text"
                                class="form-control"
                                class:is-invalid={form.errors.name}
                                placeholder="mis. Budi Santoso"
                                bind:value={form.name}
                                required
                            />
                            {#if form.errors.name}<div class="invalid-feedback">{form.errors.name}</div>{/if}
                        </div>

                        <div class="col-md-6">
                            <label for="usr-email" class="form-label small fw-semibold">Email Login</label>
                            <input
                                id="usr-email"
                                type="email"
                                class="form-control"
                                class:is-invalid={form.errors.email}
                                placeholder="staf@wms.test"
                                bind:value={form.email}
                                required
                            />
                            {#if form.errors.email}<div class="invalid-feedback">{form.errors.email}</div>{/if}
                        </div>

                        <div class="col-md-6">
                            <label for="usr-role-sel" class="form-label small fw-semibold">Role Akses</label>
                            <select
                                id="usr-role-sel"
                                class="form-select"
                                class:is-invalid={form.errors.role}
                                bind:value={form.role}
                                required
                            >
                                {#each roles as r (r)}
                                    <option value={r}>{roleDescriptions[r] ?? r}</option>
                                {/each}
                            </select>
                            {#if form.errors.role}<div class="invalid-feedback">{form.errors.role}</div>{/if}
                        </div>

                        <div class="col-md-6">
                            <label for="usr-pwd" class="form-label small fw-semibold">
                                Password {#if editing}<span class="text-secondary fw-normal">(kosongkan jika tetap)</span>{/if}
                            </label>
                            <input
                                id="usr-pwd"
                                type="password"
                                class="form-control"
                                class:is-invalid={form.errors.password}
                                placeholder={editing ? 'Min. 8 karakter jika diubah' : 'Min. 8 karakter'}
                                bind:value={form.password}
                                required={!editing}
                            />
                            {#if form.errors.password}<div class="invalid-feedback">{form.errors.password}</div>{/if}
                        </div>

                        <div class="col-12">
                            <div class="form-check form-switch">
                                <input id="usr-active" type="checkbox" class="form-check-input" bind:checked={form.is_active} />
                                <label for="usr-active" class="form-check-label small fw-semibold">Akun Aktif (diizinkan login)</label>
                            </div>
                        </div>
                    </div>

                    <div class="d-flex justify-content-end gap-2 mt-4 pt-3 border-top" style="border-color: var(--v-border) !important;">
                        <Link href="/users" class="btn btn-ghost">Batal</Link>
                        <button type="submit" class="btn btn-obsidian px-4" disabled={form.processing}>
                            <i class="fa-solid {form.processing ? 'fa-spinner fa-spin' : 'fa-floppy-disk'} me-1" aria-hidden="true"></i>
                            {editing ? 'Simpan Perubahan' : 'Buat Akun'}
                        </button>
                    </div>
                </form>
            </div>
        </div>
    </div>
</Layout>
