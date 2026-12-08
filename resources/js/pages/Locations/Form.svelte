<script>
    import { Link, useForm } from '@inertiajs/svelte';
    import Layout from '../../components/Layout.svelte';

    let { location, zones = [] } = $props();

    const editing = $derived(!!location);

    const form = useForm(() => ({
        code: location?.code ?? '',
        name: location?.name ?? '',
        zone: location?.zone ?? 'STORAGE',
        is_active: location?.is_active ?? true,
    }));

    function submit(event) {
        event.preventDefault();
        if (editing) form.put(`/locations/${location.id}`);
        else form.post('/locations');
    }
</script>

<Layout title={editing ? `Ubah ${location.code}` : 'Tambah Lokasi Rak'}>
    <nav aria-label="breadcrumb">
        <ol class="breadcrumb">
            <li class="breadcrumb-item"><Link href="/locations">Lokasi Rak</Link></li>
            <li class="breadcrumb-item active" aria-current="page">{editing ? 'Ubah' : 'Tambah'}</li>
        </ol>
    </nav>

    <div class="row justify-content-center">
        <div class="col-lg-7">
            <div class="card shadow-sm">
                <div class="card-body p-4">
                    <h1 class="h4 mb-4">{editing ? 'Ubah lokasi rak' : 'Tambah lokasi rak'}</h1>

                    <form onsubmit={submit} novalidate>
                        <div class="row g-3">
                            <div class="col-md-5">
                                <label for="code" class="form-label">Kode Rak</label>
                                <input
                                    id="code"
                                    type="text"
                                    class="form-control"
                                    class:is-invalid={form.errors.code}
                                    placeholder="mis. A-01-01"
                                    bind:value={form.code}
                                    aria-describedby={form.errors.code ? 'code-error' : undefined}
                                    required
                                />
                                {#if form.errors.code}
                                    <div id="code-error" class="invalid-feedback">{form.errors.code}</div>
                                {/if}
                            </div>

                            <div class="col-md-7">
                                <label for="name" class="form-label">Nama Lokasi</label>
                                <input
                                    id="name"
                                    type="text"
                                    class="form-control"
                                    class:is-invalid={form.errors.name}
                                    placeholder="mis. Rak A1 Tingkat 1"
                                    bind:value={form.name}
                                    aria-describedby={form.errors.name ? 'name-error' : undefined}
                                    required
                                />
                                {#if form.errors.name}
                                    <div id="name-error" class="invalid-feedback">{form.errors.name}</div>
                                {/if}
                            </div>

                            <div class="col-md-6">
                                <label for="zone" class="form-label">Zona Gudang</label>
                                <select
                                    id="zone"
                                    class="form-select"
                                    class:is-invalid={form.errors.zone}
                                    bind:value={form.zone}
                                    aria-describedby={form.errors.zone ? 'zone-error' : undefined}
                                >
                                    {#each zones as z (z)}
                                        <option value={z}>{z}</option>
                                    {/each}
                                </select>
                                {#if form.errors.zone}
                                    <div id="zone-error" class="invalid-feedback">{form.errors.zone}</div>
                                {/if}
                            </div>

                            <div class="col-md-6 d-flex align-items-end">
                                <div class="form-check mb-2">
                                    <input id="is_active" type="checkbox" class="form-check-input" bind:checked={form.is_active} />
                                    <label for="is_active" class="form-check-label">Lokasi aktif</label>
                                </div>
                            </div>
                        </div>

                        <div class="d-flex justify-content-end gap-2 mt-4">
                            <Link href="/locations" class="btn btn-outline-secondary">Batal</Link>
                            <button type="submit" class="btn btn-primary" disabled={form.processing}>
                                <i class="fa-solid {form.processing ? 'fa-spinner fa-spin' : 'fa-floppy-disk'} me-1" aria-hidden="true"></i>
                                {editing ? 'Simpan perubahan' : 'Simpan lokasi'}
                            </button>
                        </div>
                    </form>
                </div>
            </div>
        </div>
    </div>
</Layout>
