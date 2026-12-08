<script>
    import { Link, useForm } from '@inertiajs/svelte';
    import Layout from '../../components/Layout.svelte';

    let { courier } = $props();

    const editing = $derived(!!courier);

    const form = useForm(() => ({
        code: courier?.code ?? '',
        name: courier?.name ?? '',
        service_type: courier?.service_type ?? '',
        phone: courier?.phone ?? '',
        is_active: courier ? Boolean(courier.is_active) : true,
    }));

    function submit(event) {
        event.preventDefault();
        if (editing) form.put(`/couriers/${courier.id}`);
        else form.post('/couriers');
    }
</script>

<Layout title={editing ? `Ubah ${courier.name}` : 'Tambah Kurir'} subtitle="Konfigurasi master ekspedisi &amp; armada pengiriman">
    <nav aria-label="breadcrumb" class="mb-3">
        <ol class="breadcrumb small mb-0">
            <li class="breadcrumb-item"><Link href="/couriers" class="text-decoration-none">Kurir</Link></li>
            <li class="breadcrumb-item active" aria-current="page">{editing ? 'Ubah' : 'Tambah'}</li>
        </ol>
    </nav>

    <div class="row justify-content-center">
        <div class="col-lg-7">
            <div class="v-card p-4">
                <h1 class="h5 fw-bold mb-4">{editing ? 'Ubah Data Kurir' : 'Tambah Kurir Baru'}</h1>

                <form onsubmit={submit} novalidate>
                    <div class="row g-3">
                        <div class="col-md-4">
                            <label for="cur-code" class="form-label small fw-semibold">Kode</label>
                            <input
                                id="cur-code"
                                type="text"
                                class="form-control font-monospace"
                                class:is-invalid={form.errors.code}
                                placeholder="mis. JNE"
                                bind:value={form.code}
                                required
                            />
                            {#if form.errors.code}<div class="invalid-feedback">{form.errors.code}</div>{/if}
                        </div>
                        <div class="col-md-8">
                            <label for="cur-name" class="form-label small fw-semibold">Nama Kurir</label>
                            <input
                                id="cur-name"
                                type="text"
                                class="form-control"
                                class:is-invalid={form.errors.name}
                                placeholder="mis. JNE Express"
                                bind:value={form.name}
                                required
                            />
                            {#if form.errors.name}<div class="invalid-feedback">{form.errors.name}</div>{/if}
                        </div>
                        <div class="col-md-6">
                            <label for="cur-svc" class="form-label small fw-semibold">Jenis Layanan <span class="text-secondary fw-normal">(opsional)</span></label>
                            <input
                                id="cur-svc"
                                type="text"
                                class="form-control"
                                class:is-invalid={form.errors.service_type}
                                placeholder="REG / YES / Same Day"
                                bind:value={form.service_type}
                            />
                            {#if form.errors.service_type}<div class="invalid-feedback">{form.errors.service_type}</div>{/if}
                        </div>
                        <div class="col-md-6">
                            <label for="cur-phone" class="form-label small fw-semibold">Telepon <span class="text-secondary fw-normal">(opsional)</span></label>
                            <input
                                id="cur-phone"
                                type="text"
                                class="form-control"
                                class:is-invalid={form.errors.phone}
                                bind:value={form.phone}
                            />
                            {#if form.errors.phone}<div class="invalid-feedback">{form.errors.phone}</div>{/if}
                        </div>
                        <div class="col-12">
                            <div class="form-check form-switch">
                                <input id="cur-active" type="checkbox" class="form-check-input" bind:checked={form.is_active} />
                                <label for="cur-active" class="form-check-label small fw-semibold">Kurir Aktif</label>
                            </div>
                        </div>
                    </div>

                    <div class="d-flex justify-content-end gap-2 mt-4 pt-3 border-top" style="border-color: var(--v-border) !important;">
                        <Link href="/couriers" class="btn btn-ghost">Batal</Link>
                        <button type="submit" class="btn btn-obsidian px-4" disabled={form.processing}>
                            <i class="fa-solid {form.processing ? 'fa-spinner fa-spin' : 'fa-floppy-disk'} me-1" aria-hidden="true"></i>
                            {editing ? 'Simpan Perubahan' : 'Simpan Kurir'}
                        </button>
                    </div>
                </form>
            </div>
        </div>
    </div>
</Layout>
